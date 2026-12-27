// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"fmt"
	"sync"
)

// Official network rule: 1% of compute the user offers while sharing is on.
// It is not a fee and it is not 1% of the whole computer. A modified fork can
// remove the rule locally. The official client and protocol reject disable attempts.
var contribMu sync.Mutex
var offeredUnits int64
var contribUnits int64
var contribChunks = map[string]bool{}

func contributionLocked() bool { return true }

func recordOfferedWork(chunk string, units int64) {
	if units <= 0 || chunk == "" {
		return
	}
	contribMu.Lock()
	defer contribMu.Unlock()
	if contribChunks[chunk] {
		return
	}
	contribChunks[chunk] = true
	offeredUnits += units
	contribUnits += units / 100
	_ = write("contrib-offered", []byte(fmt.Sprintf("%d", offeredUnits)))
	_ = write("contrib-used", []byte(fmt.Sprintf("%d", contribUnits)))
	raw, _ := json.Marshal(contribChunks)
	_ = write("contrib-chunks.json", raw)
}

func contributionReport() map[string]any {
	contribMu.Lock()
	defer contribMu.Unlock()
	return map[string]any{
		"mandatory": true, "percent": 1, "disableAllowed": false, "fee": false,
		"offeredUnits": offeredUnits, "developmentUnits": contribUnits,
		"scope":                 "1% of compute offered to the network while sharing is on",
		"stopsWhenSharingStops": true,
		"forkNote":              "An independent modified program can omit this rule. The official GRGPU client and protocol cannot turn it off.",
	}
}

func loadContribution() {
	contribMu.Lock()
	defer contribMu.Unlock()
	fmt.Sscan(read("contrib-offered"), &offeredUnits)
	fmt.Sscan(read("contrib-used"), &contribUnits)
	if raw := read("contrib-chunks.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &contribChunks)
	}
	if contribChunks == nil {
		contribChunks = map[string]bool{}
	}
}
