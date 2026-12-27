// SPDX-License-Identifier: AGPL-3.0-only
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/libp2p/go-libp2p/core/peer"
	"time"
)

const fractal = "mandelbrot-i32-v1"

type remoteRequest struct {
	RequestID string     `json:"requestId"`
	To        string     `json:"to"`
	Job       JobRequest `json:"job"`
	Credits   bool       `json:"credits"`
}
type settlement struct {
	Peer  string
	Work  Shard
	Group string
}
type cachedUnit struct {
	key, signature string
	result         Message
}

// The simple API waits for the exact same verified output as /dispatch.
// The input ID never comes from a Genesis directory or caller-supplied receipt.
func (n *Node) remote(v remoteRequest) (any, error) {
	id, err := peer.Decode(v.To)
	if err != nil || id == n.h.ID() || id.String() != v.To {
		return nil, denied
	}
	// Only capability reads may be retried here. Never send an assignment
	// twice, change its target, or retry a negative permission response.
	if err := n.confirmTarget(id); err != nil {
		return nil, err
	}
	req := v.Job
	m := Manifest{Type: req.Type, Credits: v.Credits}
	plan := Plan{RequestID: v.RequestID, Mode: "cpu", Targets: []string{v.To}}
	if req.Type != fractal {
		if req.Chunks > 64 || req.Chunks < 0 || req.Chunk != 0 {
			return nil, fmt.Errorf("invalid job partition")
		}
		req.Chunks = 1

	}
	if req.Type == fractal {
		m.Size = req.Width
		m.Iterations = req.Height
	} else {
		plan.Request = &req
	}
	jid, err := n.schedule(m, plan)
	if err != nil {
		return nil, err
	}
	tick := time.NewTicker(60 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return nil, fmt.Errorf("interrupted %s", jid)
		case <-tick.C:
		}
		n.Lock()
		running := n.current != nil && n.current.ID == jid
		var final Event
		if !running {
			for _, e := range n.saved.History {
				if e.Job == jid && e.Direction == "job" {
					final = e
					break
				}
			}
		}
		n.Unlock()
		if running {
			continue
		}
		if final.State != "complete" || final.Peer != v.To {
			return nil, fmt.Errorf("job %s incomplete: %s", jid, final.State)
		}
		data, err := n.output(jid)
		if err != nil || digest(data) != final.Digest {
			return nil, fmt.Errorf("stored result mismatch %s", jid)
		}
		units := int64(1)
		if m.Type == fractal {
			units = int64(m.Size / 32)
		}
		return map[string]any{"jobId": jid, "provider": v.To, "verified": true, "type": req.Type, "output": data, "digest": final.Digest, "units": units, "tiles": units}, nil
	}
}

func validRequest(m Manifest, r *JobRequest) bool {
	if m.Type == fractal {
		return r == nil && m.valid()
	}
	return r != nil && m.Type == r.Type && jobReady(r.Type) && m.Size == 0 && m.Iterations == 0 && r.Chunk == 0 && r.Chunks >= 0 && r.Chunks <= 64 && len(r.Input) <= 5<<20
}
func compute(ctx context.Context, w Shard, r *JobRequest, duty int) []byte {
	if ctx.Err() != nil {
		return nil
	}
	if r == nil {
		return render(ctx, w, duty)
	}
	begin := time.Now()
	result, err := executeJob(*r)
	if err != nil || len(result.Output) > 6<<20 {
		return nil
	}
	if duty > 0 && duty < 100 {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(time.Since(begin) * time.Duration(100-duty) / time.Duration(duty)):
		}
	}
	return result.Output
}
func signature(w Shard, req *JobRequest) string {
	w.Attempt = 1
	b, _ := json.Marshal(struct {
		W Shard
		R *JobRequest
	}{w, req})
	return digest(b)
}

// One outstanding transfer per tile. The provider persists Accepted before
// replying. An interrupted acknowledgement can be replayed without recharging.
func (n *Node) deliverReceipt(key string, item settlement) {
	if item.Group != n.tag {
		return
	}
	id, e := peer.Decode(item.Peer)
	if e != nil {
		return
	}
	if len(n.h.Network().ConnsToPeer(id)) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(n.ctx, 2*time.Second)
	defer cancel()
	if _, e = n.exchange(ctx, id, Message{Kind: "receipt", Work: &item.Work}); e != nil {
		return
	}
	n.Lock()
	defer n.Unlock()
	if _, ok := n.saved.Outbox[key]; ok {
		delete(n.saved.Outbox, key)
		n.persist()
	}
}
func (n *Node) retryReceipts() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
		}
		n.Lock()
		pending := map[string]settlement{}
		for k, v := range n.saved.Outbox {
			if v.Group == n.tag {
				pending[k] = v
			}
		}
		n.Unlock()
		for k, v := range pending {
			if n.ctx.Err() != nil {
				return
			}
			n.deliverReceipt(k, v)
		}
	}
}
