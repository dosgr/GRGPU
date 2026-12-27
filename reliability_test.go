// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestReplayCreditAndConsent(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	defer func() { *dir = old }()
	n := &Node{ctx: context.Background(), mode: "on", cfg: Policy{Engine: "cpu", Duty: 100, Watts: 100, Wh: 100, Credits: true}, saved: Ledger{Accepted: map[string]bool{}}}
	n.acl = map[string]Access{"alice": {Engine: "cpu"}}
	w := Shard{Manifest{fractal, 128, 64, true}, random(16), 0, 1}
	first := n.provide("alice", w, "cpu")
	if first.Error != "" || !first.Credit {
		t.Fatal(first.Error)
	}
	w.Attempt++
	next := n.provide("alice", w, "cpu")
	if !bytes.Equal(first.Pixels, next.Pixels) || next.Work.Attempt != 2 {
		t.Fatal("replay did not return original bytes")
	}
	if count := len(n.saved.History); count != 3 {
		t.Fatal("unexpected repeat execution", count)
	}
	if n.receipt("bob", w) || !n.receipt("alice", w) || !n.receipt("alice", w) || n.saved.Plus != 1 {
		t.Fatal("receipt accounting")
	}
	var persisted Ledger
	if json.Unmarshal([]byte(read("ledger.json")), &persisted) != nil || persisted.Plus != 1 {
		t.Fatal("durability")
	}
	w.Iterations++
	if n.provide("alice", w, "cpu").Error == "" {
		t.Fatal("altered manifest accepted")
	}
	w.Iterations--
	delete(n.acl, "alice")
	if n.provide("alice", w, "cpu").Error == "" {
		t.Fatal("revoked replay allowed")
	}
}
func TestRelayErrorCorrelation(t *testing.T) {
	a, b := make(chan meshMsg, 1), make(chan meshMsg, 1)
	relayClient.Lock()
	relayClient.ids["dial-1"] = "slot1"
	relayClient.pending["slot1"] = a
	relayClient.pending["slot2"] = b
	relayClient.Unlock()
	defer func() {
		relayClient.Lock()
		defer relayClient.Unlock()
		delete(relayClient.ids, "dial-1")
		delete(relayClient.pending, "slot1")
		delete(relayClient.pending, "slot2")
	}()
	n := new(Node)
	n.onRelayMessage(meshMsg{ID: "unrelated", Op: "error"})
	if len(a)+len(b) != 0 {
		t.Fatal("unrelated error delivered")
	}
	n.onRelayMessage(meshMsg{ID: "dial-1", Op: "error"})
	if len(a) != 1 || len(b) != 0 {
		t.Fatal("wrong dial received failure")
	}
}
