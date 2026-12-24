// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	lib "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"
	"io"
	"strings"
	"time"
)

type Access struct {
	ID, Engine     string
	Seconds, Until int64
	Block          bool
}
type Gate struct {
	acl        map[string]Access
	pair       host.Host
	pairCancel context.CancelFunc
	expiry     int64
	owner      string
	began      int64
}
type Pass struct {
	Check     string
	Created   int64
	Target    string
	Secret    string
	Addresses []string
	Expires   int64
}
type Ticket struct{ Link string }
type Pair struct {
	Group     string
	Addresses []string
}

var denied = errors.New("Access denied / Άρνηση πρόσβασης")

func (n *Node) allowed(id string) bool {
	a, ok := n.acl[id]
	return ok && !a.Block && (a.Engine == n.cfg.Engine || a.Engine == "both") && (a.Until == 0 || a.Until > time.Now().Unix())
}
func (n *Node) rule(op string, a Access) error {
	p, e := peer.Decode(a.ID)
	if e != nil || p.String() != a.ID || p == n.h.ID() {
		return denied
	}
	n.Lock()
	defer n.Unlock()
	if op == "grant" {
		if a.Seconds < 0 || a.Seconds > 31536000 || a.Engine != "cpu" && a.Engine != "webgpu" && a.Engine != "both" {
			return denied
		}
		a.Block = false
		a.Until = 0
		if a.Seconds > 0 {
			a.Until = time.Now().Unix() + a.Seconds
		}
		n.acl[a.ID] = a
	} else if op == "block" {
		n.acl[a.ID] = Access{ID: a.ID, Block: true}
	} else {
		delete(n.acl, a.ID)
	}
	if a.ID == n.owner && n.cancel != nil {
		n.cancel()
		n.pending = nil
	}
	b, _ := json.Marshal(n.acl)
	if e = write("acl-"+n.tag, b); e != nil {
		n.halt("off", "disk")
		delete(n.acl, a.ID)
	}
	return e
}
func (n *Node) drop() {
	n.Lock()
	h := n.pair
	n.pair = nil
	if n.pairCancel != nil {
		n.pairCancel()
	}
	n.expiry = 0
	n.Unlock()
	if h != nil {
		h.Close()
	}
}

const pairProto = "/grgpu/pair/1"

func (n *Node) issue(a Access) (Ticket, error) {
	if a.Seconds == 0 {
		a.Seconds = 900
	}
	if a.Seconds < 1 || a.Seconds > 86400 {
		return Ticket{}, denied
	}
	if a.ID != "" {
		p, e := peer.Decode(a.ID)
		if e != nil || p.String() != a.ID {
			return Ticket{}, denied
		}
	}
	addr := "/ip4/0.0.0.0/tcp/0"
	if *cpuOnly {
		addr = "/ip4/127.0.0.1/tcp/0"
	}
	code := Pass{Created: time.Now().Unix(), Secret: random(32), Expires: time.Now().Unix() + a.Seconds}
	h, e := lib.New(lib.PrivateNetwork(key(code.Secret)), lib.ListenAddrStrings(addr), lib.Transport(tcp.NewTCPTransport), lib.DisableRelay(), lib.DisableMetrics())
	if e != nil {
		return Ticket{}, e
	}
	for _, v := range h.Addrs() {
		if usable(v) && (*cpuOnly || !strings.HasPrefix(v.String(), "/ip4/127.")) {
			code.Addresses = append(code.Addresses, v.String()+"/p2p/"+h.ID().String())
		}
	}
	if len(code.Addresses) == 0 {
		h.Close()
		return Ticket{}, errors.New("no IPv4 address")
	}
	n.Lock()
	old := n.pair
	if n.pairCancel != nil {
		n.pairCancel()
	}
	pairContext, stop := context.WithCancel(n.ctx)
	n.pairCancel = stop
	n.pair = h
	n.expiry = code.Expires
	n.Unlock()
	if old != nil {
		old.Close()
	}
	h.SetStreamHandler(pairProto, func(s network.Stream) {
		defer s.Close()
		s.SetDeadline(time.Now().Add(4 * time.Second))
		n.Lock()
		reason := ""
		if n.pair != h {
			reason = "USED"
		} else if time.Now().Unix() >= code.Expires {
			reason = "EXPIRED"
		} else if a.ID != "" && s.Conn().RemotePeer().String() != a.ID {
			reason = "ID"
		}
		if reason != "" {
			n.Unlock()
			json.NewEncoder(s).Encode(struct{ Error string }{reason})
			return
		}
		n.pair = nil
		n.expiry = 0
		n.Unlock()
		json.NewEncoder(s).Encode(Pair{n.group, n.self().Addresses})
		time.AfterFunc(2*time.Second, func() { stop(); h.Close() })
	})
	for _, c := range n.stations() {
		if c.Role != "rendezvous" {
			go n.reserve(pairContext, c, h, code.Secret)
		}
	}
	time.AfterFunc(time.Until(time.Unix(code.Expires, 0))+2*time.Second, func() {
		stop()
		n.Lock()
		if n.pair == h {
			n.pair = nil
			n.expiry = 0
		}
		n.Unlock()
		h.Close()
	})
	if a.ID != "" {
		code.Target = digest([]byte(code.Secret + a.ID))
	}
	initial, _ := json.Marshal(code)
	code.Check = digest(initial)
	b, _ := json.Marshal(code)
	return Ticket{"grgpu://invite/" + base64.RawURLEncoding.EncodeToString(b)}, nil
}
func validKey(v string) bool { _, e := hex.DecodeString(v); return e == nil && len(v) == 64 }
func (n *Node) redeem(t Ticket) (Pair, error) {
	var c Pass
	var v Pair
	raw := strings.Join(strings.Fields(t.Link), "")
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(raw, "grgpu://invite/"))
	if !strings.HasPrefix(raw, "grgpu://invite/") || e != nil || json.Unmarshal(b, &c) != nil || !validKey(c.Secret) || len(c.Addresses) == 0 || len(c.Addresses) > 16 {
		return v, errors.New("FORMAT · Copy the full invitation / Αντίγραψε ολόκληρη την πρόσκληση")
	}
	if c.Check != "" {
		got := c.Check
		c.Check = ""
		initial, _ := json.Marshal(c)
		if digest(initial) != got {
			return v, errors.New("COPY · Invitation changed / Αλλοιωμένη πρόσκληση")
		}
	}
	if c.Created > time.Now().Unix()+120 {
		return v, errors.New("CLOCK · Compare device clocks / Σύγκρινε τα ρολόγια")
	}
	if c.Target != "" && c.Target != digest([]byte(c.Secret+n.h.ID().String())) {
		return v, errors.New("ID · Different recipient / Διαφορετικός παραλήπτης")
	}
	if c.Expires <= time.Now().Unix() {
		return v, errors.New("EXPIRED · Check clocks or renew / Έλεγξε τα ρολόγια ή ζήτησε νέα πρόσκληση")
	}
	h, e := lib.New(lib.Identity(n.h.Peerstore().PrivKey(n.h.ID())), lib.PrivateNetwork(key(c.Secret)), lib.NoListenAddrs, lib.Transport(tcp.NewTCPTransport), lib.DisableRelay(), lib.DisableMetrics())
	if e != nil {
		return v, e
	}
	defer h.Close()
	ctx, cancel := context.WithTimeout(n.ctx, 28*time.Second)
	defer cancel()
	var id peer.ID
	connected := false
	direct, end := context.WithTimeout(ctx, 6*time.Second)
	defer end()
	for _, s := range c.Addresses {
		p, x := address(s)
		if x != nil {
			continue
		}
		if id != "" && id != p.ID {
			return v, denied
		}
		id = p.ID
		if !*stationOnly {
			try, finish := context.WithTimeout(direct, 1700*time.Millisecond)
			x = h.Connect(try, *p)
			finish()
			if x == nil {
				connected = true
				break
			}
		}
	}
	if id == "" {
		return v, errors.New("ADDRESS · No usable IPv4 / Καμία έγκυρη διεύθυνση IPv4")
	}
	if !connected {
		for _, station := range n.stations() {
			if station.Role == "rendezvous" {
				continue
			}
			for i := 0; i < 2; i++ {
				if n.via(ctx, station, h, id, c.Secret) == nil {
					connected = true
					break
				}
				time.Sleep(350 * time.Millisecond)
			}
			if connected {
				break
			}
		}
	}
	if !connected {
		return v, errors.New("ROUTE · Issuer unreachable or ticket withdrawn. Check shared station, NAT and firewall / Μη προσβάσιμος εκδότης ή ανάκληση. Έλεγξε κοινό Relay, NAT και τείχος προστασίας")
	}
	st, e := h.NewStream(ctx, id, pairProto)
	if e != nil {
		return v, errors.New("CHANNEL · Pairing failed / Αποτυχία ασφαλούς καναλιού")
	}
	defer st.Close()
	st.SetDeadline(time.Now().Add(5 * time.Second))
	var reply struct {
		Pair
		Error string
	}
	if json.NewDecoder(io.LimitReader(st, 16384)).Decode(&reply) != nil {
		return v, errors.New("REPLY · No response / Καμία απάντηση")
	}
	if reply.Error == "ID" {
		return v, errors.New("ID · Invitation for a different peer / Η πρόσκληση αφορά άλλο ID")
	}
	if !validKey(reply.Group) {
		return v, errors.New("USED · Renew invitation / Ανανέωσε την πρόσκληση")
	}
	return reply.Pair, nil
}
