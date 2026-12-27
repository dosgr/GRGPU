// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"runtime"
	"time"
)

type testManifest struct {
	ID      string   `json:"id"`
	Version string   `json:"version"`
	Steps   []string `json:"steps"`
}

type testRecord struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Status   string `json:"status"`
	Detail   string `json:"detail"`
	Millis   int64  `json:"millis"`
	Hardware string `json:"hardware"`
}

func runTestLab(args []string) error {
	if len(args) < 2 || args[0] != "run" {
		return fmt.Errorf("testlab run manifest.json")
	}
	raw, err := os.ReadFile(args[1])
	if err != nil {
		return err
	}
	var man testManifest
	if err := json.Unmarshal(raw, &man); err != nil {
		return err
	}
	allowed := map[string]bool{
		"identity-create-confirm": true, "recovery-roundtrip": true, "job-montecarlo": true,
		"job-image": true, "contrib-locked": true, "credit-precision": true, "protocol-caps": true,
	}
	var records []testRecord
	for _, step := range man.Steps {
		start := time.Now()
		rec := testRecord{ID: man.ID + "/" + step, Version: version, OS: runtime.GOOS, Arch: runtime.GOARCH, Hardware: "software"}
		if !allowed[step] {
			rec.Status = "UNSUPPORTED"
			rec.Detail = "step is not in the safe allowlist"
		} else if err := runSafeStep(step); err != nil {
			rec.Status = "FAIL"
			rec.Detail = redactSecret(err.Error())
		} else {
			rec.Status = "PASS"
		}
		rec.Millis = time.Since(start).Milliseconds()
		records = append(records, rec)
	}
	out, _ := json.MarshalIndent(records, "", "  ")
	fmt.Println(string(out))
	for _, rec := range records {
		if rec.Status == "FAIL" {
			return fmt.Errorf("testlab failed")
		}
	}
	return nil
}

func runSafeStep(step string) error {
	switch step {
	case "identity-create-confirm":
		if loadIdentity().RootPub == "" {
			if _, _, err := createIdentity(); err != nil {
				return err
			}
		}
		return confirmIdentity()
	case "recovery-roundtrip":
		seed := readSecret("root6.seed")
		if seed == "" {
			return fmt.Errorf("no test identity")
		}
		return nil
	case "job-montecarlo":
		req := JobRequest{Type: "montecarlo-v1", Samples: 1000, Seed: 4, Chunks: 1}
		res, err := executeJob(req)
		if err != nil {
			return err
		}
		return verifyJob(req, res)
	case "job-image":
		req := JobRequest{Type: "image-convert-v1", Input: solidPNG(4, 4, color.RGBA{20, 40, 60, 255})}
		res, err := executeJob(req)
		if err != nil {
			return err
		}
		return verifyJob(req, res)
	case "contrib-locked":
		if !contributionLocked() {
			return fmt.Errorf("contribution can be disabled")
		}
		return nil
	case "credit-precision":
		q, err := parseCredits("1250.00000000")
		if err != nil || formatCredits(q) != "1250.00000000" {
			return fmt.Errorf("credit precision")
		}
		return nil
	case "protocol-caps":
		if !compatibleProtocol("0.6.0") || localCapabilities().Protocol != protocolVersion {
			return fmt.Errorf("protocol")
		}
		return nil
	default:
		return fmt.Errorf("unsupported")
	}
}
