// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func meshWorker(t *testing.T, addr, peer string, runs *int64) (stop func()) {
	t.Helper()
	c, _, err := meshDial(addr, nil, "", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: peer, Protocol: protocolVersion})
	_, _ = c.Write(append(hello, '\n'))
	done := make(chan struct{})
	go func() {
		r := bufio.NewReader(c)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			select {
			case <-done:
				return
			default:
			}
			var msg meshMsg
			if json.Unmarshal(line, &msg) != nil || msg.Op != "forward" {
				continue
			}
			var req JobRequest
			if json.Unmarshal(msg.Payload, &req) != nil {
				continue
			}
			if runs != nil {
				atomic.AddInt64(runs, 1)
				time.Sleep(250 * time.Millisecond)
			}
			res, err := executeJob(req)
			reply := meshMsg{ID: msg.ID, Op: "result", TTL: 8, From: peer, To: msg.From}
			if err != nil {
				reply.Op = "error"
				reply.Error = err.Error()
			} else {
				reply.Payload, _ = json.Marshal(res)
			}
			b, _ := json.Marshal(reply)
			_, _ = c.Write(append(b, '\n'))
		}
	}()
	time.Sleep(150 * time.Millisecond)
	return func() { close(done); _ = c.Close() }
}

func meshClient(t *testing.T, addr, peer string) {
	t.Helper()
	c, _, err := meshDial(addr, nil, "", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	a6.mu.Lock()
	a6.mesh = c
	a6.meshPeer = peer
	a6.meshRelay = addr
	a6.pending = map[string]chan meshMsg{}
	a6.mu.Unlock()
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: peer, Protocol: protocolVersion})
	_, _ = c.Write(append(hello, '\n'))
	go func() {
		r := bufio.NewReader(c)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				a6.mu.Lock()
				if a6.mesh == c {
					a6.mesh = nil
				}
				a6.mu.Unlock()
				a6.failPending("genesis relay disconnected")
				return
			}
			var msg meshMsg
			if json.Unmarshal(line, &msg) != nil {
				continue
			}
			if msg.Op == "result" || msg.Op == "error" {
				a6.mu.Lock()
				ch := a6.pending[msg.ID]
				a6.mu.Unlock()
				if ch != nil {
					ch <- msg
				}
			}
		}
	}()
	time.Sleep(150 * time.Millisecond)
}

func TestRelayDropRecoversPendingChunks(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "drop"})
	if err != nil {
		t.Fatal(err)
	}
	var runs int64
	stopWorker := meshWorker(t, g.cfg.Listen, "worker-drop", &runs)
	meshClient(t, g.cfg.Listen, "client-drop")
	req := JobRequest{Type: "montecarlo-v1", Samples: 400, Seed: 3, Chunks: 4}
	done := make(chan error, 1)
	go func() {
		_, err := runRecoverableRemote("worker-drop", req)
		done <- err
	}()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		jobs := loadDurableJobs()
		for _, job := range jobs {
			if len(job.Chunks) > 0 && job.Chunks[0].Done {
				g.Close()
				stopWorker()
				goto dropped
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("first chunk did not finish before relay drop")
dropped:
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("job finished while relay was down")
		}
	case <-time.After(8 * time.Second):
		t.Fatal("job did not notice relay drop")
	}
	before := atomic.LoadInt64(&runs)
	g2, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "drop-2"})
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	stopWorker = meshWorker(t, g2.cfg.Listen, "worker-drop", &runs)
	defer stopWorker()
	meshClient(t, g2.cfg.Listen, "client-drop")
	if _, err := runRecoverableRemote("worker-drop", req); err != nil {
		t.Fatal(err)
	}
	after := atomic.LoadInt64(&runs)
	if after-before >= 4 {
		t.Fatalf("recovery resent completed chunks: before=%d after=%d", before, after)
	}
	jobs := loadDurableJobs()
	for _, job := range jobs {
		if job.Status != "verified" {
			t.Fatalf("%+v", job)
		}
	}
}

func TestClientsAcrossTwoGenesisNodes(t *testing.T) {
	a, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "g1"})
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "g2", Peers: []string{a.cfg.Listen}})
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
		time.Sleep(50 * time.Millisecond)
	}
	stop := meshWorker(t, b.cfg.Listen, "worker-b", nil)
	defer stop()
	meshClient(t, a.cfg.Listen, "client-a")
	res, err := remoteJob("worker-b", JobRequest{Type: "montecarlo-v1", Samples: 200, Seed: 4, Chunks: 1})
	if err != nil || res.Digest == "" {
		t.Fatalf("cross relay job failed: %v %+v", err, res)
	}
}

func TestHelperServeTestNode(t *testing.T) {
	if os.Getenv("GRGPU_HELPER_TEST_NODE") != "1" {
		return
	}
	*dir = os.Getenv("GRGPU_HELPER_DIR")
	if err := serveTestNode(os.Getenv("GRGPU_HELPER_GENESIS"), os.Getenv("GRGPU_HELPER_NAME")); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	os.Exit(0)
}

func TestRemoteTestLabOverMesh(t *testing.T) {
	old := *dir
	controller := t.TempDir()
	nodeDir := t.TempDir()
	t.Cleanup(func() { *dir = old })
	*dir = controller
	grant, payload, err := createTestPair("win-test", 120)
	if err != nil {
		t.Fatal(err)
	}
	mac := read("test-mac-" + grant)
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "lab"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	*dir = nodeDir
	if _, err := acceptTestPair(payload, "win-test"); err != nil {
		t.Fatal(err)
	}
	helper := exec.Command(os.Args[0], "-test.run=^TestHelperServeTestNode$")
	helper.Env = append(os.Environ(),
		"GRGPU_HELPER_TEST_NODE=1",
		"GRGPU_HELPER_DIR="+nodeDir,
		"GRGPU_HELPER_GENESIS="+g.cfg.Listen,
		"GRGPU_HELPER_NAME=win-test",
	)
	if err := helper.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = helper.Process.Kill()
		_, _ = helper.Process.Wait()
	})
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		nodes, err := listTestNodes(g.cfg.Listen, "")
		if err == nil && len(nodes) > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	*dir = controller
	out, err := remoteTestRunKey(g.cfg.Listen, "", "win-test", grant, "ping", mac)
	if err != nil {
		t.Fatal(err)
	}
	if out == nil {
		t.Fatal("empty remote test result")
	}
	if _, err := remoteTestRunKey(g.cfg.Listen, "", "win-test", grant, "shell", mac); err == nil {
		t.Fatal("shell accepted")
	}
	if err := notifyTestStop(g.cfg.Listen, "win-test", grant, "wrong-key"); err == nil {
		t.Fatal("unauthenticated stop accepted")
	}
	if _, err := remoteTestRunKey(g.cfg.Listen, "", "win-test", grant, "ping", mac); err != nil {
		t.Fatal("grant stopped by an unauthenticated message")
	}
	a6.genesis = []string{g.cfg.Listen}
	report, err := stopTestsAndNotify()
	if err != nil {
		t.Fatal(err)
	}
	if report["stopped"] != true || report["localGrantsStillActive"] != 0 {
		t.Fatalf("%v", report)
	}
	notified, _ := report["remoteNotified"].([]string)
	if len(notified) == 0 {
		t.Fatalf("remote node was not notified: %v", report)
	}
	if _, err := remoteTestRunKey(g.cfg.Listen, "", "win-test", grant, "ping", mac); err == nil {
		t.Fatal("test ran after emergency stop")
	}
}

func TestRegistryRefreshRejectsForgeryAndOlderCopy(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	authPub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if err := write("registry-authority.pub", []byte(hex.EncodeToString(authPub))); err != nil {
		t.Fatal(err)
	}
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	reg := nodeRegistry{Version: 1, Issued: 20, Signer: hex.EncodeToString(authPub), Nodes: []registryNode{{
		ID: hex.EncodeToString(pub), Name: "genesis-01", Class: "genesis", Address: "127.0.0.1:17981", Protocol: protocolVersion,
	}}}
	reg.Sig = hex.EncodeToString(ed25519.Sign(priv, registryBytes(reg)))
	raw, _ := json.Marshal(reg)
	if err := saveTrustedRegistry(raw); err != nil {
		t.Fatal(err)
	}
	reg.Issued = 10
	reg.Sig = hex.EncodeToString(ed25519.Sign(priv, registryBytes(reg)))
	older, _ := json.Marshal(reg)
	if err := saveTrustedRegistry(older); err == nil {
		t.Fatal("older registry accepted")
	}
	reg.Issued = 30
	reg.Sig = "00"
	bad, _ := json.Marshal(reg)
	if err := saveTrustedRegistry(bad); err == nil {
		t.Fatal("forged registry accepted")
	}
	if got := registryAddresses(); len(got) != 1 || got[0] != "127.0.0.1:17981" {
		t.Fatalf("%v", got)
	}
}

func TestLimitsRotationAndRetention(t *testing.T) {
	data := t.TempDir()
	g, err := startGenesisNode(genesisConfig{
		Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: data, Name: "limits",
		Limits: infraLimits{MaxJobs: 1, MaxBytesPerSec: 64 * 1024, LogMaxMB: 1, LogKeep: 2, RetentionHours: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	if g.beginJob("one") != true || g.beginJob("two") {
		t.Fatal("job limit not enforced")
	}
	g.endJob("one")
	path := g.logPath()
	if err := os.WriteFile(path, make([]byte, 2*1024*1024), 0600); err != nil {
		t.Fatal(err)
	}
	g.rotateLog()
	if _, err := os.Stat(path + ".1"); err != nil {
		t.Fatal("log was not rotated")
	}
	g.mu.Lock()
	g.store["old"] = []byte("x")
	g.storeAt["old"] = time.Now().Add(-2 * time.Hour).Unix()
	g.mu.Unlock()
	g.retainStore()
	g.mu.Lock()
	_, kept := g.store["old"]
	g.mu.Unlock()
	if kept {
		t.Fatal("expired store entry kept")
	}
	start := time.Now()
	g.takeBandwidth(64 * 1024)
	g.takeBandwidth(64 * 1024)
	if time.Since(start) < 500*time.Millisecond {
		t.Fatal("bandwidth limit did not delay excess traffic")
	}
	_ = filepath.Separator
}
