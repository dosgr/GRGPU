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
	"grgpu/infra"
	"io"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	ma "github.com/multiformats/go-multiaddr"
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
	Issuer    string `json:",omitempty"`
	Version   string `json:",omitempty"`
	Secret    string
	Addresses []string
	Stations  []string `json:",omitempty"`
	Cards     []string `json:",omitempty"`
	Expires   int64
}
type Ticket struct {
	Link   string
	ID     string `json:",omitempty"`
	Short  string `json:",omitempty"`
	Code   string `json:",omitempty"`
	Hosted bool   `json:",omitempty"`
}
type Pair struct {
	Group     string
	Addresses []string
}

var denied = errors.New("Access denied / Άρνηση πρόσβασης")

func (n *Node) allowed(id string) bool {
	a, ok := n.acl[id]
	return ok && !a.Block && (a.Engine == n.cfg.Engine || a.Engine == "all" || a.Engine == "both" && n.cfg.Engine != "webgl2") && (a.Until == 0 || a.Until > time.Now().Unix())
}
func (n *Node) rule(op string, a Access) error {
	p, e := peer.Decode(a.ID)
	if e != nil || p.String() != a.ID || p == n.h.ID() {
		return denied
	}
	n.Lock()
	defer n.Unlock()
	if op == "grant" {
		if a.Seconds < 0 || a.Seconds > 31536000 || a.Engine != "cpu" && !gpuEngine(a.Engine) && a.Engine != "all" && a.Engine != "both" {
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
	n.releaseMaps()
	if h != nil {
		h.Close()
	}
}

func (n *Node) mapAllowed() bool {
	n.guard.Lock()
	defer n.guard.Unlock()
	return n.mapPort || *nat
}

func (n *Node) releaseMaps() {
	n.guard.Lock()
	maps := n.pairMaps
	n.pairMaps = nil
	n.guard.Unlock()
	for _, release := range maps {
		if release != nil {
			release()
		}
	}
}

func rankInvite(addrs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range addrs {
		if s == "" || seen[s] {
			continue
		}
		if _, err := address(s); err != nil {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return inviteRank(out[i]) < inviteRank(out[j])
	})
	return out
}

func inviteRank(s string) int {
	a, err := address(s)
	if err != nil || len(a.Addrs) == 0 {
		return 3
	}
	ip := net.ParseIP(mustIP(a.Addrs[0]))
	if ip == nil {
		return 3
	}
	if ip.IsGlobalUnicast() && !ip.IsPrivate() && !cgnatIP(ip) {
		return 0
	}
	if ip.IsLoopback() {
		return 2
	}
	return 1
}

func mustIP(a ma.Multiaddr) string {
	s, _ := a.ValueForProtocol(ma.P_IP4)
	return s
}

func cgnatIP(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v[0] == 100 && v[1] >= 64 && v[1] <= 127
}

func (n *Node) relayOrder(pins []string) []infra.Card {
	cards := n.stations()
	if len(pins) == 0 {
		return cards
	}
	want := map[string]int{}
	for i, pin := range pins {
		want[pin] = i
	}
	sort.SliceStable(cards, func(i, j int) bool {
		ai, aok := want[cards[i].Pin]
		bi, bok := want[cards[j].Pin]
		if aok != bok {
			return aok
		}
		if aok && bok {
			return ai < bi
		}
		return false
	})
	return cards
}

func (n *Node) noteDial(addr string, ok bool) {
	n.guard.Lock()
	defer n.guard.Unlock()
	if len(n.tried) >= 16 {
		n.tried = n.tried[1:]
	}
	state := "fail"
	if ok {
		state = "ok"
		n.route = "direct"
	}
	n.tried = append(n.tried, state+" "+addr)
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
	var ports []string
	for _, v := range h.Addrs() {
		if usable(v) && (*cpuOnly || !strings.HasPrefix(v.String(), "/ip4/127.")) {
			code.Addresses = append(code.Addresses, v.String()+"/p2p/"+h.ID().String())
			if p, err := v.ValueForProtocol(ma.P_TCP); err == nil {
				ports = append(ports, p)
			}
		}
	}
	n.releaseMaps()
	if !*cpuOnly {
		if mapped := infra.Observe(); mapped != "" {
			for _, p := range ports {
				code.Addresses = append(code.Addresses, "/ip4/"+mapped+"/tcp/"+p+"/p2p/"+h.ID().String())
			}
		}
		if n.mapAllowed() {
			for _, p := range ports {
				port, _ := strconv.Atoi(p)
				if ip, ext, release := infra.MapPublic(port); ip != "" && ext > 0 {
					code.Addresses = append(code.Addresses, "/ip4/"+ip+"/tcp/"+strconv.Itoa(ext)+"/p2p/"+h.ID().String())
					n.guard.Lock()
					n.pairMaps = append(n.pairMaps, release)
					n.guard.Unlock()
				}
			}
		}
	}
	code.Addresses = rankInvite(code.Addresses)
	if len(code.Addresses) > 16 {
		code.Addresses = code.Addresses[:16]
	}
	if len(code.Addresses) == 0 {
		h.Close()
		return Ticket{}, errors.New("no IPv4 address")
	}
	n.adoptLocalStation()
	n.rememberHost()
	for _, c := range n.stations() {
		if c.Role != "rendezvous" && len(code.Stations) < 4 {
			code.Stations = append(code.Stations, c.Pin)
			code.Cards = append(code.Cards, c.String())
		}
	}
	code.Issuer = n.h.ID().String()
	code.Version = version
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
		if json.NewEncoder(s).Encode(Pair{n.group, n.self().Addresses}) == nil {
			n.Lock()
			ids, err := storeContact(n.tag, s.Conn().RemotePeer().String())
			if err == nil {
				n.contacts = ids
			} else {
				diag("discovery", "could not persist pairing contact")
			}
			n.Unlock()
		}
		time.AfterFunc(2*time.Second, func() { stop(); h.Close() })
	})
	for _, c := range n.stations() {
		if c.Role != "rendezvous" {
			go n.reserve(pairContext, c, h, code.Secret)
		}
	}
	n.genesisReserve(pairContext, h, code.Secret)
	diag("invitation-registration", "invitation waiting for a peer")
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
	return Ticket{Link: "grgpu://invite/" + base64.RawURLEncoding.EncodeToString(b)}, nil
}
func validKey(v string) bool { _, e := hex.DecodeString(v); return e == nil && len(v) == 64 }
func (n *Node) redeem(ctx context.Context, t Ticket) (Pair, error) {
	var c Pass
	var v Pair
	raw := strings.Join(strings.Fields(t.Link), "")
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(raw, "grgpu://invite/"))
	if !strings.HasPrefix(raw, "grgpu://invite/") || e != nil || json.Unmarshal(b, &c) != nil || !validKey(c.Secret) || len(c.Addresses) == 0 || len(c.Addresses) > 16 || len(c.Stations) > 4 || len(c.Cards) > 4 {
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
	if c.Issuer != "" {
		if _, err := peer.Decode(c.Issuer); err != nil {
			return v, errors.New("ID · Invitation issuer is invalid / Άκυρο ID εκδότη")
		}
	}
	if t.ID != "" && c.Issuer != "" && t.ID != c.Issuer {
		return v, errors.New("ID · Code belongs to a different computer / Ο κωδικός ανήκει σε άλλον υπολογιστή")
	}
	if t.ID != "" && c.Issuer == "" {
		return v, errors.New("ID · This older invitation has no issuer ID. Paste the full code from Alpha 4 / Η παλιά πρόσκληση δεν έχει ID εκδότη")
	}
	if c.Expires <= time.Now().Unix() {
		return v, errors.New("EXPIRED · Check clocks or renew / Έλεγξε τα ρολόγια ή ζήτησε νέα πρόσκληση")
	}
	h, e := lib.New(lib.Identity(n.h.Peerstore().PrivKey(n.h.ID())), lib.PrivateNetwork(key(c.Secret)), lib.NoListenAddrs, lib.Transport(tcp.NewTCPTransport), lib.DisableRelay(), lib.DisableMetrics())
	if e != nil {
		return v, e
	}
	defer h.Close()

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
			n.noteDial(s, x == nil)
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
		if len(c.Cards) > 0 {
			_ = n.adopt(c.Cards)
		}
		for _, station := range n.relayOrder(c.Stations) {
			if station.Role == "rendezvous" || ctx.Err() != nil {
				continue
			}
			for i := 0; i < 2 && ctx.Err() == nil; i++ {
				if n.via(ctx, station, h, id, c.Secret) == nil {
					connected = true
					n.guard.Lock()
					n.route = "relay"
					n.guard.Unlock()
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
		for i := 0; i < 7 && ctx.Err() == nil && !connected; i++ {
			if i == 2 {
				probe, stop := context.WithTimeout(ctx, 3*time.Second)
				n.tryAlternateRelay(probe)
				stop()
			}
			relayCtx, relayCancel := context.WithTimeout(ctx, 3500*time.Millisecond)
			if n.genesisVia(relayCtx, h, id, c.Secret) == nil {
				connected = true
				n.guard.Lock()
				n.route = "genesis-relay"
				n.guard.Unlock()
			}
			relayCancel()
			if !connected {
				time.Sleep(400 * time.Millisecond)
			}
		}
	}
	if !connected {
		diag("genesis-relay", "issuer was not reached")
		return v, errors.New("ROUTE · Issuer unreachable or ticket withdrawn. Check shared station, NAT and firewall / Μη προσβάσιμος εκδότης ή ανάκληση. Έλεγξε κοινό Relay, NAT και τείχος προστασίας")
	}
	st, e := h.NewStream(ctx, id, pairProto)
	if e != nil {
		return v, errors.New("CHANNEL · Pairing failed / Αποτυχία ασφαλούς καναλιού")
	}
	defer st.Close()
	deadline, _ := ctx.Deadline()
	if x := time.Now().Add(5 * time.Second); x.Before(deadline) {
		deadline = x
	}
	st.SetDeadline(deadline)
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
	if c.Issuer != "" {
		for _, addr := range reply.Addresses {
			if p, err := address(addr); err == nil && p.ID.String() != c.Issuer {
				return v, denied
			}
		}
		if _, err := storeContact(groupTag(reply.Group), c.Issuer); err != nil {
			return v, err
		}
	}
	return reply.Pair, nil
}
