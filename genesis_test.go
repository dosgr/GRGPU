// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"bytes"
	"context"
	"fmt"
	lib "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	client "github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/client"
	rv2 "github.com/libp2p/go-libp2p/p2p/protocol/circuitv2/relay"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestWhitelist(t *testing.T) {
	for _, s := range []Shard{{Manifest{"shell", 128, 32, false}, random(16), 0, 1}, {Manifest{"mandelbrot-i32-v1", 4096, 128, false}, random(16), 0, 1}, {Manifest{"mandelbrot-i32-v1", 128, 32, false}, "../etc", 0, 1}, {Manifest{"mandelbrot-i32-v1", 128, 32, false}, random(16), -32, 1}} {
		if s.valid() {
			t.Fatal(s)
		}
	}
	n := &Node{mode: "off"}
	w := Shard{Manifest{"mandelbrot-i32-v1", 128, 32, false}, random(16), 0, 1}
	if n.provide("a", w, "").Error != "unavailable" {
		t.Fatal("requires opt-in")
	}
	for _, bad := range []string{"{\"cmd\":\"no\"}", "{}{}", strings.Repeat("x", 131073)} {
		if _, e := recv(strings.NewReader(bad)); e == nil {
			t.Fatal("invalid input")
		}
	}
}
func TestLocalOnly(t *testing.T) {
	n := &Node{base: "http://127.0.0.1:8899/", token: random(32)}
	for _, test := range []struct{ url, token, origin string }{{n.base, "", ""}, {n.base, n.token, "https://other.invalid"}, {"http://other.invalid/", n.token, ""}} {
		r := httptest.NewRequest("POST", test.url+"api/invite", nil)
		r.Header.Set("X-Genesis", test.token)
		r.Header.Set("Origin", test.origin)
		w := httptest.NewRecorder()
		n.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
}
func TestLimits(t *testing.T) {
	n := &Node{cfg: Policy{Temp: 70, Wh: 1, Watts: 100, Engine: "cpu"}}
	if n.risk() != "thermal" {
		t.Fatal("missing sensor")
	}
	n.hw.Temp = 71
	if n.risk() != "thermal" {
		t.Fatal("overheat")
	}
	n.hw.Temp = 50
	n.saved.UsedMS = 3600000
	if n.risk() != "energy" {
		t.Fatal("energy")
	}
	n.saved.UsedMS = 0
	n.cfg.Engine = "webgpu"
	if n.risk() != "heartbeat-timeout" {
		t.Fatal("no gpu browser")
	}
}
func TestCancel(t *testing.T) {
	ctx, c := context.WithCancel(context.Background())
	c()
	if render(ctx, Shard{Manifest: Manifest{Size: 256}}, 100) != nil {
		t.Fatal("cancel")
	}
}
func TestPrivateCircuit(t *testing.T) {
	ctx, c := context.WithTimeout(context.Background(), 15*time.Second)
	defer c()
	g := key(random(32))
	makePeer := func(k []byte) host.Host {
		h, e := lib.New(lib.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"), lib.PrivateNetwork(k), lib.Transport(tcp.NewTCPTransport), lib.EnableRelay())
		if e != nil {
			t.Fatal(e)
		}
		t.Cleanup(func() { h.Close() })
		return h
	}
	a, b, r := makePeer(g), makePeer(g), makePeer(g)
	svc, e := rv2.New(r)
	if e != nil {
		t.Fatal(e)
	}
	defer svc.Close()
	ri := peer.AddrInfo{ID: r.ID(), Addrs: r.Addrs()}
	if _, e = client.Reserve(ctx, b, ri); e != nil {
		t.Fatal(e)
	}
	target, e := address(fmt.Sprintf("%s/p2p/%s/p2p-circuit/p2p/%s", r.Addrs()[0], r.ID(), b.ID()))
	if e != nil {
		t.Fatal(e)
	}
	b.SetStreamHandler(protocolName, func(s network.Stream) { defer s.Close(); io.Copy(s, s) })
	ctx = network.WithAllowLimitedConn(ctx, "test")
	if e = a.Connect(ctx, *target); e != nil {
		t.Fatal(e)
	}
	s, e := a.NewStream(ctx, b.ID(), protocolName)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.SetDeadline(time.Now().Add(4 * time.Second))
	if !s.Conn().Stat().Limited {
		t.Fatal("expected relay")
	}
	msg := []byte("GRGPU relay v2 verified")
	s.Write(msg)
	s.CloseWrite()
	out, e := io.ReadAll(s)
	if e != nil || !bytes.Equal(out, msg) {
		t.Fatal(e, string(out))
	}
	t.Log("circuit-v2", s.Conn().ConnState().Security, string(out))
	other := makePeer(key(random(32)))
	short, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if other.Connect(short, ri) == nil {
		t.Fatal("different group admitted")
	}
}
