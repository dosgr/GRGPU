// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type genesisConfig struct {
	Listen string            `json:"listen"`
	Health string            `json:"health"`
	Data   string            `json:"data"`
	Peers  []string          `json:"peers"`
	Pins   map[string]string `json:"pins"`
	Roles  []string          `json:"roles"`
	Name   string            `json:"name"`
	Class  string            `json:"class"`
	Beacon string            `json:"beacon"`
	Limits infraLimits       `json:"limits"`
}

type infraLimits struct {
	MaxPeers       int `json:"maxPeers"`
	MaxStoreMB     int `json:"maxStoreMB"`
	MaxConns       int `json:"maxConns"`
	MaxJobs        int `json:"maxJobs"`
	MaxMsgBytes    int `json:"maxMsgBytes"`
	RatePerMin     int `json:"ratePerMin"`
	IdleTimeoutS   int `json:"idleTimeoutSec"`
	MaxBytesPerSec int `json:"maxBytesPerSec"`
	LogMaxMB       int `json:"logMaxMB"`
	LogKeep        int `json:"logKeep"`
	RetentionHours int `json:"retentionHours"`
}

type meshMsg struct {
	ID       string          `json:"id"`
	Op       string          `json:"op"`
	TTL      int             `json:"ttl"`
	From     string          `json:"from,omitempty"`
	To       string          `json:"to,omitempty"`
	Peer     string          `json:"peer,omitempty"`
	Protocol string          `json:"protocol,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	Error    string          `json:"error,omitempty"`
}

type genesisNode struct {
	done         chan struct{}
	shutdown     sync.Once
	healthServer *http.Server
	cfg          genesisConfig
	id           string
	priv         ed25519.PrivateKey
	cert         tls.Certificate
	mu           sync.Mutex
	peers        map[string]net.Conn
	users        map[string]net.Conn
	where        map[string]string
	seen         map[string]time.Time
	ledger       *experimentalLedger
	store        map[string][]byte
	ln           net.Listener
	started      time.Time
	conns        int
	jobs         int
	window       time.Time
	hits         int
	jobAt        map[string]time.Time
	storeAt      map[string]int64
	tests        map[string]bool
	waits        map[string]relayWait
	circuits     map[string]*relayCircuit
	dials        map[string]net.Conn
	transit      map[string]relayTransit
	selfDial     map[string]bool
	presence     map[string]presenceRecord
	requests     map[string][]connectRequest
	requestAt    map[string]int64
	sendMu       sync.Mutex
	bwMu         sync.Mutex
	bwAt         time.Time
	bwUsed       int
	bytesIn      int64
	bytesOut     int64
}

func runGenesis(args []string) error {
	cfgPath := "genesis.json"
	for i := 0; i < len(args); i++ {
		if args[i] == "-config" && i+1 < len(args) {
			cfgPath = args[i+1]
		}
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	var cfg genesisConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	g, err := startGenesisNode(cfg)
	if err != nil {
		return err
	}
	log.Printf("GRGPU genesis node ready listen=%s roles=%s encrypted=tls13", g.cfg.Listen, strings.Join(g.cfg.Roles, ","))
	select {}
}

func startGenesisNode(cfg genesisConfig) (*genesisNode, error) {
	if cfg.Listen == "" {
		cfg.Listen = "0.0.0.0:7741"
	}
	if cfg.Health == "" {
		cfg.Health = "127.0.0.1:7742"
	}
	if cfg.Data == "" {
		cfg.Data = "genesis-data"
	}
	if cfg.Pins == nil {
		cfg.Pins = map[string]string{}
	}
	if cfg.Class == "" {
		cfg.Class = "genesis"
	}
	if cfg.Name == "" {
		cfg.Name = "infrastructure"
	}
	if err := os.MkdirAll(cfg.Data, 0700); err != nil {
		return nil, err
	}
	g := &genesisNode{
		done: make(chan struct{}), healthServer: &http.Server{Addr: cfg.Health, ReadHeaderTimeout: 4 * time.Second}, cfg: cfg, peers: map[string]net.Conn{}, users: map[string]net.Conn{},
		where: map[string]string{}, seen: map[string]time.Time{}, ledger: newLedger(), store: map[string][]byte{},
		started: time.Now(), jobAt: map[string]time.Time{}, storeAt: map[string]int64{}, tests: map[string]bool{},
		waits: map[string]relayWait{}, circuits: map[string]*relayCircuit{}, dials: map[string]net.Conn{}, transit: map[string]relayTransit{}, selfDial: map[string]bool{}, presence: map[string]presenceRecord{}, requests: map[string][]connectRequest{}, requestAt: map[string]int64{},
	}
	if err := g.loadKey(); err != nil {
		return nil, err
	}
	g.load()
	ln, err := meshListen(cfg.Listen, g.cert)
	if err != nil {
		return nil, err
	}
	g.ln = ln
	g.cfg.Listen = ln.Addr().String()
	g.applyLimitDefaults()
	go g.health()
	go g.dialPeers()
	go g.expireSeen()
	go g.accept()
	startBeacon(g, cfg.Beacon)
	go g.maintain()
	g.writeLog("node ready " + g.cfg.Name)
	return g, nil
}

func (g *genesisNode) applyLimitDefaults() {
	if g.cfg.Limits.MaxPeers <= 0 {
		g.cfg.Limits.MaxPeers = 64
	}
	if g.cfg.Limits.MaxStoreMB <= 0 {
		g.cfg.Limits.MaxStoreMB = 256
	}
	if g.cfg.Limits.MaxConns <= 0 {
		g.cfg.Limits.MaxConns = 128
	}
	if g.cfg.Limits.MaxJobs <= 0 {
		g.cfg.Limits.MaxJobs = 32
	}
	if g.cfg.Limits.MaxMsgBytes <= 0 {
		g.cfg.Limits.MaxMsgBytes = 1 << 20
	}
	if g.cfg.Limits.RatePerMin <= 0 {
		g.cfg.Limits.RatePerMin = 600
	}
	if g.cfg.Limits.IdleTimeoutS <= 0 {
		g.cfg.Limits.IdleTimeoutS = 120
	}
	if g.cfg.Limits.MaxBytesPerSec <= 0 {
		g.cfg.Limits.MaxBytesPerSec = 4 << 20
	}
	if g.cfg.Limits.LogMaxMB <= 0 {
		g.cfg.Limits.LogMaxMB = 8
	}
	if g.cfg.Limits.LogKeep <= 0 {
		g.cfg.Limits.LogKeep = 5
	}
	if g.cfg.Limits.RetentionHours <= 0 {
		g.cfg.Limits.RetentionHours = 168
	}
}

func (g *genesisNode) allowRequest() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if now.Sub(g.window) > time.Minute {
		g.window = now
		g.hits = 0
	}
	g.hits++
	return g.hits <= g.cfg.Limits.RatePerMin
}

func (g *genesisNode) loadKey() error {
	keyPath := filepath.Join(g.cfg.Data, "node.seed")
	if b, err := os.ReadFile(keyPath); err == nil {
		seed, err := hex.DecodeString(strings.TrimSpace(string(b)))
		if err != nil || len(seed) != ed25519.SeedSize {
			return err
		}
		g.priv = ed25519.NewKeyFromSeed(seed)
	} else {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		g.priv = priv
		if err := os.WriteFile(keyPath, []byte(hex.EncodeToString(priv.Seed())), 0600); err != nil {
			return err
		}
	}
	g.id = hex.EncodeToString(g.priv.Public().(ed25519.PublicKey))
	cert, err := meshCertificate(g.priv)
	if err != nil {
		return err
	}
	g.cert = cert
	_ = os.WriteFile(filepath.Join(g.cfg.Data, "node.key"), []byte(g.id), 0644)
	return nil
}

func (g *genesisNode) accept() {
	for {
		c, err := g.ln.Accept()
		if err != nil {
			return
		}
		g.mu.Lock()
		over := g.conns >= g.cfg.Limits.MaxConns
		if !over {
			g.conns++
		}
		g.mu.Unlock()
		if over {
			_ = c.Close()
			continue
		}
		go func() {
			g.serve(limitConn{Conn: c, g: g})
			g.mu.Lock()
			if g.conns > 0 {
				g.conns--
			}
			g.mu.Unlock()
		}()
	}
}

func (g *genesisNode) Close() {
	g.shutdown.Do(func() { close(g.done); g.healthServer.Close() })
	if g.ln != nil {
		_ = g.ln.Close()
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, c := range g.peers {
		_ = c.Close()
	}
	for _, c := range g.users {
		if c != nil {
			_ = c.Close()
		}
	}
}

func (g *genesisNode) health() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ok": true, "id": g.id, "name": g.cfg.Name, "class": g.cfg.Class, "version": version,
			"protocol": protocolVersion, "users": liveUsers(g.users), "peers": livePeers(g.peers),
			"roles": g.cfg.Roles, "bft": false, "encrypted": true,
			"note": "same-operator genesis nodes are not independent Byzantine validators",
		})
	})
	g.healthServer.Handler = mux
	_ = g.healthServer.ListenAndServe()
}

func (g *genesisNode) dialPeers() {
	for {
		if g.ln == nil {
			return
		}
		g.mu.Lock()
		addrs := append([]string(nil), g.cfg.Peers...)
		g.mu.Unlock()
		for _, addr := range addrs {
			g.mu.Lock()
			_, ok := g.peers[addr]
			skip := g.selfDial[addr] || addr == g.cfg.Listen
			g.mu.Unlock()
			if ok || skip {
				continue
			}
			c, id, err := meshDial(addr, &g.cert, g.cfg.Pins[addr], 3*time.Second)
			if err != nil {
				continue
			}
			if id == g.id {
				_ = c.Close()
				g.mu.Lock()
				g.selfDial[addr] = true
				g.mu.Unlock()
				g.writeLog("ignored self connection")
				continue
			}
			g.mu.Lock()
			if old := g.peers[id]; old != nil {
				g.mu.Unlock()
				_ = c.Close()
				continue
			}
			c = limitConn{Conn: c, g: g}
			g.peers[addr] = c
			g.peers[id] = c
			g.mu.Unlock()
			go g.serve(c)
			g.send(c, meshMsg{ID: newMsgID(), Op: "peer-hello", TTL: 1, From: g.id, Peer: g.cfg.Listen, Protocol: protocolVersion})
			g.send(c, meshMsg{ID: newMsgID(), Op: "peer-exchange", TTL: 3, From: g.id, Payload: g.peerPayload()})
			g.send(c, meshMsg{ID: newMsgID(), Op: "sync-pull", TTL: 1, From: g.id, Protocol: protocolVersion})
			g.send(c, meshMsg{ID: newMsgID(), Op: "registry-value", TTL: 1, From: g.id, Payload: g.registryRaw()})
		}
		select {
		case <-g.done:
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (g *genesisNode) peerPayload() json.RawMessage {
	g.mu.Lock()
	defer g.mu.Unlock()
	raw, _ := json.Marshal(map[string]any{"id": g.id, "listen": g.cfg.Listen, "users": keysOf(g.users), "peers": g.cfg.Peers})
	return raw
}

func keysOfBool(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func keysOf(m map[string]net.Conn) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func (g *genesisNode) expireSeen() {
	for {
		select {
		case <-g.done:
			return
		case <-time.After(30 * time.Second):
		}
		g.mu.Lock()
		for slot, w := range g.waits {
			if time.Now().After(w.Expires) {
				delete(g.waits, slot)
			}
		}
		cut := time.Now().Add(-2 * time.Minute)
		for id, at := range g.seen {
			if at.Before(cut) {
				delete(g.seen, id)
			}
		}
		g.mu.Unlock()
	}
}

func (g *genesisNode) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	for {
		_ = c.SetReadDeadline(time.Now().Add(time.Duration(g.cfg.Limits.IdleTimeoutS) * time.Second))
		line, err := r.ReadBytes('\n')
		if err != nil {
			g.dropConn(c)
			return
		}
		if len(line) > g.cfg.Limits.MaxMsgBytes {
			g.dropConn(c)
			return
		}
		var peek meshMsg
		_ = json.Unmarshal(line, &peek)
		if peek.Op != "relay-data" && peek.Op != "relay-close" && peek.Op != "ping" && !g.allowRequest() {
			continue
		}
		var msg meshMsg
		if json.Unmarshal(line, &msg) != nil || msg.ID == "" || msg.TTL <= 0 {
			continue
		}
		g.handle(c, msg)
	}
}

func (g *genesisNode) handle(c net.Conn, msg meshMsg) {
	seenKey := msg.ID + "|" + msg.Op
	g.mu.Lock()
	if _, dup := g.seen[seenKey]; dup {
		g.mu.Unlock()
		return
	}
	g.seen[seenKey] = time.Now()
	g.mu.Unlock()
	switch msg.Op {
	case "status":
		if !compatibleProtocol(msg.Protocol) {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "incompatible protocol"})
			return
		}
		g.send(c, meshMsg{ID: msg.ID, Op: "status-result", TTL: 1, From: g.id, Protocol: protocolVersion, Payload: g.statusPayload()})
	case "hello":
		if msg.Peer == "" {
			return
		}
		if !compatibleProtocol(msg.Protocol) {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "incompatible protocol"})
			return
		}
		g.mu.Lock()
		g.users[msg.Peer] = c
		g.where[msg.Peer] = g.id
		g.mu.Unlock()
		g.broadcast(meshMsg{ID: newMsgID(), Op: "presence", TTL: 4, Peer: msg.Peer, From: g.id}, c)
		g.send(c, meshMsg{ID: newMsgID(), Op: "hello-ok", TTL: 1, From: g.id})
	case "sync-pull":
		if !compatibleProtocol(msg.Protocol) {
			return
		}
		g.mu.Lock()
		raw, _ := json.Marshal(g.store)
		g.mu.Unlock()
		g.send(c, meshMsg{ID: msg.ID, Op: "sync-value", TTL: 1, Payload: raw})
	case "sync-value":
		var incoming map[string][]byte
		if json.Unmarshal(msg.Payload, &incoming) == nil {
			g.mu.Lock()
			for k, v := range incoming {
				if strings.Contains(k, "recovery") || strings.Contains(string(v), "grgpu-recovery-v1") {
					continue
				}
				if _, ok := g.store[k]; !ok {
					g.store[k] = v
				}
			}
			g.mu.Unlock()
			g.persist()
		}
	case "peer-hello":
		if !compatibleProtocol(msg.Protocol) {
			return
		}
		g.mu.Lock()
		if msg.From == g.id {
			g.mu.Unlock()
			_ = c.Close()
			return
		}
		if msg.From != "" {
			if old := g.peers[msg.From]; old != nil && old != c {
				// Simultaneous dial: both ends keep the connection initiated by the smaller ID.
				if g.id < msg.From {
					g.mu.Unlock()
					c.Close()
					return
				}
				_ = old.Close()
			}
			g.peers[msg.From] = c
		} else {
			g.peers[c.RemoteAddr().String()] = c
		}
		g.mu.Unlock()
		if msg.TTL > 1 {
			msg.TTL--
			g.broadcast(msg, c)
		}
	case "peer-exchange":
		var info struct {
			Peers []string `json:"peers"`
		}
		_ = json.Unmarshal(msg.Payload, &info)
		g.mu.Lock()
		for _, addr := range info.Peers {
			known := false
			for _, have := range g.cfg.Peers {
				if have == addr {
					known = true
				}
			}
			if !known && addr != "" && addr != g.cfg.Listen && !g.selfDial[addr] {
				g.cfg.Peers = append(g.cfg.Peers, addr)
			}
		}
		g.mu.Unlock()
		if msg.TTL > 1 {
			msg.TTL--
			msg.ID = newMsgID()
			g.broadcast(msg, c)
		}
	case "presence":
		if msg.Peer != "" {
			g.mu.Lock()
			g.where[msg.Peer] = msg.From
			g.mu.Unlock()
		}
		if msg.TTL > 1 {
			msg.TTL--
			msg.ID = newMsgID()
			g.broadcast(msg, c)
		}
	case "lookup":
		g.mu.Lock()
		where := g.where[msg.Peer]
		_, local := g.users[msg.Peer]
		g.mu.Unlock()
		raw, _ := json.Marshal(map[string]any{"peer": msg.Peer, "relay": where, "local": local})
		g.send(c, meshMsg{ID: msg.ID, Op: "lookup-result", TTL: 1, Payload: raw})
	case "forward":
		if !g.beginJob(msg.ID) {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "job limit", To: msg.From})
			return
		}
		g.deliver(c, msg)
	case "result", "error":
		g.endJob(msg.ID)
		g.deliver(c, msg)
	case "test-exec", "test-stop", "test-revoke":
		g.deliver(c, msg)
	case "test-result":
		g.deliver(c, msg)
	case "test-ready":
		if msg.Peer != "" {
			g.mu.Lock()
			g.tests[msg.Peer] = true
			g.users[msg.Peer] = c
			g.mu.Unlock()
		}
	case "registry-value":
		_ = g.acceptRegistry(msg.Payload)
	case "store-put":
		var item struct {
			Key   string `json:"key"`
			Value []byte `json:"value"`
		}
		if json.Unmarshal(msg.Payload, &item) == nil && item.Key != "" && len(item.Value) < 1<<20 && !strings.Contains(item.Key, "recovery") && !strings.Contains(string(item.Value), "grgpu-recovery-v1") {
			g.mu.Lock()
			size := 0
			for _, v := range g.store {
				size += len(v)
			}
			if size+len(item.Value) > g.cfg.Limits.MaxStoreMB*1024*1024 {
				g.mu.Unlock()
				g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "store limit"})
				return
			}
			g.store[item.Key] = item.Value
			g.noteStore(item.Key)
			g.mu.Unlock()
			g.persist()
			if msg.TTL > 1 {
				msg.TTL--
				msg.ID = newMsgID()
				g.broadcast(msg, c)
			}
		}
	case "store-get":
		var item struct {
			Key string `json:"key"`
		}
		_ = json.Unmarshal(msg.Payload, &item)
		g.mu.Lock()
		val := g.store[item.Key]
		g.mu.Unlock()
		raw, _ := json.Marshal(map[string][]byte{"value": val})
		g.send(c, meshMsg{ID: newMsgID(), Op: "store-value", TTL: 1, Payload: raw})
	case "ledger-put":
		var e ledgerEntry
		if json.Unmarshal(msg.Payload, &e) != nil {
			return
		}
		pub, err := hex.DecodeString(e.Signer)
		if err != nil || g.ledger.apply(ed25519.PublicKey(pub), e) != nil {
			g.send(c, meshMsg{ID: newMsgID(), Op: "error", TTL: 1, Error: "ledger entry rejected"})
			return
		}
		g.persist()
		if msg.TTL > 1 {
			msg.TTL--
			msg.ID = newMsgID()
			g.broadcast(msg, c)
		}
	case "ledger-get":
		g.mu.Lock()
		raw, _ := json.Marshal(g.ledger.Log)
		g.mu.Unlock()
		g.send(c, meshMsg{ID: newMsgID(), Op: "ledger-value", TTL: 1, Payload: raw})
	case "ping":
		g.send(c, meshMsg{ID: newMsgID(), Op: "pong", TTL: 1, From: g.id})
	case "registry-get":
		raw := g.registryRaw()
		g.send(c, meshMsg{ID: msg.ID, Op: "registry-value", TTL: 1, Payload: raw})
	case "directory":
		g.mu.Lock()
		raw, _ := json.Marshal(map[string]any{"users": keysOf(g.users), "tests": keysOfBool(g.tests), "peers": livePeers(g.peers), "name": g.cfg.Name, "jobs": g.jobs})
		g.mu.Unlock()
		g.send(c, meshMsg{ID: msg.ID, Op: "directory-result", TTL: 1, Payload: raw})
	case "relay-wait", "relay-dial", "relay-open", "relay-data", "relay-close":
		g.handleRelay(c, msg)
	case "presence-put", "presence-remove", "presence-list", "presence-sync", "connect-request", "connect-inbox":
		g.handlePresence(c, msg)
	case "capability-put":
		g.storePublic("capability:"+msg.From, msg.Payload)
		g.send(c, meshMsg{ID: msg.ID, Op: "capability-ok", TTL: 1})
	case "identity-put":
		if strings.Contains(string(msg.Payload), "grgpu-recovery-v1") || strings.Contains(string(msg.Payload), "private") {
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "public records only"})
			return
		}
		g.storePublic("identity:"+msg.From, msg.Payload)
		g.send(c, meshMsg{ID: msg.ID, Op: "identity-ok", TTL: 1})
	case "verify-receipt":
		g.send(c, meshMsg{ID: msg.ID, Op: "verify-result", TTL: 1, Payload: msg.Payload})
	}
}

func (g *genesisNode) registryRaw() json.RawMessage {
	if b, err := os.ReadFile(filepath.Join(g.cfg.Data, "registry.json")); err == nil {
		return b
	}
	return embeddedRegistry
}

func (g *genesisNode) storePublic(key string, value []byte) {
	if key == ":" || len(value) == 0 || len(value) > 64*1024 {
		return
	}
	g.mu.Lock()
	g.store[key] = append([]byte{}, value...)
	g.mu.Unlock()
	g.persist()
}

func (g *genesisNode) deliver(from net.Conn, msg meshMsg) {
	g.mu.Lock()
	dst := g.users[msg.To]
	g.mu.Unlock()
	if dst != nil {
		g.send(dst, msg)
		return
	}
	if msg.TTL <= 1 {
		g.send(from, meshMsg{ID: newMsgID(), Op: "error", TTL: 1, Error: "peer not reachable", To: msg.From})
		return
	}
	msg.TTL--
	g.broadcast(msg, from)
}

func (g *genesisNode) broadcast(msg meshMsg, except net.Conn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	sent := map[net.Conn]bool{}
	if except != nil {
		sent[except] = true
	}
	for _, c := range g.peers {
		if c != nil && !sent[c] {
			sent[c] = true
			g.send(c, msg)
		}
	}
}

func (g *genesisNode) send(c net.Conn, msg meshMsg) {
	if c == nil {
		return
	}
	b, _ := json.Marshal(msg)
	g.sendMu.Lock()
	_ = c.SetWriteDeadline(time.Now().Add(4 * time.Second))
	_, _ = c.Write(append(b, '\n'))
	g.sendMu.Unlock()
}

func (g *genesisNode) dropConn(c net.Conn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for k, v := range g.users {
		if v == c {
			delete(g.users, k)
			delete(g.where, k)
		}
	}
	for k, v := range g.peers {
		if v == c {
			delete(g.peers, k)
		}
	}
	for slot, wait := range g.waits {
		if wait.Conn == c {
			delete(g.waits, slot)
		}
	}
	for id, d := range g.dials {
		if d == c {
			delete(g.dials, id)
		}
	}
	for _, table := range []bool{false, true} {
		ids := []string{}
		if table {
			for id := range g.transit {
				ids = append(ids, id)
			}
		} else {
			for id := range g.circuits {
				ids = append(ids, id)
			}
		}
		for _, id := range ids {
			if dst := g.detach(id, c); dst != nil {
				go g.send(dst, meshMsg{ID: newMsgID(), Op: "relay-close", TTL: 4, Payload: mustJSON(relayBody{Circuit: id})})
			}
		}
	}
}

// Caller holds g.mu. Only the two endpoints may tear down a route.
func (g *genesisNode) detach(id string, c net.Conn) net.Conn {
	var a, b net.Conn
	if x := g.circuits[id]; x != nil {
		a, b = x.Left, x.Right
	} else if t, ok := g.transit[id]; ok {
		a, b = t.Dialer, t.Via
	} else {
		return nil
	}
	if c != a && c != b {
		return nil
	}
	delete(g.circuits, id)
	delete(g.transit, id)
	if c == a {
		return b
	}
	return a
}

func (g *genesisNode) persist() {
	g.mu.Lock()
	defer g.mu.Unlock()
	b, _ := json.Marshal(g.store)
	_ = os.WriteFile(filepath.Join(g.cfg.Data, "store.json"), b, 0600)
	meta, _ := json.Marshal(g.storeAt)
	_ = os.WriteFile(filepath.Join(g.cfg.Data, "store-meta.json"), meta, 0600)
	lb, _ := json.Marshal(g.ledger.Log)
	_ = os.WriteFile(filepath.Join(g.cfg.Data, "ledger-replica.json"), lb, 0600)
}

func (g *genesisNode) load() {
	if b, err := os.ReadFile(filepath.Join(g.cfg.Data, "store.json")); err == nil {
		_ = json.Unmarshal(b, &g.store)
	}
	if b, err := os.ReadFile(filepath.Join(g.cfg.Data, "store-meta.json")); err == nil {
		_ = json.Unmarshal(b, &g.storeAt)
	}
	if b, err := os.ReadFile(filepath.Join(g.cfg.Data, "ledger-replica.json")); err == nil {
		var log []ledgerEntry
		if json.Unmarshal(b, &log) == nil {
			for _, e := range log {
				pub, err := hex.DecodeString(e.Signer)
				if err == nil {
					_ = g.ledger.apply(ed25519.PublicKey(pub), e)
				}
			}
		}
	}
}

func newMsgID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (g *genesisNode) snapshot() error {
	g.persist()
	src := filepath.Join(g.cfg.Data, "store.json")
	dst := filepath.Join(g.cfg.Data, "snapshot-store.json")
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
