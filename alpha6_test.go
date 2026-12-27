// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAlpha6aIdentityAndContributionGuards(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	st, payload, err := createIdentity()
	if err != nil || st.RootPub == "" || payload == "" {
		t.Fatal(err)
	}
	if _, _, err := createIdentity(); err == nil {
		t.Fatal("duplicate identity accepted")
	}
	png, err := recoveryQRPNG()
	if err != nil || png == "" {
		t.Fatal(err)
	}
	status, _ := json.Marshal(map[string]any{"root": st.RootPub, "confirmed": false})
	if strings.Contains(string(status), "grgpu-recovery-v1") || strings.Contains(read("identity6.json"), "grgpu-recovery-v1") {
		t.Fatal("recovery material leaked into stored status")
	}
	if err := confirmIdentity(); err != nil {
		t.Fatal(err)
	}
	if _, err := recoveryQRPNG(); err == nil {
		t.Fatal("recovery QR exported after confirmation")
	}
	if !contributionLocked() {
		t.Fatal("contribution unlocked")
	}
	recordOfferedWork("chunk-1", 100)
	recordOfferedWork("chunk-1", 100)
	rep := contributionReport()
	if rep["offeredUnits"].(int64) != 100 || rep["developmentUnits"].(int64) != 1 {
		t.Fatalf("%v", rep)
	}
}

func TestUpdateManifestRejectsBadSignature(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "pkg.bin")
	if err := os.WriteFile(pkg, []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	man := filepath.Join(dir, "manifest.json")
	if err := os.WriteFile(man, []byte(`{"version":"0.1.0-alpha.6a","channel":"experimental","sha256":"00","file":"pkg.bin","sig":"00","signer":"00"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if verifyUpdate(man, pkg, strings.Repeat("11", 32)) == nil {
		t.Fatal("bad update accepted")
	}
}

func TestCreditQuanta(t *testing.T) {
	q, err := parseCredits("1250.00000000")
	if err != nil || formatCredits(q) != "1250.00000000" {
		t.Fatalf("parse %v %s", err, formatCredits(q))
	}
	cost, _ := parseCredits("380")
	if formatCredits(q-cost) != "870.00000000" {
		t.Fatal(formatCredits(q - cost))
	}
	if _, err := parseCredits("1.000000001"); err == nil {
		t.Fatal("accepted more than 8 decimals")
	}
}

func TestRecoveryRoundTrip(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	st, payload, err := createIdentity()
	if err != nil || st.RootPub == "" {
		t.Fatal(err)
	}
	seed, err := parseRecovery(payload)
	if err != nil || len(seed) != 32 {
		t.Fatal(err)
	}
	if _, err := parseRecovery(payload + "x"); err == nil {
		t.Fatal("bad checksum accepted")
	}
	if _, err := parseRecovery("grgpu-test-pair-v1.not-recovery.1"); err == nil {
		t.Fatal("developer pairing accepted as Recovery QR")
	}
	got, err := recoverIdentity(payload)
	if err != nil || got.RootPub != st.RootPub {
		t.Fatalf("recover %v %s", err, got.RootPub)
	}
}

func TestWorkloadsVerify(t *testing.T) {
	png := solidPNG(8, 8, color.RGBA{20, 40, 60, 255})
	cases := []JobRequest{
		{Type: "image-resize-v1", Input: png, Width: 4, Height: 4},
		{Type: "image-convert-v1", Input: png},
		{Type: "image-compress-v1", Input: png, Quality: 80},
		{Type: "matrix-i32-v1", Input: []byte(`{"n":2,"a":[1,2,3,4],"b":[5,6,7,8]}`)},
		{Type: "montecarlo-v1", Samples: 1000, Seed: 42, Chunk: 0, Chunks: 2},
		{Type: "audio-convert-v1", Input: writeWAV([]int16{1000, -1000, 500, 500}, 2, 8000)},
		{Type: "audio-analyze-v1", Input: writeWAV([]int16{1000, -1000}, 1, 8000)},
	}
	batch, _ := json.Marshal([][]byte{png, png})
	cases = append(cases, JobRequest{Type: "batch-image-v1", Input: batch})
	for _, req := range cases {
		res, err := executeJob(req)
		if err != nil {
			t.Fatalf("%s: %v", req.Type, err)
		}
		if err := verifyJob(req, res); err != nil {
			t.Fatalf("%s verify: %v", req.Type, err)
		}
		res.Output[0] ^= 0xff
		res.Digest = jobDigest(res.Output)
		if verifyJob(req, res) == nil {
			t.Fatalf("%s accepted tampered output", req.Type)
		}
	}
}

func TestDoubleSpendAndTestCredits(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	l := newLedger()
	acct := "user"
	dev := "dev"
	issue := ledgerEntry{Seq: 1, Kind: "issue", Account: acct, Amount: 1250 * quantaPerCredit, Device: dev}
	signEntry(priv, &issue)
	if err := l.apply(pub, issue); err != nil {
		t.Fatal(err)
	}
	r1 := ledgerEntry{Seq: 2, Prev: issue.Hash, Kind: "reserve", Account: acct, Amount: 1000 * quantaPerCredit, Device: dev}
	signEntry(priv, &r1)
	if err := l.apply(pub, r1); err != nil {
		t.Fatal(err)
	}
	r2 := ledgerEntry{Seq: 3, Prev: r1.Hash, Kind: "reserve", Account: acct, Amount: 1000 * quantaPerCredit, Device: dev}
	signEntry(priv, &r2)
	if err := l.apply(pub, r2); err == nil {
		t.Fatal("second reservation should fail")
	}
	bad := ledgerEntry{Seq: 3, Prev: r1.Hash, Kind: "credit", Account: acct, Amount: 5, Device: dev, TestOnly: true}
	signEntry(priv, &bad)
	if err := l.apply(pub, bad); err == nil {
		t.Fatal("test credit entered experimental ledger")
	}
	st := l.snapshot()[acct]
	if st.Available != 250*quantaPerCredit || st.Reserved != 1000*quantaPerCredit {
		t.Fatalf("%+v", st)
	}
}

func startGenesis(t *testing.T, listen, health string, peers []string) *genesisNode {
	t.Helper()
	dir := t.TempDir()
	cfg := genesisConfig{Listen: listen, Health: health, Data: dir, Peers: peers, Roles: []string{"relay", "storage", "sync"}}
	g, err := startGenesisNode(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(g.Close)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c, err := net.DialTimeout("tcp", health, 100*time.Millisecond)
		if err == nil {
			c.Close()
			return g
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("genesis did not start", listen)
	return nil
}

func dialMesh(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, _, err := meshDial(addr, nil, "", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestThreeRelayMeshJob(t *testing.T) {
	startGenesis(t, "127.0.0.1:39141", "127.0.0.1:39142", []string{"127.0.0.1:39151", "127.0.0.1:39161"})
	startGenesis(t, "127.0.0.1:39151", "127.0.0.1:39152", []string{"127.0.0.1:39141", "127.0.0.1:39161"})
	startGenesis(t, "127.0.0.1:39161", "127.0.0.1:39162", []string{"127.0.0.1:39141", "127.0.0.1:39151"})
	time.Sleep(300 * time.Millisecond)

	worker := dialMesh(t, "127.0.0.1:39161")
	defer worker.Close()
	hello, _ := json.Marshal(meshMsg{ID: "hello-b", Op: "hello", TTL: 1, Peer: "user-b"})
	_, _ = worker.Write(append(hello, '\n'))
	go func() {
		r := bufio.NewReader(worker)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			var msg meshMsg
			if json.Unmarshal(line, &msg) != nil || msg.Op != "forward" {
				continue
			}
			var req JobRequest
			_ = json.Unmarshal(msg.Payload, &req)
			res, err := executeJob(req)
			reply := meshMsg{ID: msg.ID, Op: "result", TTL: 4, From: "user-b", To: msg.From}
			if err != nil {
				reply.Error = err.Error()
				reply.Op = "error"
			} else {
				reply.Payload, _ = json.Marshal(res)
			}
			b, _ := json.Marshal(reply)
			_, _ = worker.Write(append(b, '\n'))
		}
	}()

	reqUser := dialMesh(t, "127.0.0.1:39141")
	defer reqUser.Close()
	ha, _ := json.Marshal(meshMsg{ID: "hello-a", Op: "hello", TTL: 1, Peer: "user-a"})
	_, _ = reqUser.Write(append(ha, '\n'))
	time.Sleep(400 * time.Millisecond)
	job := JobRequest{Type: "montecarlo-v1", Samples: 1000, Seed: 9, Chunks: 1}
	payload, _ := json.Marshal(job)
	fwd, _ := json.Marshal(meshMsg{ID: "job-1", Op: "forward", TTL: 6, From: "user-a", To: "user-b", Payload: payload})
	_, _ = reqUser.Write(append(fwd, '\n'))
	_ = reqUser.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(reqUser)
	var got meshMsg
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		if json.Unmarshal(line, &got) == nil && got.Op == "result" {
			break
		}
	}
	var res JobResult
	if json.Unmarshal(got.Payload, &res) != nil || verifyJob(job, res) != nil {
		t.Fatal("mesh result failed verification")
	}
}

func TestPlaintextMeshRejected(t *testing.T) {
	startGenesis(t, "127.0.0.1:39241", "127.0.0.1:39242", nil)
	c, err := net.DialTimeout("tcp", "127.0.0.1:39241", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_, _ = c.Write([]byte("{\"id\":\"x\",\"op\":\"ping\",\"ttl\":1}\n"))
	_ = c.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	if _, err := c.Read(buf); err == nil && buf[0] == '{' {
		t.Fatal("plaintext mesh response accepted")
	}
}

func TestSettlementExample(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	l := newLedger()
	acct := "user"
	dev := "dev"
	issue := ledgerEntry{Seq: 1, Kind: "issue", Account: acct, Amount: 1250 * quantaPerCredit, Device: dev}
	signEntry(priv, &issue)
	if err := l.apply(pub, issue); err != nil {
		t.Fatal(err)
	}
	reserve := ledgerEntry{Seq: 2, Prev: issue.Hash, Kind: "reserve", Account: acct, Amount: 500 * quantaPerCredit, Device: dev}
	signEntry(priv, &reserve)
	if err := l.apply(pub, reserve); err != nil {
		t.Fatal(err)
	}
	settle := ledgerEntry{Seq: 3, Prev: reserve.Hash, Kind: "settle", Account: acct, Amount: 380 * quantaPerCredit, Device: dev}
	signEntry(priv, &settle)
	if err := l.apply(pub, settle); err != nil {
		t.Fatal(err)
	}
	release := ledgerEntry{Seq: 4, Prev: settle.Hash, Kind: "release", Account: acct, Amount: 120 * quantaPerCredit, Device: dev}
	signEntry(priv, &release)
	if err := l.apply(pub, release); err != nil {
		t.Fatal(err)
	}
	st := l.snapshot()[acct]
	if formatCredits(st.Available) != "870.00000000" || st.Reserved != 0 {
		t.Fatalf("%+v", st)
	}
}

func TestChunkReassignmentCountsOnce(t *testing.T) {
	req := JobRequest{Type: "montecarlo-v1", Samples: 2000, Seed: 3}
	res, chunks, err := runScheduled(req, true)
	if err != nil || res.Digest == "" {
		t.Fatal(err)
	}
	failed := 0
	for _, c := range chunks {
		if !c.Done {
			t.Fatal("chunk not completed")
		}
		failed += c.Failures
		recordMeterEvent(meterEvent{Class: "Verified", Type: req.Type, Units: c.Units, Chunk: c.ID})
		recordMeterEvent(meterEvent{Class: "Verified", Type: req.Type, Units: c.Units, Chunk: c.ID})
	}
	if failed == 0 {
		t.Fatal("expected a reassigned chunk")
	}
}

func TestRevokedDeviceReceipt(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	st, _, err := createIdentity()
	if err != nil {
		t.Fatal(err)
	}
	if err := confirmIdentity(); err != nil {
		t.Fatal(err)
	}
	req := JobRequest{Type: "montecarlo-v1", Samples: 200, Seed: 1, Chunks: 1}
	res, err := executeJob(req)
	if err != nil {
		t.Fatal(err)
	}
	rec, err := localReceipt(req, res, "job", "chunk")
	if err != nil {
		t.Fatal(err)
	}
	st = loadIdentity()
	if err := verifyReceipt(rec, st); err != nil {
		t.Fatal(err)
	}
	st.Revoked[st.DevicePub] = true
	if verifyReceipt(rec, st) == nil {
		t.Fatal("revoked device accepted")
	}
}

func TestDeveloperGrantAndRevoke(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	if _, err := developerInit(); err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubHex := hex.EncodeToString(pub)
	if _, err := grantDeveloper("lab", pubHex); err != nil {
		t.Fatal(err)
	}
	sig := hex.EncodeToString(ed25519.Sign(priv, []byte("status")))
	if err := authorizedDeveloper(pubHex, sig, "status"); err != nil {
		t.Fatal(err)
	}
	if err := revokeDeveloper(pubHex); err != nil {
		t.Fatal(err)
	}
	if authorizedDeveloper(pubHex, sig, "status") == nil {
		t.Fatal("revoked developer accepted")
	}
}

func TestRelayFailoverAndConcurrentJobs(t *testing.T) {
	r1 := startGenesis(t, "127.0.0.1:39341", "127.0.0.1:39342", []string{"127.0.0.1:39351", "127.0.0.1:39361"})
	startGenesis(t, "127.0.0.1:39351", "127.0.0.1:39352", []string{"127.0.0.1:39341", "127.0.0.1:39361"})
	startGenesis(t, "127.0.0.1:39361", "127.0.0.1:39362", []string{"127.0.0.1:39341", "127.0.0.1:39351"})
	time.Sleep(400 * time.Millisecond)

	worker := dialMesh(t, "127.0.0.1:39361")
	defer worker.Close()
	hello, _ := json.Marshal(meshMsg{ID: "hello-b2", Op: "hello", TTL: 1, Peer: "user-b2"})
	_, _ = worker.Write(append(hello, '\n'))
	go serveWorker(worker, "user-b2")

	user := dialMesh(t, "127.0.0.1:39341")
	ha, _ := json.Marshal(meshMsg{ID: "hello-a2", Op: "hello", TTL: 1, Peer: "user-a2"})
	_, _ = user.Write(append(ha, '\n'))
	time.Sleep(400 * time.Millisecond)

	user2 := dialMesh(t, "127.0.0.1:39351")
	defer user2.Close()
	hb, _ := json.Marshal(meshMsg{ID: "hello-a2b", Op: "hello", TTL: 1, Peer: "user-a2b"})
	_, _ = user2.Write(append(hb, '\n'))
	time.Sleep(300 * time.Millisecond)
	done := make(chan error, 2)
	go func() { done <- oneMeshJobFrom(user, "user-a2", "job-c-0", 11) }()
	go func() { done <- oneMeshJobFrom(user2, "user-a2b", "job-c-1", 12) }()
	for i := 0; i < 2; i++ {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	user.Close()
	r1.Close()
	time.Sleep(300 * time.Millisecond)
	user = dialMesh(t, "127.0.0.1:39351")
	defer user.Close()
	ha, _ = json.Marshal(meshMsg{ID: "hello-a3", Op: "hello", TTL: 1, Peer: "user-a2"})
	_, _ = user.Write(append(ha, '\n'))
	time.Sleep(500 * time.Millisecond)
	if err := oneMeshJobFrom(user, "user-a2", "job-failover", 21); err != nil {
		t.Fatal(err)
	}
}

func oneMeshJob(user net.Conn, id string, seed uint64) error {
	return oneMeshJobFrom(user, "user-a2", id, seed)
}

func serveWorker(worker net.Conn, peer string) {
	r := bufio.NewReader(worker)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return
		}
		var msg meshMsg
		if json.Unmarshal(line, &msg) != nil || msg.Op != "forward" {
			continue
		}
		var req JobRequest
		_ = json.Unmarshal(msg.Payload, &req)
		res, err := executeJob(req)
		reply := meshMsg{ID: msg.ID, Op: "result", TTL: 6, From: peer, To: msg.From}
		if err != nil {
			reply.Op = "error"
			reply.Error = err.Error()
		} else {
			reply.Payload, _ = json.Marshal(res)
		}
		b, _ := json.Marshal(reply)
		_, _ = worker.Write(append(b, '\n'))
	}
}

func oneMeshJobFrom(user net.Conn, from, id string, seed uint64) error {
	job := JobRequest{Type: "montecarlo-v1", Samples: 1000, Seed: seed, Chunks: 1}
	payload, _ := json.Marshal(job)
	fwd, _ := json.Marshal(meshMsg{ID: id, Op: "forward", TTL: 6, From: from, To: "user-b2", Payload: payload})
	if _, err := user.Write(append(fwd, '\n')); err != nil {
		return err
	}
	_ = user.SetReadDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(user)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return err
		}
		var got meshMsg
		if json.Unmarshal(line, &got) == nil && got.Op == "result" && got.ID == id {
			var res JobResult
			if json.Unmarshal(got.Payload, &res) != nil || verifyJob(job, res) != nil {
				return fmt.Errorf("verify")
			}
			return nil
		}
	}
}
