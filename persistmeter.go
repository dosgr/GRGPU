// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import "encoding/json"

func loadMeter() {
	meterState.Lock()
	if raw := read("meter-seen.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &meterState.seen)
	}
	if meterState.seen == nil {
		meterState.seen = map[string]bool{}
	}
	meterState.Unlock()
	meterMu.Lock()
	if raw := read("meter-totals.json"); raw != "" {
		var totals struct {
			OK    int64            `json:"ok"`
			Fail  int64            `json:"fail"`
			Units map[string]int64 `json:"units"`
		}
		if json.Unmarshal([]byte(raw), &totals) == nil {
			meterOK, meterFail = totals.OK, totals.Fail
			if totals.Units != nil {
				meterUnits = totals.Units
			}
		}
	}
	meterMu.Unlock()
}

func persistMeterLocked() {
	seen, _ := json.Marshal(meterState.seen)
	_ = write("meter-seen.json", seen)
	totals, _ := json.Marshal(map[string]any{"ok": meterOK, "fail": meterFail, "units": meterUnits})
	_ = write("meter-totals.json", totals)
}

func loadContributionChunks() {
	contribMu.Lock()
	defer contribMu.Unlock()
	if raw := read("contrib-chunks.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &contribChunks)
	}
	if contribChunks == nil {
		contribChunks = map[string]bool{}
	}
}
