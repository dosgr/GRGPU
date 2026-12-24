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
	acl    map[string]Access
	pair   host.Host
	expiry int64
	owner  string
	began  int64
}
type Pass struct {
	Secret    string
	Addresses []string
	Expires   int64
}
type Ticket struct{ Link string }
type Pair struct {
	Group     string
	Addresses []string
}

var denied = errors.New("invalid or expired access")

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
	code := Pass{Secret: random(32), Expires: time.Now().Unix() + a.Seconds}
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
		if n.pair != h || time.Now().Unix() >= code.Expires || a.ID != "" && s.Conn().RemotePeer().String() != a.ID {
			n.Unlock()
			return
		}
		n.pair = nil
		n.expiry = 0
		n.Unlock()
		json.NewEncoder(s).Encode(Pair{n.group, n.self().Addresses})
		time.AfterFunc(time.Second, func() { h.Close() })
	})
	time.AfterFunc(time.Until(time.Unix(code.Expires, 0)), func() {
		n.Lock()
		if n.pair == h {
			n.pair = nil
			n.expiry = 0
		}
		n.Unlock()
		h.Close()
	})
	b, _ := json.Marshal(code)
	return Ticket{"grgpu://invite/" + base64.RawURLEncoding.EncodeToString(b)}, nil
}
func validKey(v string) bool { _, e := hex.DecodeString(v); return e == nil && len(v) == 64 }
func (n *Node) redeem(t Ticket) (Pair, error) {
	var c Pass
	var v Pair
	b, e := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(t.Link, "grgpu://invite/"))
	if e != nil || json.Unmarshal(b, &c) != nil || !validKey(c.Secret) || len(c.Addresses) > 16 || c.Expires <= time.Now().Unix() {
		return v, denied
	}
	h, e := lib.New(lib.Identity(n.h.Peerstore().PrivKey(n.h.ID())), lib.PrivateNetwork(key(c.Secret)), lib.NoListenAddrs, lib.Transport(tcp.NewTCPTransport), lib.DisableRelay(), lib.DisableMetrics())
	if e != nil {
		return v, e
	}
	defer h.Close()
	ctx, cancel := context.WithTimeout(n.ctx, 10*time.Second)
	defer cancel()
	for _, s := range c.Addresses {
		p, e := address(s)
		if e != nil {
			continue
		}
		timeout, stop := context.WithTimeout(ctx, 2500*time.Millisecond)
		e = h.Connect(timeout, *p)
		stop()
		if e != nil {
			continue
		}
		st, e := h.NewStream(ctx, p.ID, pairProto)
		if e != nil {
			continue
		}
		defer st.Close()
		st.SetDeadline(time.Now().Add(4 * time.Second))
		if json.NewDecoder(io.LimitReader(st, 16384)).Decode(&v) == nil && validKey(v.Group) {
			return v, nil
		}
	}
	return Pair{}, denied
}
