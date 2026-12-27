// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"fmt"
	"sync"
	"time"
)

type donationState struct {
	sync.Mutex
	Active  bool
	Paused  bool
	Until   int64
	Duty    int
	Units   int64
	History []map[string]any
}

var donation donationState

func donationReport() map[string]any {
	donation.Lock()
	defer donation.Unlock()
	state := "stopped"
	if donation.Active && donation.Paused {
		state = "paused"
	} else if donation.Active {
		state = "running"
	}
	return map[string]any{
		"state": state, "until": donation.Until, "duty": donation.Duty, "units": donation.Units,
		"history": donation.History, "optional": true, "separateFromCredits": true, "separateFromMandatoryContribution": true,
	}
}

func startDonation(n *Node, confirm bool, minutes int64, duty int) (any, error) {
	if !confirm {
		return nil, fmt.Errorf("voluntary donation needs explicit consent")
	}
	if minutes <= 0 || minutes > 24*60 {
		minutes = 60
	}
	if duty < 10 || duty > 100 {
		duty = 20
	}
	engine := n.cfg.Engine
	if engine == "" {
		engine = "cpu"
	}
	watts, wh := n.cfg.Watts, n.cfg.Wh
	if watts < 1 {
		watts = 250
	}
	if wh < 1 {
		wh = 100
	}
	if err := n.control("start", Policy{Engine: engine, Duty: duty, Watts: watts, Wh: wh, Temp: n.cfg.Temp}); err != nil {
		return nil, err
	}
	donation.Lock()
	donation.Active = true
	donation.Paused = false
	donation.Duty = duty
	donation.Until = time.Now().Unix() + minutes*60
	donation.History = append(donation.History, map[string]any{"at": time.Now().Unix(), "event": "start", "minutes": minutes, "duty": duty})
	donation.Unlock()
	go func() {
		time.Sleep(time.Duration(minutes) * time.Minute)
		donation.Lock()
		expired := donation.Active && time.Now().Unix() >= donation.Until
		donation.Unlock()
		if expired {
			stopDonation()
			_ = n.control("stop", Policy{})
		}
	}()
	return donationReport(), nil
}

func stopDonation() {
	donation.Lock()
	if donation.Active {
		donation.History = append(donation.History, map[string]any{"at": time.Now().Unix(), "event": "stop", "units": donation.Units})
	}
	donation.Active = false
	donation.Paused = false
	donation.Unlock()
}

func recordDonation(units int64) {
	if units <= 0 {
		return
	}
	donation.Lock()
	defer donation.Unlock()
	if donation.Active && !donation.Paused {
		donation.Units += units
	}
}
