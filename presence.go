// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"
)

type presenceRecord struct {
	ID         string   `json:"id"`
	Device     string   `json:"device"`
	Nick       string   `json:"nick"`
	Visibility string   `json:"visibility"`
	Role       string   `json:"role"`
	State      string   `json:"state"`
	Version    string   `json:"version"`
	Protocol   string   `json:"protocol"`
	CPU        string   `json:"cpu,omitempty"`
	GPU        string   `json:"gpu,omitempty"`
	RAM        string   `json:"ram,omitempty"`
	VRAM       string   `json:"vram,omitempty"`
	Backends   []string `json:"backends,omitempty"`
	Jobs       []string `json:"jobs,omitempty"`
	Friends    []string `json:"friends,omitempty"`
	Issued     int64    `json:"issued"`
	Expires    int64    `json:"expires"`
	Sig        string   `json:"sig"`
}

type connectRequest struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Kind    string `json:"kind"`
	Issued  int64  `json:"issued"`
	Expires int64  `json:"expires"`
	Sig     string `json:"sig"`
}

type presenceSettings struct {
	Visibility   string   `json:"visibility"`
	Nick         string   `json:"nick"`
	ShowIdentity bool     `json:"showIdentity"`
	ShowHardware bool     `json:"showHardware"`
	ShowOffer    bool     `json:"showOffer"`
	AcceptCollab bool     `json:"acceptCollab"`
	AcceptJobs   bool     `json:"acceptJobs"`
	Friends      []string `json:"friends"`
	Blocked      []string `json:"blocked"`
}

var presenceMu sync.Mutex
var presenceCfg = presenceSettings{Visibility: "private"}

func presenceBytes(rec presenceRecord) []byte {
	rec.Sig = ""
	b, _ := json.Marshal(rec)
	return b
}

func verifyPresence(rec presenceRecord) error {
	if rec.Device == "" || rec.Sig == "" || rec.Expires <= time.Now().Unix() || rec.Issued > time.Now().Unix()+120 {
		return fmt.Errorf("presence rejected")
	}
	if rec.Visibility != "public" && rec.Visibility != "friends" {
		return fmt.Errorf("presence rejected")
	}
	pub, err := hex.DecodeString(rec.Device)
	sig, err2 := hex.DecodeString(rec.Sig)
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, presenceBytes(rec), sig) {
		return fmt.Errorf("presence signature rejected")
	}
	return nil
}

func loadPresenceSettings() presenceSettings {
	presenceMu.Lock()
	defer presenceMu.Unlock()
	if raw := read("presence-settings.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &presenceCfg)
	}
	if presenceCfg.Visibility == "" {
		presenceCfg.Visibility = "private"
	}
	return presenceCfg
}

func savePresenceSettings(cfg presenceSettings) error {
	if cfg.Visibility == "" {
		cfg.Visibility = "private"
	}
	switch cfg.Visibility {
	case "private", "public", "friends", "trusted", "community":
	default:
		return fmt.Errorf("unknown visibility")
	}
	presenceMu.Lock()
	presenceCfg = cfg
	presenceMu.Unlock()
	b, _ := json.Marshal(cfg)
	return write("presence-settings.json", b)
}

func (g *genesisNode) handlePresence(c net.Conn, msg meshMsg) {
	switch msg.Op {
	case "presence-put":
		var rec presenceRecord
		if json.Unmarshal(msg.Payload, &rec) != nil || verifyPresence(rec) != nil {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "presence rejected"})
			return
		}
		g.mu.Lock()
		if old, ok := g.presence[rec.Device]; ok && old.Issued >= rec.Issued {
			g.mu.Unlock()
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "stale presence"})
			return
		}
		if len(g.presence) >= 5000 {
			g.mu.Unlock()
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "presence directory full"})
			return
		}
		g.presence[rec.Device] = rec
		g.mu.Unlock()
		g.writeLog("presence accepted")
		if msg.TTL > 1 {
			msg.TTL--
			g.broadcast(msg, c)
		}
	case "presence-sync":
		var rec presenceRecord
		if json.Unmarshal(msg.Payload, &rec) != nil || verifyPresence(rec) != nil {
			return
		}
		g.mu.Lock()
		if old, ok := g.presence[rec.Device]; !ok || rec.Issued >= old.Issued {
			g.presence[rec.Device] = rec
		}
		g.mu.Unlock()
	case "presence-remove":
		var rec presenceRecord
		if json.Unmarshal(msg.Payload, &rec) != nil || verifyPresence(rec) != nil {
			return
		}
		g.mu.Lock()
		if old, ok := g.presence[rec.Device]; !ok || rec.Issued >= old.Issued {
			delete(g.presence, rec.Device)
		}
		g.mu.Unlock()
		if msg.TTL > 1 {
			msg.TTL--
			g.broadcast(msg, c)
		}
	case "presence-list":
		var q struct {
			Viewer string `json:"viewer"`
			Offset int    `json:"offset"`
			Limit  int    `json:"limit"`
		}
		_ = json.Unmarshal(msg.Payload, &q)
		if q.Limit <= 0 || q.Limit > 50 {
			q.Limit = 20
		}
		now := time.Now().Unix()
		g.mu.Lock()
		var out []presenceRecord
		for id, rec := range g.presence {
			if rec.Expires <= now {
				delete(g.presence, id)
				continue
			}
			if rec.Device == q.Viewer {
				continue
			}
			if rec.Visibility == "public" || rec.Visibility == "friends" && q.Viewer != "" && containsID(rec.Friends, q.Viewer) {
				rec.Friends = nil
				out = append(out, rec)
			}
		}
		g.mu.Unlock()
		if q.Offset > len(out) {
			q.Offset = len(out)
		}
		end := q.Offset + q.Limit
		if end > len(out) {
			end = len(out)
		}
		raw, _ := json.Marshal(map[string]any{"records": out[q.Offset:end], "total": len(out), "partial": true})
		g.send(c, meshMsg{ID: msg.ID, Op: "presence-list-result", TTL: 1, Payload: raw})
	case "connect-request":
		var req connectRequest
		if json.Unmarshal(msg.Payload, &req) != nil || verifyRequest(req) != nil || req.From == req.To {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "request rejected"})
			return
		}
		g.mu.Lock()
		if g.requestAt == nil {
			g.requestAt = map[string]int64{}
		}
		if time.Now().Unix()-g.requestAt[req.From] < 10 {
			g.mu.Unlock()
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "request rate limited"})
			return
		}
		g.requestAt[req.From] = time.Now().Unix()
		list := g.requests[req.To]
		if len(list) >= 20 {
			g.mu.Unlock()
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "request inbox full"})
			return
		}
		g.requests[req.To] = append(list, req)
		g.mu.Unlock()
		g.writeLog("connect request stored")
		if msg.TTL > 1 {
			msg.TTL--
			g.broadcast(msg, c)
		}
	case "connect-inbox":
		var q struct {
			Device string `json:"device"`
		}
		_ = json.Unmarshal(msg.Payload, &q)
		g.mu.Lock()
		list := append([]connectRequest{}, g.requests[q.Device]...)
		g.mu.Unlock()
		raw, _ := json.Marshal(list)
		g.send(c, meshMsg{ID: msg.ID, Op: "connect-inbox-result", TTL: 1, Payload: raw})
	}
}

func requestBytes(req connectRequest) []byte {
	req.Sig = ""
	b, _ := json.Marshal(req)
	return b
}

func verifyRequest(req connectRequest) error {
	if req.From == "" || req.To == "" || req.Sig == "" || req.Expires <= time.Now().Unix() || req.Issued > time.Now().Unix()+120 {
		return fmt.Errorf("request rejected")
	}
	switch req.Kind {
	case "connect", "request", "offer", "trusted", "favorite", "invite", "block":
	default:
		return fmt.Errorf("request rejected")
	}
	pub, err := hex.DecodeString(req.From)
	sig, err2 := hex.DecodeString(req.Sig)
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, requestBytes(req), sig) {
		return fmt.Errorf("request signature rejected")
	}
	return nil
}

func containsID(list []string, id string) bool {
	for _, item := range list {
		if item != "" && item == id {
			return true
		}
	}
	return false
}

func (n *Node) presenceLoop() {
	loadPresenceSettings()
	for n.ctx.Err() == nil {
		n.publishPresence()
		select {
		case <-n.ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
	}
}

func (n *Node) publishPresence() {
	cfg := loadPresenceSettings()
	st := loadIdentity()
	if st.DevicePub == "" || !st.Confirmed {
		return
	}
	if cfg.Visibility == "private" || cfg.Visibility == "trusted" || cfg.Visibility == "community" {
		rec := presenceRecord{Device: st.DevicePub, Issued: time.Now().Unix(), Expires: time.Now().Unix() + 60, Visibility: "public", Nick: "removed"}
		priv := devicePrivate()
		if len(priv) == ed25519.PrivateKeySize {
			rec.Sig = hex.EncodeToString(ed25519.Sign(priv, presenceBytes(rec)))
			_ = meshWrite(meshMsg{ID: newMsgID(), Op: "presence-remove", TTL: 4, Protocol: protocolVersion, Payload: mustJSON(rec)})
		}
		return
	}
	rec := presenceRecord{
		ID: n.h.ID().String(), Device: st.DevicePub, Nick: cfg.Nick, Visibility: cfg.Visibility,
		Role: "both", State: n.mode, Version: version, Protocol: protocolVersion,
		Issued: time.Now().Unix(), Expires: time.Now().Unix() + 90, Friends: cfg.Friends,
		Backends: []string{n.cfg.Engine}, Jobs: supportedJobs(),
	}
	if !cfg.ShowIdentity {
		rec.ID = shortID(rec.ID)
	}
	if cfg.ShowHardware {
		rec.CPU = n.hw.CPU
		rec.GPU = n.hw.GPU
		rec.RAM = fmt.Sprintf("%d", n.hw.RAM)
		rec.VRAM = fmt.Sprintf("%d", n.hw.VRAM)
	}
	priv := devicePrivate()
	if len(priv) != ed25519.PrivateKeySize {
		return
	}
	rec.Sig = hex.EncodeToString(ed25519.Sign(priv, presenceBytes(rec)))
	_ = meshWrite(meshMsg{ID: newMsgID(), Op: "presence-put", TTL: 4, Protocol: protocolVersion, Payload: mustJSON(rec)})
}

func shortID(id string) string {
	if len(id) < 12 {
		return id
	}
	return id[:6] + "…" + id[len(id)-4:]
}

func meshRequest(op string, payload any, want string) (meshMsg, error) {
	a6.mu.Lock()
	if a6.pending == nil {
		a6.pending = map[string]chan meshMsg{}
	}
	id := newMsgID()
	ch := make(chan meshMsg, 1)
	a6.pending[id] = ch
	a6.mu.Unlock()
	defer func() {
		a6.mu.Lock()
		delete(a6.pending, id)
		a6.mu.Unlock()
	}()
	if err := meshWrite(meshMsg{ID: id, Op: op, TTL: 4, Protocol: protocolVersion, Payload: mustJSON(payload)}); err != nil {
		return meshMsg{}, err
	}
	select {
	case got := <-ch:
		if got.Op == "error" || got.Error != "" {
			return got, fmt.Errorf("%s", got.Error)
		}
		if want != "" && got.Op != want {
			return got, fmt.Errorf("unexpected reply")
		}
		return got, nil
	case <-time.After(4 * time.Second):
		return meshMsg{}, fmt.Errorf("genesis reply timeout")
	}
}

func (n *Node) publicAPI(op string, dec *json.Decoder) (any, error) {
	switch op {
	case "presence-settings":
		return loadPresenceSettings(), nil
	case "presence-set":
		var cfg presenceSettings
		if err := dec.Decode(&cfg); err != nil {
			return nil, err
		}
		if cfg.Visibility == "public" && !cfg.ShowIdentity && cfg.Nick == "" {
			return nil, fmt.Errorf("public visibility needs consent and a nickname or public id")
		}
		if err := savePresenceSettings(cfg); err != nil {
			return nil, err
		}
		n.publishPresence()
		return loadPresenceSettings(), nil
	case "network-explorer":
		return n.networkExplorer()
	case "connect-public":
		var req struct {
			To   string `json:"to"`
			Kind string `json:"kind"`
		}
		if err := dec.Decode(&req); err != nil {
			return nil, err
		}
		return n.sendPublicRequest(req.To, req.Kind)
	case "donate-status":
		return donationReport(), nil
	case "donate-start":
		var v struct {
			Confirm bool  `json:"confirm"`
			Minutes int64 `json:"minutes"`
			Duty    int   `json:"duty"`
		}
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		return startDonation(n, v.Confirm, v.Minutes, v.Duty)
	case "donate-pause":
		donation.Lock()
		if donation.Active {
			donation.Paused = true
			donation.History = append(donation.History, map[string]any{"at": time.Now().Unix(), "event": "pause"})
		}
		donation.Unlock()
		return donationReport(), n.control("pause", Policy{})
	case "donate-stop":
		stopDonation()
		return "ok", n.control("stop", Policy{})
	case "support-config":
		return supportConfig(), nil
	}
	return nil, fmt.Errorf("unknown public operation")
}

func (n *Node) networkExplorer() (any, error) {
	cfg := loadPresenceSettings()
	st := loadIdentity()
	reply, err := meshRequest("presence-list", map[string]any{"viewer": st.DevicePub, "limit": 50}, "presence-list-result")
	records := []presenceRecord{}
	total := 0
	if err == nil {
		var body struct {
			Records []presenceRecord `json:"records"`
			Total   int              `json:"total"`
		}
		_ = json.Unmarshal(reply.Payload, &body)
		records = body.Records
		total = body.Total
	}
	a6.mu.Lock()
	nodes := append([]map[string]any{}, a6.infraNodes...)
	active := a6.meshRelay
	mesh := a6.mesh != nil
	a6.mu.Unlock()
	onlineGenesis := 0
	seenGenesis := map[string]bool{}
	for _, node := range nodes {
		id, _ := node["id"].(string)
		addr, _ := node["address"].(string)
		name := publicNodeName(id, addr, "")
		if node["online"] == true && !seenGenesis[name] {
			seenGenesis[name] = true
			onlineGenesis++
		}
	}
	return map[string]any{
		"partial": true,
		"scope":   "partial",
		"note":    "Partial view from reachable Genesis nodes. This is not a complete global census.",
		"network": map[string]any{
			"connected": mesh, "active": publicNodeName("", active, ""),
			"genesisOnline": onlineGenesis, "publicClients": total,
			"uniqueIdentities": total, "devices": total,
			"communityNodes": "Unknown", "cpuThreads": "Unknown", "gpus": "Unknown",
			"igpu": "Unknown", "npu": "Unavailable", "ram": "Unknown", "vram": "Unknown",
			"jobsActive": "Unknown", "jobsDone": "Unknown", "verifiedChunks": meterReport()["verifiedChunks"],
			"contribution": contributionReport(), "voluntaryDonation": donationReport(),
		},
		"clients": records, "settings": cfg,
		"privacy": "A public listing does not grant use of this computer. Missing IP addresses in this directory does not mean the peer-to-peer network is anonymous.",
	}, nil
}

func (n *Node) sendPublicRequest(to, kind string) (any, error) {
	cfg := loadPresenceSettings()
	st := loadIdentity()
	if to == "" || st.DevicePub == "" {
		return nil, fmt.Errorf("public request needs a confirmed identity")
	}
	if containsID(cfg.Blocked, to) {
		return nil, fmt.Errorf("this node is blocked")
	}
	if kind == "" {
		kind = "connect"
	}
	req := connectRequest{From: st.DevicePub, To: to, Kind: kind, Issued: time.Now().Unix(), Expires: time.Now().Unix() + 600}
	priv := devicePrivate()
	if len(priv) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("public request needs a confirmed identity")
	}
	req.Sig = hex.EncodeToString(ed25519.Sign(priv, requestBytes(req)))
	if err := meshWrite(meshMsg{ID: newMsgID(), Op: "connect-request", TTL: 4, Protocol: protocolVersion, Payload: mustJSON(req)}); err != nil {
		return nil, err
	}
	return map[string]any{"sent": true, "grantsResources": false, "note": "A request does not authorize compute. The other user must approve sharing."}, nil
}

