// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testIdentity(t *testing.T) (string, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(pub), priv
}

func signPresence(priv ed25519.PrivateKey, rec presenceRecord) presenceRecord {
	rec.Sig = hex.EncodeToString(ed25519.Sign(priv, presenceBytes(rec)))
	return rec
}

func meshSend(t *testing.T, c net.Conn, op string, body any) {
	t.Helper()
	raw, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: op, TTL: 4, Protocol: protocolVersion, Payload: mustJSON(body)})
	if _, err := c.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
}

func listPresence(t *testing.T, addr, viewer string) []presenceRecord {
	t.Helper()
	tag := viewer
	if len(tag) > 8 {
		tag = tag[:8]
	}
	c, ch := relayPeer(t, addr, "viewer-"+tag)
	defer c.Close()
	id := newMsgID()
	raw, _ := json.Marshal(meshMsg{ID: id, Op: "presence-list", TTL: 1, Protocol: protocolVersion, Payload: mustJSON(map[string]any{"viewer": viewer, "limit": 50})})
	if _, err := c.Write(append(raw, '\n')); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(3 * time.Second)
	for {
		select {
		case msg := <-ch:
			if msg.ID == id && msg.Op == "presence-list-result" {
				var body struct {
					Records []presenceRecord `json:"records"`
				}
				_ = json.Unmarshal(msg.Payload, &body)
				return body.Records
			}
		case <-deadline:
			t.Fatal("presence list timeout")
		}
	}
}

func TestPublicPresenceListedAndPrivateHidden(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "presence"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	pub, priv := testIdentity(t)
	c, _ := relayPeer(t, g.cfg.Listen, "client")
	defer c.Close()
	rec := signPresence(priv, presenceRecord{Device: pub, Nick: "public-node", Visibility: "public", Role: "both", State: "Idle", Version: version, Protocol: protocolVersion, Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60})
	meshSend(t, c, "presence-put", rec)
	time.Sleep(150 * time.Millisecond)
	got := listPresence(t, g.cfg.Listen, "other")
	if len(got) != 1 || got[0].Nick != "public-node" {
		t.Fatalf("public list %#v", got)
	}
	removed := signPresence(priv, presenceRecord{Device: pub, Nick: "removed", Visibility: "public", Issued: time.Now().Unix() + 1, Expires: time.Now().Unix() + 60})
	meshSend(t, c, "presence-remove", removed)
	time.Sleep(150 * time.Millisecond)
	if got := listPresence(t, g.cfg.Listen, "other"); len(got) != 0 {
		t.Fatalf("private client still listed %#v", got)
	}
}

func TestFriendsOnlyPresence(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "friends"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	pub, priv := testIdentity(t)
	friend, _ := testIdentity(t)
	stranger, _ := testIdentity(t)
	c, _ := relayPeer(t, g.cfg.Listen, "client")
	defer c.Close()
	rec := signPresence(priv, presenceRecord{Device: pub, Nick: "friend-node", Visibility: "friends", Friends: []string{friend}, Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60})
	meshSend(t, c, "presence-put", rec)
	time.Sleep(150 * time.Millisecond)
	if got := listPresence(t, g.cfg.Listen, stranger); len(got) != 0 {
		t.Fatalf("stranger saw friends-only %#v", got)
	}
	got := listPresence(t, g.cfg.Listen, friend)
	if len(got) != 1 || got[0].Friends != nil {
		t.Fatalf("friend list %#v", got)
	}
}

func TestDuplicateAndFakePresence(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "dup"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	pub, priv := testIdentity(t)
	c, _ := relayPeer(t, g.cfg.Listen, "client")
	defer c.Close()
	now := time.Now().Unix()
	rec := signPresence(priv, presenceRecord{Device: pub, Nick: "one", Visibility: "public", Issued: now, Expires: now + 60})
	meshSend(t, c, "presence-put", rec)
	later := signPresence(priv, presenceRecord{Device: pub, Nick: "one-again", Visibility: "public", Issued: now + 1, Expires: now + 60})
	meshSend(t, c, "presence-put", later)
	fake := later
	fake.Nick = "forged"
	fake.Issued = now + 2
	meshSend(t, c, "presence-put", fake)
	expired := signPresence(priv, presenceRecord{Device: pub, Nick: "old", Visibility: "public", Issued: now - 10, Expires: now - 1})
	if verifyPresence(expired) == nil {
		t.Fatal("expired presence accepted")
	}
	time.Sleep(200 * time.Millisecond)
	got := listPresence(t, g.cfg.Listen, "other")
	if len(got) != 1 || got[0].Nick != "one-again" {
		t.Fatalf("duplicate or fake presence %#v", got)
	}
}

func TestPresenceSyncAcrossGenesis(t *testing.T) {
	g1, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "sync-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer g1.Close()
	g2, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "sync-2", Peers: []string{g1.cfg.Listen}})
	if err != nil {
		t.Fatal(err)
	}
	defer g2.Close()
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		g2.mu.Lock()
		n := livePeers(g2.peers)
		g2.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	pub, priv := testIdentity(t)
	c, _ := relayPeer(t, g1.cfg.Listen, "client")
	defer c.Close()
	rec := signPresence(priv, presenceRecord{Device: pub, Nick: "synced", Visibility: "public", Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60})
	meshSend(t, c, "presence-put", rec)
	time.Sleep(400 * time.Millisecond)
	got := listPresence(t, g2.cfg.Listen, "other")
	if len(got) != 1 || got[0].Device != pub {
		t.Fatalf("presence did not sync %#v", got)
	}
}

func TestConnectRequestDoesNotGrantResources(t *testing.T) {
	g, err := startGenesisNode(genesisConfig{Listen: "127.0.0.1:0", Health: "127.0.0.1:0", Data: t.TempDir(), Name: "request"})
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	from, priv := testIdentity(t)
	to, _ := testIdentity(t)
	c, ch := relayPeer(t, g.cfg.Listen, "requester")
	defer c.Close()
	meshSend(t, c, "connect-request", connectRequest{From: from, To: to, Kind: "request", Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60})
	select {
	case msg := <-ch:
		if msg.Error == "" && msg.Op != "error" {
			// hello replies may arrive first
		}
	case <-time.After(300 * time.Millisecond):
	}
	req := connectRequest{From: from, To: to, Kind: "request", Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60}
	req.Sig = hex.EncodeToString(ed25519.Sign(priv, requestBytes(req)))
	meshSend(t, c, "connect-request", req)
	time.Sleep(150 * time.Millisecond)
	g.mu.Lock()
	stored := append([]connectRequest{}, g.requests[to]...)
	g.mu.Unlock()
	if len(stored) != 1 || stored[0].Kind != "request" {
		t.Fatalf("signed request %#v", stored)
	}
}

func TestPublicGenesisNameHidesEndpoint(t *testing.T) {
	if publicNodeName("", "server.radiomastixa.top:7741", "") != "GENESIS 01 ∞" {
		t.Fatal(publicNodeName("", "server.radiomastixa.top:7741", "server.radiomastixa.top"))
	}
	if publicNodeName("", "95.217.201.32:7741", "radia.synra.top") != "GENESIS 02 ∞" {
		t.Fatal("genesis 02 name")
	}
	if publicNodeName("", "203.0.113.9:7741", "example.host") != "Infrastructure node" {
		t.Fatal("fallback leaked")
	}
}

func TestSupportDestinationsMatchPythagoras(t *testing.T) {
	cfg := supportConfig()
	btc := cfg["bitcoin"].(map[string]any)
	rev := cfg["revolut"].(map[string]any)
	fb := cfg["facebook"].(map[string]any)
	pay := cfg["paypal"].(map[string]any)
	if btc["address"] != "bc1qaa9nqzsff4lfxv8krynxye8vdfy887pym3sklr" || rev["url"] != "https://revolut.me/stream" || fb["url"] != "https://www.facebook.com/kekempanos/support/" {
		t.Fatalf("%v", cfg)
	}
	if pay["enabled"] != false {
		t.Fatal("paypal enabled")
	}
	if len(cfg["sponsors"].([]any)) != 0 {
		t.Fatal("sponsors invented")
	}
}

func TestDonationAccountingSeparateFromMandatoryShare(t *testing.T) {
	donation.Lock()
	donation.Active, donation.Paused, donation.Units = true, false, 0
	donation.Unlock()
	recordDonation(40)
	stopDonation()
	recordDonation(40)
	rep := donationReport()
	if rep["units"] != int64(40) || rep["separateFromMandatoryContribution"] != true {
		t.Fatalf("%v", rep)
	}
	if !contributionLocked() {
		t.Fatal("mandatory contribution unlocked")
	}
}

func TestDonationStartPauseStop(t *testing.T) {
	bin := t.TempDir() + "/grgpu-test"
	build := exec.Command("go", "build", "-mod=vendor", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	dir := t.TempDir()
	startTestClient(t, bin, dir, "127.0.0.1:1")
	raw, _ := os.ReadFile(filepath.Join(dir, "session"))
	var s Session
	_ = json.Unmarshal(raw, &s)
	if _, err := call(s, "donate-start", []byte(`{"confirm":false,"minutes":5,"duty":20}`)); err == nil {
		t.Fatal("donation started without consent")
	}
	started := clientCall(t, dir, "donate-start", `{"confirm":true,"minutes":5,"duty":20}`)
	if !strings.Contains(started, "running") {
		t.Fatalf("start %s", started)
	}
	paused := clientCall(t, dir, "donate-pause", `{}`)
	if !strings.Contains(paused, "paused") {
		t.Fatalf("pause %s", paused)
	}
	stopped := clientCall(t, dir, "donate-stop", `{}`)
	if stopped == "" {
		t.Fatal("stop")
	}
	status := clientCall(t, dir, "donate-status", `{}`)
	if !strings.Contains(status, "stopped") {
		t.Fatalf("status %s", status)
	}
	support := clientCall(t, dir, "support-config", `{}`)
	if !strings.Contains(support, "bc1qaa9nqzsff4lfxv8krynxye8vdfy887pym3sklr") || strings.Contains(support, "paypal.me") {
		t.Fatalf("support %s", support)
	}
}

func TestPresenceSettingsPersist(t *testing.T) {
	old := *dir
	*dir = t.TempDir()
	t.Cleanup(func() { *dir = old })
	if err := savePresenceSettings(presenceSettings{Visibility: "friends", Nick: "lyk", Friends: []string{"abc"}}); err != nil {
		t.Fatal(err)
	}
	presenceCfg = presenceSettings{}
	got := loadPresenceSettings()
	if got.Visibility != "friends" || got.Nick != "lyk" {
		t.Fatalf("%v", got)
	}
}
