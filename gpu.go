// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · see AUTHORS.md
package main

import (
	"context"
	"fmt"
	"time"
)

// Local API only. No worker identifiers or browser details are broadcast to peers.
type gpuRequest struct {
	Lease, Engine, Adapter, Code, ID string
	Policy                           Policy
	Resume, AllowUnverified          bool
	Revision                         int
	Pixels                           []byte
}
type gpuEvent struct {
	At                                 time.Time
	Code, Engine, Adapter, Worker, Job string
	HeartbeatMS                        int64
}
type gpuState struct {
	lease, adapter, job string
	notify              chan struct{}
	events              []gpuEvent
}

func gpuEngine(s string) bool { return s == "webgpu" || s == "webgl2" }
func (n *Node) gpuSnapshot(code string) gpuEvent {
	age := int64(-1)
	if !n.lastGPU.IsZero() {
		age = time.Since(n.lastGPU).Milliseconds()
	}
	worker := "inactive"
	if n.gpu.lease != "" {
		worker = "running"
		if age > 4000 {
			worker = "stale"
		}
	}
	return gpuEvent{time.Now().UTC(), code, n.cfg.Engine, n.gpu.adapter, worker, n.gpu.job, age}
}
func (n *Node) gpuLog(code string) {
	n.gpu.events = append(n.gpu.events, n.gpuSnapshot(code))
	if len(n.gpu.events) > 24 {
		n.gpu.events = n.gpu.events[1:]
	}
}
func (n *Node) gpuAPI(ctx context.Context, op string, v gpuRequest) (any, error) {
	n.Lock()
	defer n.Unlock()
	if op == "gpu-open" {
		if !validID(v.Lease) || !gpuEngine(v.Engine) || v.Revision != n.epoch || n.active != 0 {
			return nil, denied
		}
		if v.Adapter != "hardware-reported" && v.Adapter != "name-reported" && !(v.AllowUnverified && (v.Adapter == "software" || v.Adapter == "unconfirmed")) {
			return nil, denied
		}
		action := "start"
		if v.Resume {
			if n.mode != "paused" || n.cfg.Engine != v.Engine {
				return nil, denied
			}
			action = "resume"
		} else if n.mode != "off" || !v.Policy.valid() || v.Policy.Engine != v.Engine {
			return nil, denied
		}
		n.epoch++
		n.gpu.lease = v.Lease
		n.gpu.adapter = v.Adapter
		n.gpu.job = "idle"
		n.gpu.notify = make(chan struct{}, 1)
		n.lastGPU = time.Now()
		if e := n.controlLocked(action, v.Policy); e != nil {
			return nil, e
		}
		n.gpuLog("ready")
		return true, nil
	}
	if v.Lease == "" || n.gpu.lease != v.Lease || n.mode != "on" {
		return nil, denied
	}
	if op == "gpu-error" {
		switch v.Code {
		case "device-lost", "context-lost", "worker-crash", "tile-error", "readback", "local-api", "device-error", "worker-timeout":
			n.halt("paused", v.Code)
			return true, nil
		default:
			return nil, denied
		}
	}
	if r := n.risk(); r != "" {
		n.halt("paused", r)
		return nil, fmt.Errorf("%s", r)
	}
	n.lastGPU = time.Now()
	if op == "gpu-result" {
		t := n.pending
		if t == nil || t.ID != v.ID {
			return false, nil
		} // revoked, cancelled or superseded
		if len(v.Pixels) != t.Work.Size*32 {
			n.halt("paused", "readback")
			return nil, denied
		}
		t.result <- v.Pixels
		n.pending = nil
		n.gpu.job = "returned"
		return true, nil
	}
	if n.pending == nil {
		wake := n.gpu.notify
		n.Unlock()
		select {
		case <-wake:
		case <-time.After(time.Second):
		case <-ctx.Done():
		}
		n.Lock()
		if n.gpu.lease != v.Lease || n.mode != "on" || ctx.Err() != nil {
			return nil, denied
		}
		if r := n.risk(); r != "" {
			n.halt("paused", r)
			return nil, denied
		}
	}
	if n.pending == nil {
		return nil, nil
	}
	n.gpu.job = "executing"
	return n.pending, nil
}
