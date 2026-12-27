// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"time"
)

type alpha6State struct {
	prefer      string
	mu          sync.Mutex
	identity    identityState
	ledger      *experimentalLedger
	testCredits int64
	contrib     bool
	contribUsed int64
	jobs        []map[string]any
	receipts    []computeReceipt
	genesis     []string
	pins        map[string]string
	mesh        net.Conn
	meshPeer    string
	meshRelay   string
	meshState   string
	pending     map[string]chan meshMsg
	directFirst bool
	infraNodes  []map[string]any
	writeMu     sync.Mutex
}

var a6 alpha6State

func (n *Node) loadAlpha6() {
	a6.mu.Lock()
	defer a6.mu.Unlock()
	a6.identity = loadIdentity()
	a6.ledger = newLedger()
	a6.directFirst = true
	a6.pins = map[string]string{}
	if raw := read("gdcl.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), a6.ledger)
		if a6.ledger.Accounts == nil {
			a6.ledger.Accounts = map[string]*accountState{}
		}
		if a6.ledger.Seen == nil {
			a6.ledger.Seen = map[string]bool{}
		}
	}
	a6.contrib = true
	loadContribution()
	loadMeter()
	if raw := read("genesis-peers"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &a6.genesis)
	}
	if raw := read("genesis-pins"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &a6.pins)
	}
	for addr, id := range bootstrapPins() {
		if a6.pins[addr] == "" {
			a6.pins[addr] = id
		}
	}
	if len(a6.genesis) == 0 {
		a6.genesis = bootstrapAddresses()
	}
	if raw := read("contrib-used"); raw != "" {
		fmt.Sscan(raw, &a6.contribUsed)
	}
	if n != nil && n.h != nil {
		a6.meshPeer = n.h.ID().String()
	}
}

func manualGenesis() []string {
	var manual []string
	if raw := read("genesis-peers"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &manual)
	}
	return manual
}

func persistLedger() {
	if a6.ledger == nil {
		return
	}
	a6.ledger.mu.Lock()
	b, _ := json.Marshal(a6.ledger)
	a6.ledger.mu.Unlock()
	_ = write("gdcl.json", b)
}

func (n *Node) meshLoop() {
	var readers sync.WaitGroup
	defer readers.Wait()
	lastPing := time.Time{}
	for {
		if n.ctx.Err() != nil {
			return
		}
		a6.mu.Lock()
		addrs := append([]string{}, a6.genesis...)
		pins := map[string]string{}
		for k, v := range a6.pins {
			pins[k] = v
		}
		if idx := slices.Index(addrs, a6.prefer); idx > 0 {
			addrs[0], addrs[idx] = addrs[idx], addrs[0]
		}
		peerID := a6.meshPeer
		connected := a6.mesh != nil
		a6.mu.Unlock()
		if !connected && len(addrs) > 0 && peerID != "" {
			a6.mu.Lock()
			if a6.meshState == "reconnecting" || a6.meshRelay != "" {
				a6.meshState = "reconnecting"
			} else {
				a6.meshState = "connecting"
			}
			a6.mu.Unlock()
			for _, addr := range addrs {
				if n.ctx.Err() != nil {
					return
				}
				if !permittedAddress(addr) {
					continue
				}
				c, id, err := meshDial(addr, nil, pins[addr], 2*time.Second)
				if err != nil {
					continue
				}
				a6.mu.Lock()
				if n.ctx.Err() != nil {
					a6.mu.Unlock()
					c.Close()
					return
				}
				a6.mesh = c
				a6.meshRelay = addr
				a6.prefer = addr
				a6.meshState = "online"
				if a6.pins[addr] == "" {
					a6.pins[addr] = id
					b, _ := json.Marshal(a6.pins)
					_ = write("genesis-pins", b)
				}
				a6.mu.Unlock()
				_ = meshWrite(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: peerID, Protocol: protocolVersion})
				lastPing = time.Now()
				readers.Go(func() { n.readMesh(c) })
				_ = meshWrite(meshMsg{ID: newMsgID(), Op: "registry-get", TTL: 1, Protocol: protocolVersion})
				diag("failover", "connected to genesis")
				diag("authentication", "genesis pin accepted")
				break
			}
		} else if connected && time.Since(lastPing) > 3*time.Second {
			_ = meshWrite(meshMsg{ID: newMsgID(), Op: "ping", TTL: 1, Protocol: protocolVersion})
			lastPing = time.Now()
		}
		select {
		case <-n.ctx.Done():
			return
		case <-time.After(400 * time.Millisecond):
		}
	}
}

func (a *alpha6State) failPending(reason string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, ch := range a.pending {
		select {
		case ch <- meshMsg{ID: id, Op: "error", Error: reason}:
		default:
		}
	}
}

func (n *Node) readMesh(c net.Conn) {
	r := bufio.NewReader(c)
	for {
		_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
		line, err := r.ReadBytes('\n')
		if err != nil || n.ctx.Err() != nil {
			a6.mu.Lock()
			if a6.mesh == c {
				a6.meshState = "reconnecting"
				a6.meshRelay = ""
				closeRelayPipes()
				for id, ch := range a6.pending {
					select {
					case ch <- meshMsg{ID: id, Op: "error", Error: "mesh disconnected"}:
					default:
					}
				}
				a6.mesh = nil
			}
			a6.mu.Unlock()
			c.Close()
			diag("failover", "genesis connection lost")
			return
		}
		var msg meshMsg
		if json.Unmarshal(line, &msg) != nil {
			continue
		}
		if n.onRelayMessage(msg) {
			continue
		}
		if msg.Op == "registry-value" && len(msg.Payload) > 0 {
			_ = saveTrustedRegistry(msg.Payload)
		}
		if msg.Op == "result" || msg.Op == "error" || msg.Op == "lookup-result" || msg.Op == "ledger-value" || msg.Op == "directory-result" || msg.Op == "registry-value" || msg.Op == "presence-list-result" || msg.Op == "connect-inbox-result" || msg.Op == "public-stats-result" {
			a6.mu.Lock()
			ch := a6.pending[msg.ID]
			a6.mu.Unlock()
			if ch != nil {
				select {
				case ch <- msg:
				default:
				}
			}
			continue
		}
		if msg.Op == "forward" {
			// Raw directory IDs are not authenticated private-group principals.
			_ = meshWrite(meshMsg{ID: msg.ID, Op: "error", TTL: 6, To: msg.From, Error: "authenticated private dispatch required"})
		}
	}
}

func (n *Node) alpha6API(op string, dec *json.Decoder) (any, error) {
	switch op {
	case "alpha6":
		n.Lock()
		active := n.current != nil
		mode := n.mode
		plus, minus := n.saved.Plus, n.saved.Minus
		n.Unlock()
		a6.mu.Lock()
		defer a6.mu.Unlock()
		return map[string]any{
			"activeJob": active, "sharing": mode, "testPlus": plus, "testMinus": minus, "version": version, "jobs": supportedJobs(), "identity": a6.identity.RootPub,
			"confirmed": a6.identity.Confirmed, "credits": experimentalCredits(),
			"creditsExperimental": true, "testCredits": formatCredits(a6.testCredits),
			"contrib": true, "contribution": contributionReport(), "capabilities": localCapabilities(),
			"mesh": a6.mesh != nil, "relay": publicNodeName("", a6.meshRelay, ""), "meshState": a6.meshState, "directFirst": a6.directFirst,
			"manualConfigured": len(manualGenesis()) > 0,
			"meter":            meterReport(), "devices": len(a6.identity.Devices),
			"note": "credits are experimental and have no monetary value",
			"bft":  false,
		}, nil
	case "identity-status":
		st := loadIdentity()
		return map[string]any{"root": st.RootPub, "device": st.DevicePub, "confirmed": st.Confirmed, "devices": len(st.Devices)}, nil
	case "identity-create":
		st, payload, err := createIdentity()
		if err != nil {
			return nil, err
		}
		a6.mu.Lock()
		a6.identity = st
		a6.mu.Unlock()
		_ = payload
		return map[string]any{"root": st.RootPub, "confirmed": false, "warning": "If this Recovery QR is lost, the identity cannot be restored."}, nil
	case "identity-qr":
		png, err := recoveryQRPNG()
		if err != nil {
			return nil, err
		}
		return map[string]any{"png": png, "kind": "private-recovery"}, nil
	case "identity-public-qr":
		png, err := publicIdentityQR()
		if err != nil {
			return nil, err
		}
		return map[string]any{"png": png, "kind": "public-identity"}, nil
	case "identity-confirm":
		if err := confirmIdentity(); err != nil {
			return nil, err
		}
		a6.mu.Lock()
		a6.identity = loadIdentity()
		a6.mu.Unlock()
		return "ok", nil
	case "identity-recover":
		var v struct {
			Recovery string `json:"recovery"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		st, err := recoverIdentity(v.Recovery)
		if err != nil {
			return nil, err
		}
		a6.mu.Lock()
		a6.identity = st
		a6.mu.Unlock()
		return map[string]any{"root": st.RootPub, "confirmed": true, "creditsConfirmed": false, "note": "The Recovery QR restores the identity key. Credits appear only if verified replicas are found."}, nil
	case "device-pair":
		var v struct {
			Device string `json:"device"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		cert, err := pairDevice(v.Device)
		if err != nil {
			return nil, err
		}
		a6.identity = loadIdentity()
		return map[string]any{"certificate": cert, "sharedBalance": true}, nil
	case "device-revoke":
		var v struct {
			Device string `json:"device"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		if err := revokeDevice(v.Device); err != nil {
			return nil, err
		}
		a6.identity = loadIdentity()
		return "ok", nil
	case "genesis-set":
		var v struct {
			Peers []string `json:"peers"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		b, _ := json.Marshal(v.Peers)
		if err := write("genesis-peers", b); err != nil {
			return nil, err
		}
		a6.mu.Lock()
		a6.genesis = v.Peers
		a6.prefer = ""
		if a6.mesh != nil && !slices.Contains(v.Peers, a6.meshRelay) {
			_ = a6.mesh.Close()
		}
		a6.mu.Unlock()
		return "ok", nil
	case "job-remote":
		var v remoteRequest
		if e := dec.Decode(&v); e != nil {
			return nil, e
		}
		return n.remote(v)
	case "job-submit":
		var req JobRequest
		if err := dec.Decode(&req); err != nil {
			return nil, err
		}
		res, chunks, err := runScheduled(req, false)
		if err != nil {
			recordMeterEvent(meterEvent{Class: "Failed", Type: req.Type, Backend: "cpu"})
			return nil, err
		}
		if req.Type != "montecarlo-v1" {
			if err := verifyJob(req, res); err != nil {
				recordMeterEvent(meterEvent{Class: "Failed", Type: req.Type, Backend: "cpu"})
				return nil, err
			}
		}
		jobID := strings.SplitN(chunks[0].ID, ":", 2)[0]
		for _, ch := range chunks {
			if ch.Done {
				recordMeterEvent(meterEvent{Class: "Verified", Type: req.Type, Units: ch.Units, Backend: "cpu", Chunk: ch.ID})
			}
		}
		var receipt any
		if loadIdentity().RootPub != "" && loadIdentity().Confirmed {
			if rec, err := localReceipt(req, res, jobID, jobID+":all"); err == nil {
				receipt = rec
				a6.mu.Lock()
				a6.receipts = append(a6.receipts, rec)
				a6.mu.Unlock()
			}
		}
		a6.mu.Lock()
		a6.jobs = append(a6.jobs, map[string]any{"id": jobID, "type": req.Type, "digest": res.Digest, "units": res.Units, "verified": true, "chunks": len(chunks), "free": true})
		a6.mu.Unlock()
		n.Lock()
		n.event(Event{Type: req.Type, Direction: "job", State: "complete", Peer: "local", Job: jobID, Digest: res.Digest, Engine: "cpu"})
		n.Unlock()
		return map[string]any{"jobId": jobID, "verified": true, "provider": "local", "result": res, "receipt": receipt, "creditsChanged": false}, nil
	case "job-status":
		a6.mu.Lock()
		defer a6.mu.Unlock()
		return a6.jobs, nil
	case "meter":
		return meterReport(), nil
	case "credits":
		return map[string]any{"experimental": experimentalCredits(), "test": formatCredits(a6.testCredits), "transferable": false, "monetary": false}, nil
	case "credit-settle":
		return settleVerified(dec)
	case "contrib":
		var v struct {
			Enable *bool `json:"enable"`
		}
		_ = dec.Decode(&v)
		if v.Enable != nil && !*v.Enable {
			return nil, fmt.Errorf("the 1 percent development contribution cannot be disabled")
		}
		return contributionReport(), nil
	case "capabilities":
		return localCapabilities(), nil
	case "infra-status", "developer-dashboard":
		return developerDispatch("infra-status", nil)
	case "infra-advanced":
		a6.mu.Lock()
		addrs := append([]string{}, a6.genesis...)
		pins := map[string]string{}
		for k, v := range a6.pins {
			pins[k] = v
		}
		active := a6.meshRelay
		a6.mu.Unlock()
		return map[string]any{"nodes": probeInfra(addrs, pins), "active": active, "diagnostics": recentDiag()}, nil
	case "network-explorer", "presence-settings", "presence-set", "connect-public", "donate-status", "donate-start", "donate-pause", "donate-stop", "support-config":
		return n.publicAPI(op, dec)
	case "providers":
		return n.providers(), nil
	case "job-progress":
		return n.status(), nil
	case "test-pair-create":
		return developerDispatch("pair-create", nil)
	case "test-pair-accept":
		var v struct {
			Payload string `json:"payload"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		return developerDispatch("pair-accept", map[string]any{"payload": v.Payload})
	case "test-pair-list":
		return developerDispatch("pair-list", nil)
	case "test-pair-revoke":
		var v struct {
			ID string `json:"id"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		return developerDispatch("pair-revoke", map[string]any{"id": v.ID})
	case "test-stop":
		return stopTestsAndNotify()
	case "help":
		return helpText(), nil
	case "developer":
		return developerAPI(dec)
	}
	return nil, fmt.Errorf("unknown alpha6 operation")
}

func settleVerified(dec *json.Decoder) (any, error) {
	var v struct {
		Receipt computeReceipt `json:"receipt"`
		Cost    string         `json:"cost"`
	}
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	st := loadIdentity()
	if err := verifyReceipt(v.Receipt, st); err != nil {
		return nil, err
	}
	cost, err := parseCredits(v.Cost)
	if err != nil {
		return nil, err
	}
	rate := creditRate(v.Receipt.Type, v.Receipt.Units)
	if rate == 0 || cost <= 0 || cost > rate {
		return nil, fmt.Errorf("this workload is not creditable at that amount")
	}
	priv := devicePrivate()
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("device key missing")
	}
	a6.mu.Lock()
	defer a6.mu.Unlock()
	acc := a6.ledger.snapshot()[st.RootPub]
	reserve := ledgerEntry{Seq: acc.Seq + 1, Prev: acc.Head, Kind: "reserve", Account: st.RootPub, Amount: cost, Job: v.Receipt.Job, Chunk: v.Receipt.Chunk, Device: st.DevicePub}
	signEntry(priv, &reserve)
	if err := a6.ledger.apply(priv.Public().(ed25519.PublicKey), reserve); err != nil {
		return nil, err
	}
	acc = a6.ledger.snapshot()[st.RootPub]
	settle := ledgerEntry{Seq: acc.Seq + 1, Prev: acc.Head, Kind: "settle", Account: st.RootPub, Amount: cost, Job: v.Receipt.Job, Chunk: v.Receipt.Chunk, Device: st.DevicePub}
	signEntry(priv, &settle)
	if err := a6.ledger.apply(priv.Public().(ed25519.PublicKey), settle); err != nil {
		return nil, err
	}
	persistLedger()
	return map[string]any{"experimental": experimentalCredits(), "settled": formatCredits(cost), "final": false}, nil
}

func developerAPI(dec *json.Decoder) (any, error) {
	var v struct {
		Action string `json:"action"`
		Amount string `json:"amount"`
		Pub    string `json:"pub"`
		Sig    string `json:"sig"`
	}
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if err := authorizedDeveloper(v.Pub, v.Sig, v.Action); err != nil {
		return nil, err
	}
	if v.Action == "test-credit" {
		q, err := parseCredits(v.Amount)
		if err != nil {
			return nil, err
		}
		a6.mu.Lock()
		a6.testCredits += q
		test := a6.testCredits
		a6.mu.Unlock()
		return map[string]any{"test": formatCredits(test), "experimentalUnchanged": experimentalCredits()}, nil
	}
	if v.Action == "status" {
		return map[string]any{"ok": true, "experimental": experimentalCredits(), "test": formatCredits(a6.testCredits)}, nil
	}
	return nil, fmt.Errorf("unknown developer action")
}

func experimentalCredits() string {
	if a6.ledger == nil || a6.identity.RootPub == "" {
		return formatCredits(0)
	}
	st := a6.ledger.snapshot()[a6.identity.RootPub]
	return formatCredits(st.Available)
}

var meterMu sync.Mutex
var meterOK, meterFail int64
var meterUnits = map[string]int64{}

func recordMeter(kind string, units int64, ok bool) {
	if ok {
		recordMeterEvent(meterEvent{Class: "Verified", Type: kind, Units: units, Backend: "cpu"})
		return
	}
	recordMeterEvent(meterEvent{Class: "Failed", Type: kind})
}

func meterSummary() map[string]any { return meterReport() }

func helpText() map[string]string {
	return map[string]string{
		"en": "Install GRGPU, create an identity, save the Recovery QR, connect, and share only when you choose. Credits in this version are experimental and have no cash value. If the Recovery QR and the root key are both lost, the identity cannot be restored by anyone.",
		"el": "Εγκατέστησε το GRGPU, δημιούργησε ταυτότητα, φύλαξε το Recovery QR, συνδέσου και μοίρασε ισχύ μόνο όταν το επιλέξεις. Τα credits αυτής της έκδοσης είναι πειραματικά και δεν έχουν χρηματική αξία. Αν χαθούν και το Recovery QR και το ριζικό κλειδί, κανείς δεν μπορεί να επαναφέρει την ταυτότητα.",
	}
}

func devicePrivate() ed25519.PrivateKey {
	b, _ := hex.DecodeString(loadIdentity().DevicePriv)
	return ed25519.PrivateKey(b)
}
