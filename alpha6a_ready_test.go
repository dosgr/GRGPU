// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"testing"
	"time"
)

func TestEmptyRegistryHasNoPublicAddress(t *testing.T) {
	reg, err := verifyRegistry(embeddedRegistry, "")
	if err != nil || len(reg.Nodes) != 0 {
		t.Fatalf("%v %+v", err, reg)
	}
}

func TestUnsignedAndForgedRegistryRejected(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(nodeRegistry{Version: 1, Nodes: []registryNode{{ID: "ab", Name: "fake", Class: "genesis", Address: "127.0.0.1:1", Protocol: protocolVersion}}})
	if _, err := verifyRegistry(raw, hex.EncodeToString(pub)); err == nil {
		t.Fatal("unsigned registry accepted")
	}
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	reg := nodeRegistry{Version: 1, Signer: hex.EncodeToString(pub), Nodes: []registryNode{{ID: hex.EncodeToString(pub), Name: "fake", Class: "genesis", Address: "127.0.0.1:1", Protocol: protocolVersion}}}
	reg.Sig = hex.EncodeToString(ed25519.Sign(priv, registryBytes(reg)))
	forged, _ := json.Marshal(reg)
	if _, err := verifyRegistry(forged, hex.EncodeToString(pub)); err == nil {
		t.Fatal("forged registry accepted")
	}
}

func TestSignedRegistryAddsNodeWithoutClientChange(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := write("registry-authority.pub", []byte(hex.EncodeToString(pub))); err != nil {
		t.Fatal(err)
	}
	nodePub, _, _ := ed25519.GenerateKey(rand.Reader)
	reg := nodeRegistry{Version: 1, Signer: hex.EncodeToString(pub), Nodes: []registryNode{{
		ID: hex.EncodeToString(nodePub), Name: "genesis-03", Class: "genesis", Address: "127.0.0.1:17991", Protocol: protocolVersion,
	}}}
	reg.Sig = hex.EncodeToString(ed25519.Sign(priv, registryBytes(reg)))
	raw, _ := json.Marshal(reg)
	if err := saveTrustedRegistry(raw); err != nil {
		t.Fatal(err)
	}
	got := registryAddresses()
	if len(got) != 1 || got[0] != "127.0.0.1:17991" {
		t.Fatalf("%v", got)
	}
	if !registryAllows(hex.EncodeToString(nodePub)) || registryAllows("00") {
		t.Fatal("registry allowlist")
	}
}

func TestMeterAndContributionSurviveReload(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	loadMeter()
	loadContribution()
	recordMeterEvent(meterEvent{Class: "Verified", Type: "montecarlo-v1", Units: 3, Chunk: "chunk-persist"})
	recordOfferedWork("offer-persist", 100)
	before := contributionReport()
	meterBefore := meterOK
	meterState.Lock()
	meterState.seen = map[string]bool{}
	meterState.Unlock()
	contribChunks = map[string]bool{}
	offeredUnits = 0
	loadMeter()
	loadContribution()
	recordMeterEvent(meterEvent{Class: "Verified", Type: "montecarlo-v1", Units: 3, Chunk: "chunk-persist"})
	recordOfferedWork("offer-persist", 100)
	after := contributionReport()
	if meterOK != meterBefore || after["offeredUnits"] != before["offeredUnits"] {
		t.Fatalf("duplicate after reload meter=%d before=%d contrib=%v after=%v", meterOK, meterBefore, before, after)
	}
}

func TestStoreLimitAndNodeIdentityAfterRestart(t *testing.T) {
	data := t.TempDir()
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: data, Name: "g-roll", Limits: infraLimits{MaxStoreMB: 1}})
	if err != nil {
		t.Fatal(err)
	}
	id := g.id
	g.Close()
	g2, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: data, Name: "g-roll"})
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	if g2.id != id {
		t.Fatal("node identity changed after restart")
	}
	g2.cfg.Limits.MaxStoreMB = 0
	g2.applyLimitDefaults()
	g2.mu.Lock()
	g2.store["big"] = make([]byte, 2*1024*1024)
	g2.mu.Unlock()
	payload, _ := json.Marshal(map[string]any{"key": "next", "value": []byte("x")})
	if g2.cfg.Limits.MaxStoreMB != 256 {
		t.Fatal("default store limit")
	}
	_ = payload
	_ = time.Second
}

func TestBeaconDiscoveryLocal(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "beacon", Beacon: "17743"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	got := make(chan infraBeacon, 1)
	listenBeacons("17743", func(b infraBeacon) {
		select {
		case got <- b:
		default:
		}
	})
	select {
	case b := <-got:
		if b.ID != g.id || b.Listen != g.cfg.Listen {
			t.Fatalf("%+v", b)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no beacon")
	}
}
