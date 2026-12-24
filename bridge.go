// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT · see AUTHORS.md
package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/libp2p/go-libp2p/core/control"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
	"grgpu/infra"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

var stationOnly = flag.Bool("station-only", false, "test relay path without app direct dials / δοκιμή relay")

type Links struct {
	guard     sync.Mutex
	cards     []infra.Card
	stopLinks context.CancelFunc
	tunnels   sync.Map
	targets   map[string]bool
	local     *infra.Hub
	health    map[string]string
}
type record struct {
	ID        string
	Addresses []string
	Until     int64
}

func (n *Node) stations() []infra.Card {
	n.guard.Lock()
	defer n.guard.Unlock()
	return append([]infra.Card{}, n.cards...)
}
func (n *Node) networkInfo() map[string]any {
	n.guard.Lock()
	defer n.guard.Unlock()
	var list []map[string]string
	for _, c := range n.cards {
		list = append(list, map[string]string{"Pin": c.Pin, "Role": c.Role, "Health": n.health[c.Pin]})
	}
	out := map[string]any{"Stations": list}
	if n.local != nil {
		out["Host"] = n.local.State()
	}
	return out
}
func (n *Node) shutdownLinks() {
	n.guard.Lock()
	defer n.guard.Unlock()
	if n.stopLinks != nil {
		n.stopLinks()
	}
	if n.local != nil {
		n.local.Close()
	}
}
func (n *Node) configure(raw string, save bool) error {
	var cards []infra.Card
	seen := map[string]bool{}
	for _, line := range strings.Fields(raw) {
		c, e := infra.Parse(line)
		if e != nil {
			if !save {
				continue
			}
			return infra.Err
		}
		if *cpuOnly {
			ip, _, _ := net.SplitHostPort(c.Address)
			if !net.ParseIP(ip).IsLoopback() {
				return infra.Err
			}
		}
		if seen[c.Pin] || len(cards) >= 4 {
			return infra.Err
		}
		seen[c.Pin] = true
		cards = append(cards, c)
	}
	n.guard.Lock()
	defer n.guard.Unlock()
	if save {
		if e := write("stations", []byte(raw)); e != nil {
			return e
		}
	}
	if n.stopLinks != nil {
		n.stopLinks()
	}
	n.cards = cards
	n.health = map[string]string{}
	n.targets = map[string]bool{}
	for _, s := range strings.Split(read("peers-"+n.tag), ",") {
		if a, e := address(s); e == nil {
			n.targets[a.ID.String()] = true
		}
	}
	ctx, cancel := context.WithCancel(n.ctx)
	n.stopLinks = cancel
	for index, c := range cards {
		if c.Role != "rendezvous" {
			go n.reserve(ctx, c, n.h, n.group)
		}
		go n.track(ctx, c, index)
	}
	return nil
}
func bridge(ctx context.Context, a, b net.Conn) {
	defer a.Close()
	defer b.Close()
	done := make(chan bool, 2)
	go func() { io.Copy(a, b); done <- true }()
	go func() { io.Copy(b, a); done <- true }()
	select {
	case <-ctx.Done():
	case <-done:
	}
}
func (n *Node) reserve(ctx context.Context, c infra.Card, h host.Host, secret string) {
	var addr string
	for _, a := range h.Addrs() {
		if usable(a) {
			port, _ := a.ValueForProtocol(ma.P_TCP)
			addr = "127.0.0.1:" + port
			break
		}
	}
	if addr == "" {
		return
	}
	for ctx.Err() == nil {
		remote, _, e := infra.Open(ctx, c, infra.Request{Op: "wait", Slot: infra.Slot(secret, h.ID().String())})
		if e != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(800 * time.Millisecond):
			}
			continue
		}
		local, e := net.DialTimeout("tcp4", addr, 2*time.Second)
		if e != nil {
			remote.Close()
			return
		}
		port := local.LocalAddr().(*net.TCPAddr).Port
		n.tunnels.Store(port, true)
		go func() { bridge(ctx, local, remote); n.tunnels.Delete(port) }()
	}
}
func (n *Node) via(ctx context.Context, c infra.Card, h host.Host, id peer.ID, secret string) error {
	remote, _, e := infra.Open(ctx, c, infra.Request{Op: "dial", Slot: infra.Slot(secret, id.String())})
	if e != nil {
		return e
	}
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		remote.Close()
		return e
	}
	port := l.Addr().(*net.TCPAddr).Port
	n.tunnels.Store(port, true)
	go func() {
		defer l.Close()
		defer n.tunnels.Delete(port)
		l.SetDeadline(time.Now().Add(6 * time.Second))
		local, e := l.Accept()
		if e != nil {
			remote.Close()
			return
		}
		l.Close()
		bridge(ctx, local, remote)
	}()
	p, _ := peer.AddrInfoFromString(fmt.Sprintf("/ip4/127.0.0.1/tcp/%d/p2p/%s", port, id))
	sub, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	return h.Connect(sub, *p)
}
func (n *Node) track(ctx context.Context, c infra.Card, index int) {
	key := sha256.Sum256([]byte("GRGPU2 discovery " + n.group))
	block, _ := aes.NewCipher(key[:])
	aead, _ := cipher.NewGCM(block)
	me := n.h.ID().String()
	for tick := 0; ctx.Err() == nil; tick++ {
		if tick%3 == 0 {
			q := infra.Request{Op: "ping"}
			if c.Role != "relay" {
				b, _ := json.Marshal(record{me, n.self().Addresses, time.Now().Unix() + 35})
				nonce := make([]byte, aead.NonceSize())
				rand.Read(nonce)
				q = infra.Request{Op: "list", Room: infra.Slot(n.group, "directory"), Slot: infra.Slot(n.group, me), Value: base64.RawStdEncoding.EncodeToString(aead.Seal(nonce, nonce, b, nil))}
			}
			start := time.Now()
			conn, r, e := infra.Open(ctx, c, q)
			status := "Offline / Εκτός"
			if e == nil {
				conn.Close()
				status = fmt.Sprintf("Online · %d ms", time.Since(start).Milliseconds())
				for _, v := range r.Values {
					data, x := base64.RawStdEncoding.DecodeString(v)
					if x != nil || len(data) < aead.NonceSize() {
						continue
					}
					b, x := aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], nil)
					var rec record
					if x != nil || json.Unmarshal(b, &rec) != nil || rec.ID == me || rec.Until < time.Now().Unix() || rec.Until > time.Now().Unix()+60 {
						continue
					}
					if _, x := peer.Decode(rec.ID); x != nil {
						continue
					}
					n.guard.Lock()
					if len(n.targets) < 48 {
						n.targets[rec.ID] = true
					}
					n.guard.Unlock()
					for _, s := range rec.Addresses {
						if a, x := address(s); x == nil && a.ID.String() == rec.ID {
							n.try(*a)
						}
					}
				}
			}
			n.guard.Lock()
			n.health[c.Pin] = status
			n.guard.Unlock()
		}
		if tick > index && c.Role != "rendezvous" {
			n.guard.Lock()
			var all []string
			for id := range n.targets {
				all = append(all, id)
			}
			n.guard.Unlock()
			for _, id := range all {
				p, e := peer.Decode(id)
				if e == nil && id != me && len(n.h.Network().ConnsToPeer(p)) == 0 && ctx.Err() == nil {
					if n.via(ctx, c, n.h, p, n.group) == nil {
						go n.probe(p)
					}
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

// In forced test mode even discovery-driven dials must use a live bridge.
type relayGate struct{ n *Node }

func (g relayGate) InterceptPeerDial(peer.ID) bool { return true }
func (g relayGate) InterceptAddrDial(_ peer.ID, a ma.Multiaddr) bool {
	ip, _ := a.ValueForProtocol(ma.P_IP4)
	p, _ := a.ValueForProtocol(ma.P_TCP)
	num, _ := strconv.Atoi(p)
	_, ok := g.n.tunnels.Load(num)
	return ip == "127.0.0.1" && ok
}
func (g relayGate) InterceptAccept(a network.ConnMultiaddrs) bool { return true }
func (g relayGate) InterceptSecured(_ network.Direction, _ peer.ID, a network.ConnMultiaddrs) bool {
	return g.InterceptAddrDial("", a.RemoteMultiaddr())
}
func (g relayGate) InterceptUpgraded(network.Conn) (bool, control.DisconnectReason) { return true, 0 }
