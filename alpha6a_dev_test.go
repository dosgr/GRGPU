// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPairingExpiryRevokeAndAllowlist(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	id, payload, err := createTestPair("node-a", 60)
	if err != nil || payload == "" || id == "" {
		t.Fatal(err)
	}
	if payload[:18] != "grgpu-test-pair-v1" {
		t.Fatal("pairing payload kind")
	}
	token, err := acceptTestPair(payload, "node-a")
	if err != nil {
		t.Fatal(err)
	}
	if err := authorizeTestToken(token, "ping"); err != nil {
		t.Fatal(err)
	}
	if err := authorizeTestToken(token, "shell"); err == nil {
		t.Fatal("shell accepted")
	}
	if err := revokeTestPair(id); err != nil {
		t.Fatal(err)
	}
	if err := authorizeTestToken(token, "ping"); err == nil {
		t.Fatal("revoked token accepted")
	}
	if _, err := acceptTestPair("grgpu-recovery-v1.not-a-pair.1", "node-a"); err == nil {
		t.Fatal("recovery payload accepted as pairing")
	}
}

func TestInfraStatusProtocolAndFailover(t *testing.T) {
	a, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "g1", Roles: []string{"relay"}})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "g2", Peers: []string{a.cfg.Listen}, Roles: []string{"relay", "sync"}})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		b.mu.Lock()
		n := len(b.peers)
		b.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	nodes := probeInfra([]string{a.cfg.Listen, b.cfg.Listen}, nil)
	if len(nodes) != 2 || nodes[0]["online"] != true || nodes[1]["online"] != true {
		t.Fatalf("%v", nodes)
	}
	if nodes[0]["protocol"] != protocolVersion {
		t.Fatalf("%v", nodes[0])
	}
	c, _, err := meshDial(a.cfg.Listen, nil, "", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	msg, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "status", TTL: 1, Protocol: "9.9"})
	_, _ = c.Write(append(msg, '\n'))
	line, err := bufio.NewReader(c).ReadBytes('\n')
	_ = c.Close()
	if err != nil {
		t.Fatal(err)
	}
	var reply meshMsg
	_ = json.Unmarshal(line, &reply)
	if reply.Op != "error" {
		t.Fatalf("incompatible protocol accepted: %s", reply.Op)
	}
	a.Close()
	nodes = probeInfra([]string{a.cfg.Listen, b.cfg.Listen}, nil)
	if nodes[0]["online"] == true || nodes[1]["online"] != true {
		t.Fatalf("failover view %v", nodes)
	}
}

func TestSignedUpdateAndRollback(t *testing.T) {
	dir := t.TempDir()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(dir, "new.bin")
	if err := os.WriteFile(pkg, []byte("new-binary"), 0600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("new-binary"))
	man := updateManifest{Version: version, Channel: "experimental", SHA256: hex.EncodeToString(sum[:]), File: "new.bin", Signer: hex.EncodeToString(pub)}
	man.Sig = hex.EncodeToString(ed25519.Sign(priv, manifestBytes(man)))
	raw, _ := json.Marshal(man)
	manPath := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(manPath, raw, 0600); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "install")
	if err := os.MkdirAll(dest, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dest, "grgpu"), []byte("old-binary"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := applyUpdate(manPath, pkg, hex.EncodeToString(pub), dest); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(filepath.Join(dest, "grgpu"))
	if string(got) != "new-binary" {
		t.Fatalf("%s", got)
	}
	if err := rollbackUpdate(dest); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(filepath.Join(dest, "grgpu"))
	if string(got) != "old-binary" {
		t.Fatalf("%s", got)
	}
}
