// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	ma "github.com/multiformats/go-multiaddr"
	"grgpu/infra"
)

type relayWait struct {
	Slot    string
	Peer    string
	Conn    net.Conn
	Expires time.Time
}

type relayCircuit struct {
	ID    string
	Left  net.Conn
	Right net.Conn
	From  string
	To    string
}

type relayTransit struct {
	Dialer net.Conn
	Via    net.Conn
}

type relayBody struct {
	Slot    string `json:"slot"`
	Circuit string `json:"circuit,omitempty"`
	Data    string `json:"data,omitempty"`
	Peer    string `json:"peer,omitempty"`
}

type relayPipe struct {
	mu   sync.Mutex
	conn net.Conn
	buf  [][]byte
	out  chan []byte
	done chan struct{}
	once sync.Once
}

var relayBytesIn, relayBytesOut atomicInt

type atomicInt = atomic.Int64

var relayClient = struct {
	sync.Mutex
	waits    map[string]relayClientWait
	circuits map[string]*relayPipe
	ids      map[string]string
	pending  map[string]chan meshMsg
}{ids: map[string]string{}, waits: map[string]relayClientWait{}, circuits: map[string]*relayPipe{}, pending: map[string]chan meshMsg{}}

type relayClientWait struct {
	host   host.Host
	secret string
	peer   string
}

func liveUsers(users map[string]net.Conn) int {
	n := 0
	for _, c := range users {
		if c != nil {
			n++
		}
	}
	return n
}

func livePeers(peers map[string]net.Conn) int {
	seen := map[net.Conn]bool{}
	for _, c := range peers {
		if c != nil {
			seen[c] = true
		}
	}
	return len(seen)
}

func (g *genesisNode) handleRelay(c net.Conn, msg meshMsg) {
	var body relayBody
	_ = json.Unmarshal(msg.Payload, &body)
	switch msg.Op {
	case "relay-wait":
		if body.Slot == "" || body.Peer == "" {
			return
		}
		g.mu.Lock()
		g.waits[body.Slot] = relayWait{Slot: body.Slot, Peer: body.Peer, Conn: c, Expires: time.Now().Add(15 * time.Minute)}
		g.mu.Unlock()
		diag("invitation-registration", "slot accepted")
		g.writeLog("relay wait accepted")
		g.send(c, meshMsg{ID: msg.ID, Op: "relay-open", TTL: 1, Payload: mustJSON(map[string]string{"slot": body.Slot, "state": "waiting"})})
	case "relay-dial":
		if body.Slot == "" {
			return
		}
		g.mu.Lock()
		wait, ok := g.waits[body.Slot]
		if ok && time.Now().After(wait.Expires) {
			delete(g.waits, body.Slot)
			ok = false
		}
		g.mu.Unlock()
		if !ok {
			if msg.TTL > 1 {
				msg.TTL--
				g.mu.Lock()
				g.dials[msg.ID] = c
				time.AfterFunc(12*time.Second, func() { g.mu.Lock(); delete(g.dials, msg.ID); g.mu.Unlock() })
				g.mu.Unlock()
				diag("cross-genesis-routing", "relay dial forwarded")
				g.broadcast(msg, c)
				return
			}
			g.writeLog("relay slot not found")
			g.send(c, meshMsg{ID: msg.ID, Op: "error", TTL: 1, Error: "relay slot not found"})
			return
		}
		circuit := newMsgID()
		g.mu.Lock()
		g.circuits[circuit] = &relayCircuit{ID: circuit, Left: wait.Conn, Right: c, From: wait.Peer, To: body.Peer}
		// Reservations remain reusable. Invitation redemption is single-use at the host.
		g.mu.Unlock()
		open, _ := json.Marshal(map[string]string{"slot": body.Slot, "circuit": circuit, "state": "open", "peer": body.Peer})
		g.send(wait.Conn, meshMsg{ID: newMsgID(), Op: "relay-open", TTL: 1, Payload: open})
		g.send(c, meshMsg{ID: msg.ID, Op: "relay-open", TTL: 1, Payload: open})
		g.writeLog("relay circuit opened")
	case "relay-data":
		if body.Circuit == "" || body.Data == "" {
			return
		}
		g.mu.Lock()
		circuit := g.circuits[body.Circuit]
		g.mu.Unlock()
		if circuit == nil {
			g.mu.Lock()
			hop := g.transit[body.Circuit]
			g.mu.Unlock()
			if hop.Dialer != nil && (c == hop.Dialer || c == hop.Via) {
				dst := hop.Via
				if c == hop.Via {
					dst = hop.Dialer
				}
				g.send(dst, msg)
				return
			}
			return
		}
		if c != circuit.Left && c != circuit.Right {
			return
		}
		dst := circuit.Right
		if c == circuit.Right {
			dst = circuit.Left
		}
		if dst == c {
			return
		}
		g.send(dst, msg)
	case "relay-close":
		g.mu.Lock()
		dst := g.detach(body.Circuit, c)
		g.mu.Unlock()
		if dst != nil {
			g.send(dst, msg)
		}
	case "relay-open":
		var open relayBody
		if json.Unmarshal(msg.Payload, &open) != nil || open.Circuit == "" || open.Slot == "" {
			return
		}
		g.mu.Lock()
		dialer := g.dials[msg.ID]
		if dialer != nil {
			g.transit[open.Circuit] = relayTransit{Dialer: dialer, Via: c}
			delete(g.dials, msg.ID)
		}
		g.mu.Unlock()
		if dialer != nil {
			g.send(dialer, msg)
		}
	}
}

func mustJSON(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func meshWrite(msg meshMsg) error {
	a6.mu.Lock()
	c := a6.mesh
	a6.mu.Unlock()
	if c == nil {
		return fmt.Errorf("no genesis relay connected")
	}
	raw, _ := json.Marshal(msg)
	a6.mu.Lock()
	same := a6.mesh == c
	a6.mu.Unlock()
	if !same {
		return fmt.Errorf("genesis relay changed")
	}
	a6.writeMu.Lock()
	defer a6.writeMu.Unlock()
	_ = c.SetWriteDeadline(time.Now().Add(4 * time.Second))
	_, err := c.Write(append(raw, '\n'))
	return err
}

func (n *Node) genesisReserve(ctx context.Context, h host.Host, secret string) {
	if h == nil || secret == "" {
		return
	}
	slot := infra.Slot(secret, h.ID().String())
	relayClient.Lock()
	relayClient.waits[slot] = relayClientWait{host: h, secret: secret, peer: h.ID().String()}
	relayClient.Unlock()
	go func() {
		defer func() {
			relayClient.Lock()
			if relayClient.waits[slot].host == h {
				delete(relayClient.waits, slot)
			}
			relayClient.Unlock()
		}()
		var registered net.Conn
		var renewed time.Time
		for ctx.Err() == nil {
			a6.mu.Lock()
			conn := a6.mesh
			a6.mu.Unlock()
			if conn != nil && (registered != conn || time.Since(renewed) > 12*time.Second) {
				if err := meshWrite(meshMsg{ID: newMsgID(), Op: "relay-wait", TTL: 4, From: h.ID().String(), Protocol: protocolVersion, Payload: mustJSON(relayBody{Slot: slot, Peer: h.ID().String()})}); err != nil {
					diag("invitation-registration", "genesis relay not connected")
					registered = nil
				} else {
					registered = conn
					renewed = time.Now()
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(250 * time.Millisecond):
			}
		}
	}()
}

func (n *Node) genesisVia(ctx context.Context, h host.Host, id peer.ID, secret string) error {
	slot := infra.Slot(secret, id.String())
	ch := make(chan meshMsg, 1)
	relayClient.Lock()
	if relayClient.pending[slot] != nil {
		relayClient.Unlock()
		return fmt.Errorf("dial in progress")
	}
	requestID := newMsgID()
	relayClient.ids[requestID] = slot
	relayClient.pending[slot] = ch
	relayClient.Unlock()
	defer func() {
		relayClient.Lock()
		delete(relayClient.ids, requestID)
		delete(relayClient.pending, slot)
		relayClient.Unlock()
	}()
	diag("invitation-lookup", "looking up issuer on genesis relay")
	if !waitMesh(ctx) {
		diag("genesis-relay", "no genesis connection")
		return fmt.Errorf("no genesis relay connected")
	}
	if err := meshWrite(meshMsg{ID: requestID, Op: "relay-dial", TTL: 6, From: h.ID().String(), Protocol: protocolVersion, Payload: mustJSON(relayBody{Slot: slot, Peer: h.ID().String()})}); err != nil {
		diag("genesis-relay", "dial was not sent")
		return err
	}
	var opened meshMsg
	select {
	case <-ctx.Done():
		return ctx.Err()
	case opened = <-ch:
	case <-time.After(2500 * time.Millisecond):
		diag("genesis-relay", "dial timed out")
		return fmt.Errorf("genesis relay timeout")
	}
	if opened.Op == "error" || opened.Error != "" {
		return fmt.Errorf("%s", opened.Error)
	}
	var body relayBody
	if json.Unmarshal(opened.Payload, &body) != nil || body.Circuit == "" || body.Slot != slot {
		return fmt.Errorf("genesis relay did not open")
	}
	return n.bridgeRelay(ctx, h, id, body.Circuit)
}

func waitMesh(ctx context.Context) bool {
	if *cpuOnly && len(manualGenesis()) == 0 {
		a6.mu.Lock()
		ok := a6.mesh != nil
		a6.mu.Unlock()
		return ok
	}
	for ctx.Err() == nil {
		a6.mu.Lock()
		ok := a6.mesh != nil
		a6.mu.Unlock()
		if ok {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false
}

func circuitPipe(circuit string) *relayPipe {
	relayClient.Lock()
	defer relayClient.Unlock()
	pipe := relayClient.circuits[circuit]
	if pipe == nil {
		pipe = &relayPipe{out: make(chan []byte, 64), done: make(chan struct{})}
		relayClient.circuits[circuit] = pipe
		go pipe.drain()
	}
	return pipe
}

func (p *relayPipe) stop() {
	p.once.Do(func() {
		close(p.done)
		p.mu.Lock()
		c := p.conn
		p.mu.Unlock()
		if c != nil {
			c.Close()
		}
	})
}
func closeRelayPipes() {
	relayClient.Lock()
	defer relayClient.Unlock()
	for key, p := range relayClient.circuits {
		delete(relayClient.circuits, key)
		p.stop()
	}
	for _, ch := range relayClient.pending {
		select {
		case ch <- meshMsg{Op: "error", Error: "relay disconnected"}:
		default:
		}
	}
}
func (p *relayPipe) drain() {
	for {
		select {
		case <-p.done:
			return
		case raw := <-p.out:
			p.mu.Lock()
			c := p.conn
			p.mu.Unlock()
			if c != nil {
				_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if _, e := c.Write(raw); e != nil {
					p.stop()
					return
				}
			}
		}
	}
}
func (p *relayPipe) push(raw []byte) {
	p.mu.Lock()
	if p.conn == nil && len(p.buf) < 64 {
		p.buf = append(p.buf, raw)
		p.mu.Unlock()
		return
	}
	if p.conn != nil {
		select {
		case p.out <- raw:
			p.mu.Unlock()
			return
		default:
		}
	}
	p.mu.Unlock()
	p.stop()
}
func (p *relayPipe) attach(c net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	select {
	case <-p.done:
		c.Close()
		return
	default:
	}
	p.conn = c
	for _, b := range p.buf {
		p.out <- b
	}
	p.buf = nil
}

func pumpCircuit(circuit string, local net.Conn) {
	defer func() {
		local.Close()
		relayClient.Lock()
		p := relayClient.circuits[circuit]
		delete(relayClient.circuits, circuit)
		relayClient.Unlock()
		if p != nil {
			p.stop()
		}
	}()
	buf := make([]byte, 16*1024)
	for {
		nread, err := local.Read(buf)
		if nread > 0 {
			relayBytesOut.Add(int64(nread))
			if e := meshWrite(meshMsg{ID: newMsgID(), Op: "relay-data", TTL: 6, Payload: mustJSON(relayBody{Circuit: circuit, Data: base64.StdEncoding.EncodeToString(buf[:nread])})}); e != nil {
				return
			}
		}
		if err != nil {
			_ = meshWrite(meshMsg{ID: newMsgID(), Op: "relay-close", TTL: 4, Payload: mustJSON(relayBody{Circuit: circuit})})
			return
		}
	}
}

func (n *Node) bridgeRelay(ctx context.Context, h host.Host, id peer.ID, circuit string) error {
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	n.tunnels.Store(port, true)

	pipe := circuitPipe(circuit)
	go func() {
		defer ln.Close()
		defer n.tunnels.Delete(port)
		_ = ln.SetDeadline(time.Now().Add(8 * time.Second))
		local, err := ln.Accept()
		if err != nil {
			return
		}
		pipe.attach(local)
		pumpCircuit(circuit, local)
	}()
	info, _ := peer.AddrInfoFromString(fmt.Sprintf("/ip4/127.0.0.1/tcp/%d/p2p/%s", port, id))
	sub, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	err = h.Connect(sub, *info)
	if err == nil {
		n.guard.Lock()
		n.route = "genesis-relay"
		n.guard.Unlock()
		diag("genesis-relay", "libp2p session opened through genesis")
	}
	return err
}

func (n *Node) onRelayMessage(msg meshMsg) bool {
	switch msg.Op {
	case "relay-open":
		var body relayBody
		if json.Unmarshal(msg.Payload, &body) != nil {
			return true
		}
		if body.StateWait() {
			return true
		}
		relayClient.Lock()
		ch := relayClient.pending[relayClient.ids[msg.ID]]
		wait, waiting := relayClient.waits[body.Slot]
		relayClient.Unlock()
		if ch != nil {
			circuitPipe(body.Circuit)
			select {
			case ch <- msg:
			default:
			}
			return true
		}
		if waiting && body.Circuit != "" {
			// Re-register after use for compatibility with one-shot alpha.6b slots.
			go meshWrite(meshMsg{ID: newMsgID(), Op: "relay-wait", TTL: 4, From: wait.peer, Protocol: protocolVersion, Payload: mustJSON(relayBody{Slot: body.Slot, Peer: wait.peer})})
			circuitPipe(body.Circuit)
			go n.acceptRelay(wait, body.Circuit)
		}
		return true
	case "relay-data":
		var body relayBody
		if json.Unmarshal(msg.Payload, &body) != nil {
			return true
		}
		raw, err := base64.StdEncoding.DecodeString(body.Data)
		if err != nil {
			return true
		}
		relayBytesIn.Add(int64(len(raw)))
		relayClient.Lock()
		pipe := relayClient.circuits[body.Circuit]
		relayClient.Unlock()
		if pipe != nil {
			pipe.push(raw)
		}
		return true
	case "relay-close":
		var body relayBody
		_ = json.Unmarshal(msg.Payload, &body)
		relayClient.Lock()
		pipe := relayClient.circuits[body.Circuit]
		delete(relayClient.circuits, body.Circuit)
		relayClient.Unlock()
		if pipe != nil {
			pipe.stop()
		}
		return true
	case "error":
		relayClient.Lock()
		ch := relayClient.pending[relayClient.ids[msg.ID]]
		relayClient.Unlock()
		if ch != nil {
			select {
			case ch <- msg:
			default:
			}
			return true
		}
		return false
	}
	return false
}

func (b relayBody) StateWait() bool {
	return b.Circuit == ""
}

func (n *Node) acceptRelay(wait relayClientWait, circuit string) {
	var addr string
	for _, a := range wait.host.Addrs() {
		if usable(a) {
			port, _ := a.ValueForProtocol(ma.P_TCP)
			addr = "127.0.0.1:" + port
			break
		}
	}
	if addr == "" {
		return
	}
	local, err := net.DialTimeout("tcp4", addr, 2*time.Second)
	if err != nil {
		diag("genesis-relay", "local pair listener unavailable")
		return
	}
	port := local.LocalAddr().(*net.TCPAddr).Port
	if n != nil {
		n.tunnels.Store(port, true)
	}
	circuitPipe(circuit).attach(local)
	go func() {
		pumpCircuit(circuit, local)
		if n != nil {
			n.tunnels.Delete(port)
		}
	}()
	diag("genesis-relay", "incoming circuit attached")
}

func (n *Node) genesisSwarmLoop() {
	if n.h == nil || n.group == "" {
		return
	}
	n.genesisReserve(n.ctx, n.h, n.group)
	// Prefer the side holding the issuer address. The other end can
	// reconnect independently if that address record is unavailable.
	began := time.Now()
	var dialing sync.Map
	var failures sync.Map
	var alternate sync.Once
	slots := make(chan struct{}, 4)
	var workers sync.WaitGroup
	defer workers.Wait()
	for n.ctx.Err() == nil {
		for p, primary := range n.relayTargets() {
			if (!primary && time.Since(began) < 3*time.Second) || len(n.h.Network().ConnsToPeer(p)) > 0 {
				continue
			}
			if _, busy := dialing.LoadOrStore(p, true); busy {
				continue
			}
			select {
			case slots <- struct{}{}:
			default:
				dialing.Delete(p)
				continue
			}
			workers.Go(func() {
				defer dialing.Delete(p)
				defer func() { <-slots }()
				ctx, cancel := context.WithTimeout(n.ctx, 10*time.Second)
				defer cancel()
				if n.genesisVia(ctx, n.h, p, n.group) == nil {
					failures.Delete(p)
					n.probe(p)
					return
				}
				if n.ctx.Err() != nil {
					return
				}
				count, _ := failures.Load(p)
				tries, _ := count.(int)
				failures.Store(p, tries+1)
				if tries == 1 {
					n.Lock()
					pairing := n.pair != nil || n.switching.Load()
					n.Unlock()
					if !pairing && len(n.h.Network().Peers()) == 0 {
						alternate.Do(func() {
							retry, stop := context.WithTimeout(n.ctx, 3*time.Second)
							defer stop()
							n.tryAlternateRelay(retry)
						})
					}
				}
				select {
				case <-n.ctx.Done():
				case <-time.After(time.Duration(min(tries, 5)) * time.Second):
				}
			})
		}
		select {
		case <-n.ctx.Done():
			return
		case <-time.After(750 * time.Millisecond):
		}
	}
}

var diagMu sync.Mutex

func diag(event, detail string) {
	diagMu.Lock()
	defer diagMu.Unlock()
	if dir == nil || *dir == "" {
		return
	}
	line, _ := json.Marshal(map[string]any{"at": time.Now().Unix(), "event": event, "detail": detail})
	prev := read("infra-diag.log")
	if len(prev) > 256*1024 {
		_ = write("infra-diag.log.1", []byte(prev[len(prev)/2:]))
		prev = ""
	}
	_ = write("infra-diag.log", append([]byte(prev), append(line, '\n')...))
}

func recentDiag() []string {
	raw := read("infra-diag.log")
	if raw == "" {
		return nil
	}
	lines := splitLines(raw)
	if len(lines) > 40 {
		lines = lines[len(lines)-40:]
	}
	return lines
}

func splitLines(raw string) []string {
	var out []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\n' {
			if i > start {
				out = append(out, raw[start:i])
			}
			start = i + 1
		}
	}
	return out
}

// Older relays may not forward a dial across Genesis nodes. Try at most one
// other configured endpoint during pairing. Do not disturb ongoing work.
func (n *Node) tryAlternateRelay(ctx context.Context) {
	n.Lock()
	busy := n.active != 0 || n.current != nil
	n.Unlock()
	if busy || len(n.h.Network().Peers()) > 0 {
		return
	}
	a6.mu.Lock()
	active := a6.meshRelay
	conn := a6.mesh
	var next string
	if conn != nil {
		for _, addr := range a6.genesis {
			if addr != active && permittedAddress(addr) && (a6.pins[active] == "" || a6.pins[active] != a6.pins[addr]) {
				next = addr
				break
			}
		}
	}
	if next != "" {
		a6.prefer = next
	}
	a6.mu.Unlock()
	if next == "" {
		return
	}
	diag("pairing", "retrying on alternate configured Genesis")
	conn.Close()
	for ctx.Err() == nil {
		a6.mu.Lock()
		ready := a6.mesh != nil && a6.mesh != conn
		a6.mu.Unlock()
		if ready {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
}
