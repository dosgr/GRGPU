// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type infraConfig struct {
	genesisConfig
	Services []string `json:"services"`
}

func runInfra(args []string) error {
	cfgPath := "infra.json"
	service := false
	for i := 0; i < len(args); i++ {
		if args[i] == "-config" && i+1 < len(args) {
			cfgPath = args[i+1]
		}
		if args[i] == "-service" {
			service = true
		}
	}
	if service {
		return runWindowsService(cfgPath)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	var cfg infraConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return err
	}
	if len(cfg.Services) == 0 {
		cfg.Services = []string{"relay", "rendezvous", "bootstrap", "discovery"}
	}
	if cfg.Roles == nil {
		cfg.Roles = cfg.Services
	}
	if cfg.Class == "" {
		cfg.Class = "genesis"
	}
	if !serviceEnabled(cfg.Services, "relay") && !serviceEnabled(cfg.Services, "storage") && !serviceEnabled(cfg.Services, "sync") {
		return fmt.Errorf("infrastructure node needs at least one enabled service")
	}
	fmt.Printf("GRGPU infrastructure node %s class=%s services=%s\n", cfg.Name, cfg.Class, strings.Join(cfg.Services, ","))
	cfg.Roles = cfg.Services
	_, err = startGenesisNode(cfg.genesisConfig)
	if err != nil {
		return err
	}
	select {}
}

func serviceEnabled(services []string, name string) bool {
	for _, s := range services {
		if s == name {
			return true
		}
	}
	return false
}
