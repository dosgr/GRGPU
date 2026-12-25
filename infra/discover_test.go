// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package infra

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/pion/stun/v3"
)

func TestPlanCandidatesFallback(t *testing.T) {
	locals := []net.IP{net.ParseIP("10.0.2.15"), net.ParseIP("192.168.1.20")}
	primary, list, err := PlanCandidates("", 44001, "203.0.113.40", 0, locals, false)
	if err != nil {
		t.Fatal(err)
	}
	if primary != "203.0.113.40:44001" {
		t.Fatalf("stun fallback primary %s", primary)
	}
	if list[0] != primary || list[len(list)-1] != "127.0.0.1:44001" {
		t.Fatalf("chain %v", list)
	}
	primary, list, err = PlanCandidates("198.51.100.9:15432", 44001, "203.0.113.40", 0, locals, false)
	if err != nil || primary != "198.51.100.9:15432" || list[0] != primary {
		t.Fatalf("advertise wins %s %v %v", primary, list, err)
	}
	primary, _, err = PlanCandidates("", 9, "", 0, nil, true)
	if err != nil || primary != "127.0.0.1:9" {
		t.Fatalf("loopback %s %v", primary, err)
	}
	if _, _, err = PlanCandidates("http://bad", 9, "", 0, locals, false); err == nil {
		t.Fatal("accepted bad advertise")
	}
}

func TestClassifyNAT(t *testing.T) {
	if Classify(nil, "", true) != "Loopback" {
		t.Fatal("loopback")
	}
	if Classify([]net.IP{net.ParseIP("10.0.2.15")}, "203.0.113.8", false) != "VirtualBox NAT" {
		t.Fatal("vbox")
	}
	if Classify([]net.IP{net.ParseIP("100.64.1.8")}, "", false) != "CGNAT" {
		t.Fatal("cgnat local")
	}
	if Classify([]net.IP{net.ParseIP("192.168.1.4")}, "100.64.9.9", false) != "CGNAT" {
		t.Fatal("cgnat mapped")
	}
	if Classify([]net.IP{net.ParseIP("192.168.0.4")}, "203.0.113.2", false) != "Behind NAT" {
		t.Fatal("nat")
	}
	if Classify([]net.IP{net.ParseIP("203.0.113.2")}, "203.0.113.2", false) != "Direct" {
		t.Fatal("direct")
	}
	if class, conf := Assess([]net.IP{net.ParseIP("192.168.0.4")}, "203.0.113.2", false); class != "Behind NAT" || conf != "confirmed" {
		t.Fatalf("confirmed nat %s %s", class, conf)
	}
	if class, conf := Assess([]net.IP{net.ParseIP("192.168.0.4")}, "", false); class != "Behind NAT" || conf != "estimated" {
		t.Fatalf("estimated nat %s %s", class, conf)
	}
	if class, conf := Assess([]net.IP{net.ParseIP("100.64.1.8")}, "", false); class != "CGNAT" || conf != "confirmed" {
		t.Fatalf("confirmed cgnat %s %s", class, conf)
	}
}

func TestSTUNMappedIPv4(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		buf := make([]byte, 1500)
		n, addr, err := pc.ReadFrom(buf)
		if err != nil {
			return
		}
		req := new(stun.Message)
		req.Raw = append([]byte{}, buf[:n]...)
		if req.Decode() != nil {
			return
		}
		res, err := stun.Build(stun.NewTransactionIDSetter(req.TransactionID), stun.BindingSuccess, &stun.XORMappedAddress{IP: net.ParseIP("203.0.113.77"), Port: 3478})
		if err != nil {
			return
		}
		_, _ = pc.WriteTo(res.Raw, addr)
	}()
	ip, err := stunMappedIPv4([]string{pc.LocalAddr().String()}, time.Second)
	if err != nil || ip != "203.0.113.77" {
		t.Fatalf("stun %s %v", ip, err)
	}
}

func TestStationUsesSTUNAndTriesCandidates(t *testing.T) {
	prev := lookupSTUN
	lookupSTUN = func([]string, time.Duration) (string, error) { return "203.0.113.55", nil }
	observeMu.Lock()
	observeIP, observeAt = "", time.Time{}
	observeMu.Unlock()
	defer func() {
		lookupSTUN = prev
		observeMu.Lock()
		observeIP, observeAt = "", time.Time{}
		observeMu.Unlock()
	}()
	path := filepath.Join(t.TempDir(), "key")
	h, err := Start(Config{Role: "bundle", Listen: "0.0.0.0:0", Limit: 8, Minutes: 1, MiB: 1, KiBs: 1024}, path)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close()
	card, err := Parse(h.Card())
	if err != nil {
		t.Fatal(err)
	}
	if card.Address != "203.0.113.55:"+strconv.Itoa(h.State().Port) {
		t.Fatalf("primary %s", card.Address)
	}
	if len(card.Candidates) < 2 {
		t.Fatalf("candidates %v", card.Candidates)
	}
	seed, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	priv := ed25519.NewKeyFromSeed(seed)
	card.Address = "10.0.2.15:9"
	card.Candidates = []string{"10.0.2.15:9", "127.0.0.1:" + strconv.Itoa(h.State().Port)}
	card.Signature = hex.EncodeToString(ed25519.Sign(priv, card.bytes()))
	if _, err = Parse(card.String()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	conn, _, err := Open(ctx, card, Request{Op: "ping"})
	if err != nil {
		t.Fatal("candidate fallback", err)
	}
	conn.Close()
	if h.State().Reach == "" || len(h.State().Probes) == 0 {
		t.Fatal("reachability probe missing")
	}
}

func TestDialOrderPrefersLoopbackOnSameHost(t *testing.T) {
	locals := localIPv4()
	if len(locals) == 0 {
		t.Skip("no local IPv4")
	}
	card := Card{Address: locals[0].String() + ":45111", Candidates: []string{locals[0].String() + ":45111", "127.0.0.1:45111"}}
	order := DialOrder(card)
	if len(order) < 2 || order[0] != "127.0.0.1:45111" {
		t.Fatalf("same host order %v", order)
	}
	remote := Card{Address: "203.0.113.10:45111", Candidates: []string{"203.0.113.10:45111", "127.0.0.1:45111"}}
	order = DialOrder(remote)
	if order[0] != "203.0.113.10:45111" {
		t.Fatalf("remote order %v", order)
	}
}
