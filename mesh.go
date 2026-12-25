// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	routing "github.com/libp2p/go-libp2p/p2p/discovery/routing"
	ma "github.com/multiformats/go-multiaddr"
	"grgpu/infra"
	"io"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"
)

const protocolName = "/grgpu/genesis/0.1.0"

type Info struct {
	Authorized                  bool
	Route                       string
	ID, Mode, Engine, Transport string
	HW                          Hardware
	Busy                        bool
	Addresses                   []string
	Duty                        int
}
type Message struct {
	Kind, Error string
	Info        *Info
	Peers       []string
	Work        *Shard
	Pixels      []byte
	MS          int64
	Credit      bool
}

func usable(a ma.Multiaddr) bool {
	s, e := a.ValueForProtocol(ma.P_IP4)
	ip := net.ParseIP(s)
	if e != nil || ip == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || (*cpuOnly && !ip.IsLoopback()) {
		return false
	}
	p := a.Protocols()
	return (len(p) == 2 || len(p) == 4 && p[2].Code == ma.P_P2P && p[3].Code == ma.P_CIRCUIT) && p[0].Code == ma.P_IP4 && p[1].Code == ma.P_TCP
}
func address(s string) (*peer.AddrInfo, error) {
	if len(s) > 400 {
		return nil, fmt.Errorf("address too long")
	}
	a, e := peer.AddrInfoFromString(s)
	if e != nil || len(a.Addrs) != 1 || !usable(a.Addrs[0]) {
		return nil, fmt.Errorf("use /ip4/IP/tcp/PORT/p2p/ID")
	}
	return a, nil
}
func (n *Node) HandlePeerFound(a peer.AddrInfo) { n.try(a) }
func (n *Node) try(a peer.AddrInfo) {
	if *stationOnly || n.ctx.Err() != nil || a.ID == n.h.ID() || len(n.h.Network().ConnsToPeer(a.ID)) > 0 || len(n.h.Network().Peers()) >= 48 {
		return
	}
	var addrs []ma.Multiaddr
	for _, v := range a.Addrs {
		if usable(v) {
			addrs = append(addrs, v)
		}
	}
	if len(addrs) == 0 {
		return
	}
	a.Addrs = addrs
	select {
	case n.dial <- struct{}{}:
	default:
		return
	}
	go func() {
		defer func() { <-n.dial }()
		ctx, c := context.WithTimeout(n.ctx, 5*time.Second)
		defer c()
		if n.h.Connect(ctx, a) == nil {
			n.probe(a.ID)
		}
	}()
}
func (n *Node) self() Info {
	mapped := ""
	if !*cpuOnly {
		mapped = infra.Observe()
	}
	n.Lock()
	defer n.Unlock()
	i := Info{ID: n.h.ID().String(), Mode: n.mode, Engine: n.cfg.Engine, HW: n.hw, Busy: n.active > 0, Duty: n.cfg.Duty}
	if gpuEngine(i.Engine) && n.gpu.adapter != "" {
		// Hardware inventory alone does not identify the browser's rendering path.
		i.HW.GPU = "[" + n.gpu.adapter + "] " + i.HW.GPU
		if len(i.HW.GPU) > 256 {
			i.HW.GPU = "[" + n.gpu.adapter + "]"
		}
		if n.gpu.adapter == "software" {
			i.HW.VRAM = 0
		}
	}
	for _, a := range n.h.Addrs() {
		if usable(a) {
			i.Addresses = append(i.Addresses, a.String()+"/p2p/"+i.ID)
		}
	}
	if mapped != "" {
		for _, a := range n.h.Addrs() {
			if p, err := a.ValueForProtocol(ma.P_TCP); err == nil {
				cand := "/ip4/" + mapped + "/tcp/" + p + "/p2p/" + i.ID
				if _, err := address(cand); err == nil && len(i.Addresses) < 12 {
					dup := false
					for _, have := range i.Addresses {
						if have == cand {
							dup = true
						}
					}
					if !dup {
						i.Addresses = append(i.Addresses, cand)
					}
				}
			}
		}
	}
	return i
}
func (n *Node) peers() []Info {
	var list []Info
	for _, id := range n.h.Network().Peers() {
		n.Lock()
		info, ok := n.infos[id.String()]
		n.Unlock()
		if ok {
			list = append(list, info)
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}
func (n *Node) discover() {
	rd := routing.NewRoutingDiscovery(n.kad)
	next := time.Now().Add(time.Second)
	last := 0
	for tick := 0; ; tick++ {
		if n.ctx.Err() != nil {
			return
		}
		n.Lock()
		var all []string
		for s := range n.known {
			all = append(all, s)
		}
		for id := range n.infos {
			p, _ := peer.Decode(id)
			if len(n.h.Network().ConnsToPeer(p)) == 0 {
				delete(n.infos, id)
			}
		}
		n.Unlock()
		for _, s := range all {
			if a, e := address(s); e == nil {
				n.try(*a)
			}
		}
		peers := n.h.Network().Peers()
		for _, p := range peers {
			go n.probe(p)
		}
		if len(peers) > 0 && (time.Now().After(next) || last == 0 || tick == 3) {
			next = time.Now().Add(2 * time.Minute)
			go func() {
				ctx, c := context.WithTimeout(n.ctx, 12*time.Second)
				defer c()
				if n.kad.RoutingTable().Size() == 0 {
					return
				}
				ns := "grgpu/" + n.tag + "/render-v1"
				rd.Advertise(ctx, ns)
				ch, e := rd.FindPeers(ctx, ns)
				if e != nil {
					return
				}
				for a := range ch {
					if a.ID != n.h.ID() {
						n.Lock()
						n.hits++
						n.Unlock()
						n.try(a)
					}
				}
			}()
		}
		last = len(peers)
		wait := 20 * time.Second
		if tick < 5 {
			wait = 2 * time.Second
		}
		select {
		case <-n.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
func (n *Node) probe(p peer.ID) {
	ctx, c := context.WithTimeout(n.ctx, 8*time.Second)
	defer c()
	r, e := n.exchange(ctx, p, Message{Kind: "caps"})
	if e != nil || r.Info == nil || r.Info.ID != p.String() {
		return
	}
	i := *r.Info
	if len(i.HW.GPU) > 256 || len(i.HW.CPU) > 256 || len(i.Addresses) > 12 || len(r.Peers) > 32 || i.HW.Threads < 0 || i.HW.Threads > 4096 || i.HW.RAM > 1e8 || i.HW.VRAM > 1e8 {
		return
	}
	i.Transport = "TCP"
	for _, c := range n.h.Network().ConnsToPeer(p) {
		i.Route = "unknown"
		if s, e := c.RemoteMultiaddr().ValueForProtocol(ma.P_IP4); e == nil {
			ip := net.ParseIP(s)
			if ip.IsLoopback() {
				i.Route = "loopback"
			} else if ip.IsPrivate() {
				i.Route = "private"
			} else if ip.IsGlobalUnicast() {
				i.Route = "external"
			}
		}
		port, _ := c.RemoteMultiaddr().ValueForProtocol(ma.P_TCP)
		num, _ := strconv.Atoi(port)
		_, tunnel := n.tunnels.Load(num)
		if c.Stat().Limited || tunnel && i.Route == "loopback" {
			i.Route = "relay"
			i.Transport = "Relay"
		} else {
			i.Transport = string(c.ConnState().Security)
		}
	}
	n.Lock()
	n.infos[i.ID] = i
	n.Unlock()
	if *pex {
		for _, s := range r.Peers {
			if a, e := address(s); e == nil && a.ID != n.h.ID() && a.ID != p {
				n.Lock()
				n.pexHits++
				n.Unlock()
				n.try(*a)
			}
		}
	}
}
func recv(r io.Reader) (m Message, e error) {
	b, e := io.ReadAll(io.LimitReader(r, 131073))
	if e != nil || len(b) > 131072 {
		return m, fmt.Errorf("frame length")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	e = d.Decode(&m)
	if e == nil && d.Decode(new(any)) != io.EOF {
		e = fmt.Errorf("invalid trailer")
	}
	return
}
func (n *Node) exchange(ctx context.Context, id peer.ID, q Message) (m Message, e error) {
	s, e := n.h.NewStream(network.WithAllowLimitedConn(ctx, "grgpu"), id, protocolName)
	if e != nil {
		return m, e
	}
	defer s.Close()
	stop := context.AfterFunc(ctx, func() { s.Reset() })
	defer stop()
	s.SetDeadline(time.Now().Add(22 * time.Second))
	if e = json.NewEncoder(s).Encode(q); e != nil {
		return
	}
	s.CloseWrite()
	m, e = recv(s)
	if e == nil && m.Error != "" {
		e = fmt.Errorf("%.80s", m.Error)
	}
	return
}
func (n *Node) inbound(s network.Stream) {
	select {
	case n.streams <- struct{}{}:
		defer func() { <-n.streams }()
	default:
		s.Reset()
		return
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(5 * time.Second))
	q, e := recv(s)
	if e != nil {
		return
	}
	s.SetDeadline(time.Now().Add(21 * time.Second))
	var r Message
	switch q.Kind {
	case "caps":
		i := n.self()
		n.Lock()
		i.Authorized = n.allowed(s.Conn().RemotePeer().String())
		n.Unlock()
		r.Info = &i
		if *pex {
			for _, p := range n.peers() {
				for _, v := range p.Addresses {
					if a, e := address(v); e == nil && a.ID.String() == p.ID && len(r.Peers) < 24 {
						r.Peers = append(r.Peers, v)
						break
					}
				}
			}
		}
	case "render":
		if q.Work == nil {
			return
		}
		want := ""
		if q.Info != nil {
			want = q.Info.Engine
		}
		r = n.provide(s.Conn().RemotePeer().String(), *q.Work, want)
	case "receipt":
		if q.Work == nil {
			return
		}
		n.receipt(s.Conn().RemotePeer().String(), *q.Work)
	default:
		return
	}
	json.NewEncoder(s).Encode(r)
}
func (n *Node) connect(s string) error {
	a, e := address(s)
	if e != nil {
		return e
	}
	n.Lock()
	if len(n.known) >= 48 {
		n.Unlock()
		return fmt.Errorf("seed limit")
	}
	n.known[s] = true
	var list []string
	for k := range n.known {
		list = append(list, k)
	}
	err := write("peers-"+n.tag, []byte(strings.Join(list, ",")))
	n.Unlock()
	n.try(*a)
	return err
}
