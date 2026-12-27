// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/libp2p/go-libp2p/core/peer"
	"image"
	"image/png"
	"os"
	"strings"
	"sync"
	"time"
)

type Manifest struct {
	Type             string
	Size, Iterations int
	Credits          bool
}
type Shard struct {
	Manifest
	Job        string
	Y, Attempt int
}
type Event struct {
	Route, Relay                                string `json:",omitempty"`
	Type                                        string `json:",omitempty"`
	Detail                                      string `json:",omitempty"`
	At                                          int64
	Direction, Peer, Job, State, Engine, Digest string
	Y, Attempt                                  int
	MS                                          int64
}
type Plan struct {
	RequestID string      `json:"requestId,omitempty"`
	Request   *JobRequest `json:",omitempty"`
	Mode      string
	Targets   []string
	Resume    string
}
type Dispatch struct {
	Manifest
	Plan
}
type Job struct {
	Group string
	Plan
	Recovered int

	Manifest
	ID                   string
	Done, Total, Retries int
	Began                int64
}
type Task struct {
	ID     string
	Work   Shard
	result chan []byte
}

func (m Manifest) valid() bool {
	return m.Type == "mandelbrot-i32-v1" && m.Size >= 128 && m.Size <= 1024 && m.Size%32 == 0 && m.Iterations >= 32 && m.Iterations <= 1024
}
func validID(s string) bool {
	_, e := hex.DecodeString(s)
	return e == nil && len(s) == 32 && strings.ToLower(s) == s
}
func (w Shard) valid() bool {
	return (w.Manifest.valid() && w.Y >= 0 && w.Y < w.Size || w.Type != fractal && jobReady(w.Type) && w.Size == 0 && w.Iterations == 0 && w.Y == 0) && validID(w.Job) && w.Y%32 == 0 && w.Attempt > 0 && w.Attempt <= 100
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func render(ctx context.Context, w Shard, duty int) []byte {
	data := make([]byte, w.Size*32)
	start := time.Now()
	for j := 0; j < 32; j++ {
		if ctx.Err() != nil {
			return nil
		}
		cy := (w.Y+j)*12288/w.Size - 6144
		for i := 0; i < w.Size; i++ {
			cx := i*12288/w.Size - 8192
			x, y, k := 0, 0, 0
			for k < w.Iterations && x*x+y*y <= 67108864 {
				x, y = (x*x-y*y)/4096+cx, 2*x*y/4096+cy
				k++
			}
			data[j*w.Size+i] = byte(k%251 + 1)
		}
		if duty < 100 && time.Since(start) > time.Millisecond {
			d := time.Since(start) * time.Duration(100-duty) / time.Duration(duty)
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(d):
			}
			start = time.Now()
		}
	}
	return data
}
func (n *Node) persist() bool {
	b, _ := json.Marshal(n.saved)
	if write("ledger.json", b) != nil {
		n.halt("off", "disk")
		return false
	}
	return true
}
func (n *Node) event(e Event) bool {
	e.At = time.Now().UnixMilli()
	n.saved.History = append([]Event{e}, n.saved.History...)
	if len(n.saved.History) > 400 {
		n.saved.History = n.saved.History[:400]
	}
	return n.persist()
}
func receiptID(p string, w Shard) string { return fmt.Sprintf("%s:%s:%d", p, w.Job, w.Y) }
func (n *Node) receipt(p string, w Shard) bool {
	if !w.valid() || !w.Credits {
		return false
	}
	n.Lock()
	defer n.Unlock()
	k := receiptID(p, w)
	if _, ok := n.saved.Accepted[k]; ok && !n.saved.Accepted[k] {
		n.saved.Accepted[k] = true
		n.saved.Plus++
		n.event(Event{Direction: "credit", State: "credited", Job: w.Job, Peer: p, Y: w.Y, Attempt: w.Attempt})
	}
	return n.saved.Accepted[k] && n.reason != "disk"
}
func (n *Node) provide(p string, w Shard, want string) Message {
	return n.provideUnit(p, w, want, nil)
}
func (n *Node) provideUnit(p string, w Shard, want string, req *JobRequest) Message {
	if !w.valid() || !validRequest(w.Manifest, req) || req != nil && want != "cpu" {
		return Message{Error: "manifest"}
	}
	n.Lock()
	if want != "" && n.cfg.Engine != want || !n.allowed(p) || n.mode != "on" || n.active > 0 || n.ctx.Err() != nil {
		n.Unlock()
		return Message{Error: "unavailable"}
	}
	key := receiptID(p, w)
	sig := signature(w, req)
	for _, cached := range n.cache {
		if cached.key == key {
			engine := n.cfg.Engine
			n.Unlock()
			if cached.signature != sig || cached.result.Info.Engine != engine {
				return Message{Error: "conflicting replay"}
			}
			reply := cached.result
			reply.Work = &w
			return reply
		}
	}
	if r := n.risk(); r != "" {
		n.halt("paused", r)
		n.Unlock()
		return Message{Error: r}
	}
	cfg := n.cfg
	ms := (int64(cfg.Wh)*3600000 - n.saved.UsedMS) / int64(cfg.Watts)
	if ms > 15000 {
		ms = 15000
	}
	if ms < 50 {
		n.halt("paused", "energy")
		n.Unlock()
		return Message{Error: "energy"}
	}
	ctx, cancel := context.WithTimeout(n.ctx, time.Duration(ms)*time.Millisecond)
	if u := n.acl[p].Until; u > 0 {
		timer := time.AfterFunc(time.Until(time.Unix(u, 0)), cancel)
		defer timer.Stop()
	}
	n.owner = p
	n.began = time.Now().UnixMilli()
	n.active++
	n.cancel = cancel
	n.saved.UsedMS += ms * int64(cfg.Watts)
	n.event(Event{Direction: "in", State: "accepted", Peer: p, Job: w.Job, Y: w.Y, Engine: cfg.Engine, Attempt: w.Attempt})
	if !n.event(Event{Direction: "in", State: "running", Peer: p, Job: w.Job, Y: w.Y, Engine: cfg.Engine, Attempt: w.Attempt}) {
		n.active--
		n.owner = ""
		n.cancel = nil
		cancel()
		n.Unlock()
		return Message{Error: "ledger write failed"}
	}
	day := n.saved.Day
	epoch := n.epoch
	begin := time.Now()
	n.Unlock()
	var b []byte
	if cfg.Engine == "cpu" {
		b = compute(ctx, w, req, cfg.Duty)
	} else {
		t := &Task{random(16), w, make(chan []byte, 1)}
		n.Lock()
		if ctx.Err() == nil {
			n.pending = t
			n.gpu.job = "queued"
			select {
			case n.gpu.notify <- struct{}{}:
			default:
			}
		}
		n.Unlock()
		select {
		case b = <-t.result:
		case <-ctx.Done():
		}
		if cfg.Duty < 100 {
			select {
			case <-time.After(time.Since(begin) * time.Duration(100-cfg.Duty) / time.Duration(cfg.Duty)):
			case <-ctx.Done():
			}
		}
	}
	elapsed := time.Since(begin).Milliseconds() + 1
	n.Lock()
	defer n.Unlock()
	defer cancel()
	if gpuEngine(cfg.Engine) && epoch == n.epoch {
		if ctx.Err() != nil {
			n.gpuLog("tile-cancelled")
			n.gpu.job = "cancelled"
		} else {
			n.gpu.job = "sent"
		}
	}
	n.pending = nil
	n.owner = ""
	n.began = 0
	n.active--
	n.cancel = nil
	if day == n.saved.Day && elapsed < ms {
		n.saved.UsedMS -= (ms - elapsed) * int64(cfg.Watts)
	}
	e := Event{Direction: "in", Job: w.Job, Y: w.Y, Attempt: w.Attempt, Peer: p, Engine: cfg.Engine, MS: elapsed, State: "sent"}
	if ctx.Err() != nil || epoch != n.epoch || len(b) == 0 || req == nil && len(b) != w.Size*32 {
		e.State = "cancelled"
		n.event(e)
		return Message{Error: "cancelled"}
	}
	credit := cfg.Credits && w.Credits && len(n.saved.Accepted) < 50000
	if credit {
		k := receiptID(p, w)
		if _, exists := n.saved.Accepted[k]; !exists {
			n.saved.Accepted[k] = false
		}
	}
	e.Digest = digest(b)
	if !n.event(e) {
		return Message{Error: "ledger write failed"}
	}
	recordOfferedWork(key, 1)
	result := Message{Kind: "result", Info: &Info{Engine: cfg.Engine}, Credit: credit, Work: &w, Pixels: b, MS: elapsed}
	n.cache = append(n.cache, cachedUnit{key, sig, result})
	n.cacheSize += len(b)
	for len(n.cache) > 256 || n.cacheSize > 16<<20 {
		n.cacheSize -= len(n.cache[0].result.Pixels)
		n.cache[0] = cachedUnit{}
		n.cache = n.cache[1:]
	}
	return result
}
func (n *Node) submit(m Manifest) (string, error) {
	return n.schedule(m, Plan{})
}
func (n *Node) schedule(m Manifest, plan Plan) (string, error) {
	switch plan.Mode {
	case "", "remote", "cpu", "hybrid", "local", "webgpu", "webgl2":
	default:
		return "", fmt.Errorf("mode")
	}
	if len(plan.Targets) > 48 || plan.Resume != "" && !validID(plan.Resume) {
		return "", fmt.Errorf("plan")
	}
	for _, p := range plan.Targets {
		if id, e := peer.Decode(p); e != nil || id == n.h.ID() {
			return "", fmt.Errorf("ID")
		}
	}
	if plan.Request != nil && plan.Request.Chunks > 1 {
		return "", fmt.Errorf("submit whole job")
	}
	if !validRequest(m, plan.Request) || plan.Request != nil && (plan.Mode != "cpu" || len(plan.Targets) != 1) {
		return "", fmt.Errorf("manifest")
	}
	n.Lock()
	defer n.Unlock()
	if plan.RequestID != "" {
		if !validID(plan.RequestID) {
			return "", fmt.Errorf("requestId must be 32 lowercase hex digits")
		}
		if plan.Resume == "" {
			if raw := read(plan.RequestID + ".json"); raw != "" {
				var prior Job
				if json.Unmarshal([]byte(raw), &prior) != nil || prior.Group != n.tag || prior.ID != plan.RequestID || prior.Manifest != m || prior.Mode != plan.Mode || strings.Join(prior.Targets, ",") != strings.Join(plan.Targets, ",") || signature(Shard{}, prior.Request) != signature(Shard{}, plan.Request) {
					return "", fmt.Errorf("conflicting requestId")
				}
				return prior.ID, nil
			}
		}
	}
	if n.current != nil || n.ctx.Err() != nil || n.switching.Load() {
		return "", fmt.Errorf("busy")
	}
	ctx, c := context.WithCancel(n.ctx)
	n.outCancel = c
	n.paused = false
	j := &Job{Group: n.tag, Plan: plan, Manifest: m, ID: random(16), Total: m.Size / 32, Began: time.Now().UnixMilli()}
	if plan.RequestID != "" {
		j.ID = plan.RequestID
	}
	if plan.Request != nil {
		j.Total = 1
	}
	if plan.Resume != "" {
		var prior Job
		if json.Unmarshal([]byte(read(plan.Resume+".json")), &prior) != nil || prior.ID != plan.Resume || prior.Group != "" && prior.Group != n.tag || prior.Manifest != m || prior.Mode != plan.Mode || strings.Join(prior.Targets, ",") != strings.Join(plan.Targets, ",") || signature(Shard{}, prior.Request) != signature(Shard{}, plan.Request) {
			c()
			return "", denied
		}
		if _, err := n.output(plan.Resume); err == nil {
			c()
			return "", fmt.Errorf("already complete")
		}
		j.ID = plan.Resume
	}
	n.current = j
	b, _ := json.MarshalIndent(j, "", "  ")
	if e := write(j.ID+".json", b); e != nil {
		c()
		n.current = nil
		return "", e
	}
	if !n.event(Event{Type: m.Type, Direction: "job", State: "queued", Job: j.ID}) {
		n.current = nil
		c()
		return "", fmt.Errorf("ledger write failed")
	}
	go n.swarm(ctx, j)
	return j.ID, nil
}
func (n *Node) available() []string {
	var ids []string
	for _, i := range n.peers() {
		if i.Authorized && i.Mode == "on" {
			ids = append(ids, i.ID)
		}
	}
	return ids
}
func (n *Node) swarm(parent context.Context, j *Job) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Minute)
	defer cancel()
	var probes sync.WaitGroup
	for _, p := range n.h.Network().Peers() {
		if j.Mode == "local" {
			break
		}
		probes.Add(1)
		go func() { defer probes.Done(); n.probe(p) }()
	}
	probes.Wait()
	im := image.NewGray(image.Rect(0, 0, j.Size, j.Size))
	var wg sync.WaitGroup
	// Reserve each remote worker once per simultaneous batch.
	used := map[string]bool{}
	sem := make(chan struct{}, 8)
	scores := map[string]float64{}
	free := make(chan struct{}, 8)
	checkpoint := map[int][]byte{}
	if j.Resume != "" {
		var prior Job
		if json.Unmarshal([]byte(read(j.Resume+".json")), &prior) == nil && prior.Manifest == j.Manifest {
			json.Unmarshal([]byte(read(j.Resume+".partial")), &checkpoint)
		}
	}
	if checkpoint == nil {
		checkpoint = map[int][]byte{}
	}

	for y := 0; y < j.Total*32; y += 32 {
		if ctx.Err() != nil {
			break
		}
		n.Lock()
		v, ok := checkpoint[y]
		n.Unlock()
		if ok && len(v) > 0 && bytes.Equal(v, compute(ctx, Shard{Manifest: j.Manifest, Y: y}, j.Request, 100)) {
			copy(im.Pix[y*j.Size:], v)
			n.Lock()
			j.Done++
			j.Recovered++
			n.Unlock()
			continue
		}
		sem <- struct{}{}
		wg.Add(1)
		go func(y int) {
			defer wg.Done()
			defer func() {
				<-sem
				select {
				case free <- struct{}{}:
				default:
				}
			}()
			attempt := 0
			until := time.Now().Add(35 * time.Second)
			last := ""
			for ctx.Err() == nil && attempt < 100 && time.Now().Before(until) {
				ids := []string{}
				if j.Mode != "local" {
					for _, i := range n.peers() {
						if !i.Authorized || i.Mode != "on" || ((j.Mode == "cpu" || gpuEngine(j.Mode)) && i.Engine != j.Mode) {
							continue
						}
						permitted := len(j.Targets) == 0
						for _, id := range j.Targets {
							if i.ID == id {
								permitted = true
							}
						}
						if permitted {
							ids = append(ids, i.ID)
						}
					}
				}
				if j.Mode == "local" || j.Mode == "hybrid" {
					ids = append(ids, "local")
				}
				p := ""
				n.Lock()
				if n.paused {
					until = time.Now().Add(35 * time.Second)
				} else {
					best := 1e16
					for _, candidate := range ids {
						if used[candidate] {
							continue
						}
						score := scores[candidate]
						if candidate == last {
							score += 1e9
						}
						if score < best {
							best = score
							p = candidate
						}
					}
					if p != "" {
						used[p] = true
					}
				}
				n.Unlock()
				if p == "" {
					select {
					case <-free:
					case <-time.After(80 * time.Millisecond):
					case <-ctx.Done():
					}
					continue
				}
				attempt++
				w := Shard{j.Manifest, j.ID, y, attempt}
				id, _ := peer.Decode(p)
				start := time.Now()
				var r Message
				var e error
				if p == "local" {
					r = Message{Kind: "result", Work: &w, Pixels: render(ctx, w, 100)}
				} else {
					q := Message{Kind: "render", Work: &w, Request: j.Request}
					if gpuEngine(j.Mode) || j.Mode == "cpu" {
						q.Info = &Info{Engine: j.Mode}
					}
					r, e = n.exchange(ctx, id, q)
					if q.Info != nil && ((r.Info != nil && r.Info.Engine != j.Mode) || (gpuEngine(j.Mode) && r.Info == nil)) {
						e = fmt.Errorf("backend mismatch")
					}
				}
				ok := e == nil && r.Kind == "result" && r.Work != nil && *r.Work == w && len(r.Pixels) > 0 && bytes.Equal(compute(ctx, w, j.Request, 100), r.Pixels)
				n.Lock()
				delete(used, p)
				ev := Event{Route: r.route, Relay: r.relay, Direction: "out", Job: j.ID, Peer: p, Y: y, Attempt: attempt, MS: time.Since(start).Milliseconds(), Engine: n.infos[p].Engine}
				if p == "local" {
					ev.Engine = "cpu"
				} else if r.Info != nil && (gpuEngine(r.Info.Engine) || r.Info.Engine == "cpu") {
					ev.Engine = r.Info.Engine
				}
				ms := float64(ev.MS + 1)
				if !ok {
					ms += 1000
				}
				scores[p] = 0.7*scores[p] + 0.3*ms
				if ok && ctx.Err() == nil {
					copy(im.Pix[y*j.Size:], r.Pixels)
					j.Done++
					ev.State = "verified"
					ev.Digest = digest(r.Pixels)
					k := fmt.Sprintf("%s:%d", j.ID, w.Y)
					item := settlement{p, w, n.tag}
					credit := j.Credits && r.Credit && p != "local" && !n.saved.Debited[k]
					if credit {
						n.saved.Minus++
						n.saved.Debited[k] = true
						n.saved.Outbox[k] = item
					}
					if !n.event(ev) {
						j.Done--
						n.Unlock()
						cancel()
						return
					}
					checkpoint[y] = r.Pixels
					{
						data, _ := json.Marshal(checkpoint)
						if write(j.ID+".partial", data) != nil {
							n.reason = "checkpoint disk"
							j.Done--
							n.Unlock()
							cancel()
							return
						}
					}
					n.Unlock()
					if p != "local" {
						recordMeterEvent(meterEvent{Class: "Verified", Type: j.Type, Units: 1, Backend: ev.Engine, Chunk: k})
					}
					if credit {
						n.deliverReceipt(k, item)
					}
					return
				}
				j.Retries++
				ev.State = "retry"
				ev.Detail = "verification failed"
				if e != nil {
					ev.Detail = e.Error()
				}
				n.event(ev)
				n.Unlock()
				last = p
				if e != nil {
					go n.probe(id)
				}
				time.Sleep(250 * time.Millisecond)
			}
			cancel()
		}(y)
	}
	wg.Wait()
	n.Lock()
	defer n.Unlock()
	ev := Event{Type: j.Type, Direction: "job", Job: j.ID, State: "failed", MS: time.Now().UnixMilli() - j.Began}
	if len(j.Targets) == 1 && j.Mode != "hybrid" && j.Mode != "local" {
		ev.Peer = j.Targets[0]
	} else if j.Mode == "local" {
		ev.Peer = "local"
	}
	if parent.Err() != nil {
		ev.State = "cancelled"
	} else if j.Done == j.Total {
		var buf bytes.Buffer
		outputOK := true
		if j.Request != nil {
			buf.Write(checkpoint[0])
		} else {
			outputOK = png.Encode(&buf, im) == nil
		}
		if outputOK && write(outputName(j.ID, j.Type), buf.Bytes()) == nil {
			os.Remove(file(j.ID + ".partial"))
			ev.State = "complete"
			ev.Digest = digest(buf.Bytes())
		}
	}
	if !n.event(ev) {
		ev.State = "ledger-failed"
		n.saved.History[0].State = ev.State
	}
	a6.mu.Lock()
	a6.jobs = append(a6.jobs, map[string]any{"id": j.ID, "type": j.Type, "digest": ev.Digest, "verified": ev.State == "complete", "state": ev.State, "chunks": j.Done})
	a6.mu.Unlock()
	n.outCancel()
	n.current = nil
	n.outCancel = nil
	n.paused = false
}
func (n *Node) output(id string) ([]byte, error) {
	if !validID(id) {
		return nil, fmt.Errorf("id")
	}
	b, err := os.ReadFile(file(id + ".png"))
	if os.IsNotExist(err) {
		return os.ReadFile(file(id + ".result"))
	}
	return b, err
}
func outputName(id, kind string) string {
	if kind == fractal {
		return id + ".png"
	}
	return id + ".result"
}
