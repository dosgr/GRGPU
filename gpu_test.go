// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Λυκ · GPT
package main

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestLeaseAndProtection(t *testing.T) {
	for _, engine := range []string{"webgl2", "webgpu"} {
		t.Run(engine, func(t *testing.T) {
			n := &Node{mode: "off", acl: map[string]Access{"a": {Engine: "both"}}}
			v := gpuRequest{Lease: strings.Repeat("a", 32), Engine: engine, Policy: Policy{Engine: engine, Temp: 75, Watts: 100, Duty: 50, Wh: 1}, Adapter: "software"}
			call := func(op string, v gpuRequest) error { _, e := n.gpuAPI(context.Background(), op, v); return e }
			if call("gpu-open", v) == nil {
				t.Fatal("silent software")
			}
			v.AllowUnverified = true
			if call("gpu-open", v) == nil || n.reason != "thermal" {
				t.Fatal("missing sensor")
			}
			named := v
			named.Adapter = "name-reported"
			named.AllowUnverified = false
			named.Revision = n.epoch
			if call("gpu-open", named) == nil || n.reason != "thermal" {
				t.Fatal("name-reported adapter was rejected or skipped the thermal check")
			}
			n.hw.Temp = 42
			v.Resume = true
			v.Revision = n.epoch
			if call("gpu-open", v) != nil {
				t.Fatal("open")
			}
			if n.allowed("a") != (engine == "webgpu") {
				t.Fatal("expanded legacy scope")
			}
			if call("gpu-open", v) == nil {
				t.Fatal("double open")
			}
			old := v
			n.hw.Temp = 76
			if call("gpu", v) == nil || n.reason != "thermal" {
				t.Fatal("thermal")
			}
			n.hw.Temp = 40
			v.Revision = n.epoch
			v.Lease = strings.Repeat("b", 32)
			if call("gpu-open", v) != nil {
				t.Fatal("resume")
			}
			old.Code = "device-lost"
			if call("gpu-error", old) == nil || n.mode != "on" {
				t.Fatal("stale worker")
			}
			n.saved.UsedMS = 3600000
			if call("gpu", v) == nil || n.reason != "energy" {
				t.Fatal("energy")
			}
			n.saved.UsedMS = 0
			v.Revision = n.epoch
			if call("gpu-open", v) != nil {
				t.Fatal("energy recovery")
			}
			n.lastGPU = time.Now().Add(-5 * time.Second)
			if call("gpu", v) == nil || n.reason != "heartbeat-timeout" {
				t.Fatal("late heartbeat")
			}
			v.Revision = n.epoch
			if call("gpu-open", v) != nil {
				t.Fatal("resume 2")
			}
			v.Code = "device-lost"
			if call("gpu-error", v) != nil || n.reason != "device-lost" {
				t.Fatal("loss")
			}
			n.control("stop", Policy{})
			if call("gpu-open", v) == nil || n.mode != "off" {
				t.Fatal("stale resume")
			}
		})
	}
}
