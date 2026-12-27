// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/json"
	"net"
	"sync"
	"time"
)

var discovered = struct {
	sync.Mutex
	nodes map[string]infraBeacon
}{nodes: map[string]infraBeacon{}}

func (n *Node) bootstrapLoop() {
	if !*cpuOnly {
		listenBeacons("7743", func(b infraBeacon) {
			discovered.Lock()
			discovered.nodes[b.Listen] = b
			discovered.Unlock()
		})
	}
	for {
		if n.ctx.Err() != nil {
			return
		}
		n.refreshInfraList()
		select {
		case <-n.ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (n *Node) refreshInfraList() {
	seen := map[string]bool{}
	var addrs []string
	add := func(addr string) {
		if !permittedAddress(addr) || addr == "" || seen[addr] {
			return
		}
		seen[addr] = true
		addrs = append(addrs, addr)
	}
	for _, addr := range registryAddresses() {
		add(addr)
	}
	for _, addr := range bootstrapAddresses() {
		add(addr)
	}
	discovered.Lock()
	for addr := range discovered.nodes {
		add(addr)
	}
	discovered.Unlock()
	if raw := read("genesis-peers"); raw != "" {
		var manual []string
		_ = json.Unmarshal([]byte(raw), &manual)
		for _, addr := range manual {
			add(addr)
		}
	}
	if raw := read("infra-cache.json"); raw != "" {
		var cached []string
		_ = json.Unmarshal([]byte(raw), &cached)
		for _, addr := range cached {
			add(addr)
		}
	}
	a6.mu.Lock()
	pins := map[string]string{}
	for k, v := range a6.pins {
		pins[k] = v
	}
	a6.mu.Unlock()
	for addr, id := range registryPins() {
		if pins[addr] == "" {
			pins[addr] = id
		}
	}
	for addr, id := range bootstrapPins() {
		if pins[addr] == "" {
			pins[addr] = id
		}
	}
	if raw := read("registry.json"); raw != "" {
		_ = saveTrustedRegistry([]byte(raw))
	}
	probed := probeInfra(addrs, pins)
	var online []string
	var known []string
	for _, item := range probed {
		addr, _ := item["address"].(string)
		if addr == "" {
			continue
		}
		if item["name"] == "" || item["name"] == nil {
			if name := bootstrapName(addr); name != "" {
				item["name"] = name
			}
		}
		known = append(known, addr)
		if item["online"] == true {
			online = append(online, addr)
		}
	}
	if len(online) > 0 {
		raw, _ := json.Marshal(online)
		_ = write("infra-cache.json", raw)
	}
	best := chooseInfra(probed)
	ordered := []string{}
	if best != "" {
		ordered = append(ordered, best)
	}
	for _, addr := range online {
		if addr != best {
			ordered = append(ordered, addr)
		}
	}
	for _, addr := range known {
		seenAddr := false
		for _, have := range ordered {
			if have == addr {
				seenAddr = true
			}
		}
		if !seenAddr {
			ordered = append(ordered, addr)
		}
	}
	if n.ctx.Err() != nil {
		return
	}
	a6.mu.Lock()
	a6.infraNodes = probed
	if len(ordered) > 0 {
		a6.genesis = ordered
	}
	// A status probe can fail independently of a functioning data connection.
	// Only mesh I/O and its heartbeat may retire the active relay.
	a6.mu.Unlock()
}

func permittedAddress(addr string) bool {
	if !*cpuOnly {
		return true
	}
	host, _, err := net.SplitHostPort(addr)
	return err == nil && net.ParseIP(host).IsLoopback()
}
