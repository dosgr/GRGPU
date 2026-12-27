// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func relayPeer(t *testing.T, addr, peer string) (net.Conn, <-chan meshMsg) {
	t.Helper()
	c, _, err := meshDial(addr, nil, "", 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: peer, Protocol: protocolVersion})
	if _, err := c.Write(append(hello, '\n')); err != nil {
		t.Fatal(err)
	}
	ch := make(chan meshMsg, 16)
	go func() {
		r := bufio.NewReader(c)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				close(ch)
				return
			}
			var msg meshMsg
			if json.Unmarshal(line, &msg) == nil {
				ch <- msg
			}
		}
	}()
	time.Sleep(100 * time.Millisecond)
	return c, ch
}

func sendRelay(t *testing.T, c net.Conn, op string, body relayBody) {
	t.Helper()
	raw, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: op, TTL: 6, Protocol: protocolVersion, Payload: mustJSON(body)})
	if _, err := c.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
}

func waitRelay(t *testing.T, ch <-chan meshMsg, op string) meshMsg {
	t.Helper()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				t.Fatal("relay connection closed")
			}
			if msg.Op == op {
				return msg
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s", op)
		}
	}
}

func TestGenesisRelaySameNode(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "relay-one"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	a, ach := relayPeer(t, g.cfg.Listen, "peer-a")
	defer a.Close()
	b, bch := relayPeer(t, g.cfg.Listen, "peer-b")
	defer b.Close()
	sendRelay(t, a, "relay-wait", relayBody{Slot: "slot-same", Peer: "peer-a"})
	waitRelay(t, ach, "relay-open")
	sendRelay(t, b, "relay-dial", relayBody{Slot: "slot-same", Peer: "peer-b"})
	opened := waitRelay(t, bch, "relay-open")
	var body relayBody
	if json.Unmarshal(opened.Payload, &body) != nil || body.Circuit == "" {
		t.Fatalf("dial open: %s", opened.Payload)
	}
	waitRelay(t, ach, "relay-open")
	sendRelay(t, b, "relay-data", relayBody{Circuit: body.Circuit, Data: "aGVsbG8="})
	got := waitRelay(t, ach, "relay-data")
	var data relayBody
	_ = json.Unmarshal(got.Payload, &data)
	if data.Data != "aGVsbG8=" {
		t.Fatalf("relay data %s", data.Data)
	}
}

func TestGenesisRelayAcrossNodes(t *testing.T) {
	aNode, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "relay-a"})
	if err != nil {
		t.Fatal(err)
	}
	defer aNode.Close()
	bNode, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "relay-b", Peers: []string{aNode.cfg.Listen}})
	if err != nil {
		t.Fatal(err)
	}
	defer bNode.Close()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		bNode.mu.Lock()
		n := livePeers(bNode.peers)
		bNode.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	waiter, wch := relayPeer(t, aNode.cfg.Listen, "peer-a")
	defer waiter.Close()
	dialer, dch := relayPeer(t, bNode.cfg.Listen, "peer-b")
	defer dialer.Close()
	sendRelay(t, waiter, "relay-wait", relayBody{Slot: "slot-cross", Peer: "peer-a"})
	waitRelay(t, wch, "relay-open")
	sendRelay(t, dialer, "relay-dial", relayBody{Slot: "slot-cross", Peer: "peer-b"})
	opened := waitRelay(t, dch, "relay-open")
	var body relayBody
	if json.Unmarshal(opened.Payload, &body) != nil || body.Circuit == "" {
		t.Fatalf("cross open: %s", opened.Payload)
	}
	waitRelay(t, wch, "relay-open")
	sendRelay(t, dialer, "relay-data", relayBody{Circuit: body.Circuit, Data: "Y3Jvc3M="})
	got := waitRelay(t, wch, "relay-data")
	var data relayBody
	_ = json.Unmarshal(got.Payload, &data)
	if data.Data != "Y3Jvc3M=" {
		t.Fatalf("cross data %s", data.Data)
	}
}

func TestBootstrapFallbacksArePinned(t *testing.T) {
	if len(bootstrapAddresses()) != 4 {
		t.Fatalf("%v", bootstrapAddresses())
	}
	pins := bootstrapPins()
	if pins["server.radiomastixa.top:7741"] == "" || pins["65.109.112.223:7741"] != pins["server.radiomastixa.top:7741"] {
		t.Fatal("genesis-01 pin")
	}
	if pins["radia.synra.top:7741"] == "" || pins["95.217.201.32:7741"] != pins["radia.synra.top:7741"] {
		t.Fatal("genesis-02 pin")
	}
	if pins["server.radiomastixa.top:7741"] == pins["radia.synra.top:7741"] {
		t.Fatal("genesis pins must differ")
	}
}

func TestSelfPeerIsNotCounted(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "self"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	g.mu.Lock()
	g.cfg.Peers = []string{g.cfg.Listen}
	g.mu.Unlock()
	time.Sleep(2500 * time.Millisecond)
	g.mu.Lock()
	n := livePeers(g.peers)
	g.mu.Unlock()
	if n != 0 {
		t.Fatalf("self peers=%d", n)
	}
	c, id, err := meshDial(g.cfg.Listen, &g.cert, g.id, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "peer-hello", TTL: 1, From: id, Protocol: protocolVersion})
	_, _ = c.Write(append(hello, '\n'))
	time.Sleep(200 * time.Millisecond)
	_ = c.Close()
	g.mu.Lock()
	defer g.mu.Unlock()
	if livePeers(g.peers) != 0 {
		t.Fatalf("self peer-hello was kept: %d", livePeers(g.peers))
	}
}

func TestKnownGenesisStaysListedWhenOffline(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	nodes := probeInfra([]string{"127.0.0.1:1"}, nil)
	if len(nodes) != 1 || nodes[0]["online"] == true || nodes[0]["address"] != "127.0.0.1:1" {
		t.Fatalf("%v", nodes)
	}
	if nodes[0]["state"] != "unreachable" {
		t.Fatalf("%v", nodes[0])
	}
}

func startTestClient(t *testing.T, bin, dir, genesis string) *exec.Cmd {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "genesis-peers"), []byte(fmt.Sprintf("%q", genesis)), 0600); err != nil {
		// genesis-peers is a JSON array
	}
	raw, _ := json.Marshal([]string{genesis})
	if err := os.WriteFile(filepath.Join(dir, "genesis-peers"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	logf, err := os.Create(filepath.Join(dir, "client.log"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-dir", dir, "-headless", "-local-only", "-station-only", "-web", "0")
	cmd.Stdout = logf
	cmd.Stderr = logf
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	})
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(dir, "session")); err == nil {
			return cmd
		}
		time.Sleep(50 * time.Millisecond)
	}
	logb, _ := os.ReadFile(filepath.Join(dir, "client.log"))
	t.Fatalf("client session missing: %s", logb)
	return cmd
}

func clientCall(t *testing.T, dir, op, body string) string {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	var last error
	for time.Now().Before(deadline) {
		raw, err := os.ReadFile(filepath.Join(dir, "session"))
		if err != nil {
			last = err
			time.Sleep(100 * time.Millisecond)
			continue
		}
		var s Session
		if json.Unmarshal(raw, &s) != nil || s.Port == 0 {
			last = fmt.Errorf("session")
			time.Sleep(100 * time.Millisecond)
			continue
		}
		out, err := call(s, op, []byte(body))
		if err == nil {
			return out
		}
		last = err
		time.Sleep(150 * time.Millisecond)
	}
	logb, _ := os.ReadFile(filepath.Join(dir, "client.log"))
	t.Fatalf("%s: %v\n%s", op, last, logb)
	return ""
}

func TestStationOnlyClientsPairAcrossGenesis(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "grgpu-test")
	build := exec.Command("go", "build", "-mod=vendor", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	g1, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "cross-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer g1.Close()
	g2, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "cross-2", Peers: []string{g1.cfg.Listen}})
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		g2.mu.Lock()
		n := livePeers(g2.peers)
		g2.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	dirA := t.TempDir()
	dirB := t.TempDir()
	startTestClient(t, bin, dirA, g1.cfg.Listen)
	startTestClient(t, bin, dirB, g2.cfg.Listen)
	made := clientCall(t, dirA, "code", `{"Seconds":120,"Host":false}`)
	var ticket Ticket
	if json.Unmarshal([]byte(made), &ticket) != nil || ticket.Code == "" {
		t.Fatalf("ticket %s", made)
	}
	req, _ := json.Marshal(map[string]string{"ID": ticket.ID, "Code": ticket.Code})
	clientCall(t, dirB, "meet", string(req))
	deadline = time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var st struct {
			Peers []any `json:"Peers"`
		}
		_ = json.Unmarshal([]byte(clientCall(t, dirB, "status", "{}")), &st)
		if len(st.Peers) > 0 {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	t.Fatal("station-only clients did not pair across genesis nodes")
}

func TestStationOnlyClientsPairThroughGenesis(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "grgpu-test")
	build := exec.Command("go", "build", "-mod=vendor", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "pair"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	dirA := t.TempDir()
	dirB := t.TempDir()
	startTestClient(t, bin, dirA, g.cfg.Listen)
	startTestClient(t, bin, dirB, g.cfg.Listen)
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		var st map[string]any
		_ = json.Unmarshal([]byte(clientCall(t, dirA, "alpha6", "{}")), &st)
		if st["mesh"] == true {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	made := clientCall(t, dirA, "code", `{"Seconds":120,"Host":false}`)
	var ticket Ticket
	if json.Unmarshal([]byte(made), &ticket) != nil || ticket.Code == "" {
		t.Fatalf("ticket %s", made)
	}
	req, _ := json.Marshal(map[string]string{"ID": ticket.ID, "Code": ticket.Code})
	clientCall(t, dirB, "meet", string(req))
	deadline = time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var st struct {
			Peers []any `json:"Peers"`
		}
		_ = json.Unmarshal([]byte(clientCall(t, dirB, "status", "{}")), &st)
		if len(st.Peers) > 0 {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	aLog, _ := os.ReadFile(filepath.Join(dirA, "client.log"))
	bLog, _ := os.ReadFile(filepath.Join(dirB, "client.log"))
	aDiag, _ := os.ReadFile(filepath.Join(dirA, "infra-diag.log"))
	bDiag, _ := os.ReadFile(filepath.Join(dirB, "infra-diag.log"))
	t.Fatalf("station-only clients did not pair through genesis\nA status %s\nB status %s\nA diag %s\nB diag %s\nA log %s\nB log %s", clientCall(t, dirA, "status", "{}"), clientCall(t, dirB, "status", "{}"), aDiag, bDiag, aLog, bLog)
}
