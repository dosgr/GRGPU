// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import "sync"

type meterEvent struct {
	Class   string `json:"class"`
	Type    string `json:"type"`
	Units   int64  `json:"units"`
	Millis  int64  `json:"millis"`
	Backend string `json:"backend"`
	Chunk   string `json:"chunk"`
}

var meterState = struct {
	sync.Mutex
	events []meterEvent
	seen   map[string]bool
}{seen: map[string]bool{}}

// Experimental credit rates in quanta. Same verified work always earns the same
// amount. Speed, idle time and self-reported utilization do not change the rate.
func creditRate(kind string, units int64) int64 {
	if units <= 0 {
		return 0
	}
	switch kind {
	case "mandelbrot-i32-v1":
		return units * 10000
	case "image-resize-v1", "image-convert-v1", "batch-image-v1", "matrix-i32-v1", "montecarlo-v1", "audio-convert-v1":
		return units
	case "image-compress-v1", "audio-analyze-v1":
		return 0
	default:
		return 0
	}
}

func recordMeterEvent(ev meterEvent) {
	meterMu.Lock()
	defer meterMu.Unlock()
	meterState.Lock()
	defer meterState.Unlock()
	if ev.Class == "Verified" {
		if ev.Chunk != "" && meterState.seen[ev.Chunk] {
			return
		}
		if ev.Chunk != "" {
			meterState.seen[ev.Chunk] = true
		}
		meterOK++
		meterUnits[ev.Type] += ev.Units
		recordDonation(ev.Units)
	} else if ev.Class == "Failed" {
		meterFail++
	}
	meterState.events = append(meterState.events, ev)
	if len(meterState.events) > 200 {
		meterState.events = meterState.events[len(meterState.events)-200:]
	}
	persistMeterLocked()
}

func meterReport() map[string]any {
	meterMu.Lock()
	defer meterMu.Unlock()
	meterState.Lock()
	defer meterState.Unlock()
	return map[string]any{
		"verifiedChunks": meterOK,
		"failed":         meterFail,
		"units":          meterUnits,
		"idleCredits":    0,
		"events":         append([]meterEvent{}, meterState.events...),
		"classes":        []string{"Measured", "Estimated", "Self-reported", "Verified", "Not Available", "Not Supported", "Failed"},
		"note":           "Credits are created only from verified useful work. Idle time creates zero credits.",
	}
}
