// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"net"
	"sort"
	"time"
)

type infraBeacon struct {
	ID       string `json:"id"`
	Listen   string `json:"listen"`
	Name     string `json:"name"`
	Class    string `json:"class"`
	Protocol string `json:"protocol"`
	Sig      string `json:"sig"`
}

func beaconBytes(b infraBeacon) []byte {
	b.Sig = ""
	raw, _ := json.Marshal(b)
	return raw
}

func startBeacon(g *genesisNode, port string) {
	if port == "" {
		port = "7743"
	}
	go func() {
		// An unconnected socket can send both local unicast and LAN broadcast.
		host, p, err := net.SplitHostPort(port)
		if err == nil {
			port = p
		}
		addr := &net.UDPAddr{IP: net.IPv4bcast, Port: udpPort(port)}
		c, err := net.ListenUDP("udp4", nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			b := infraBeacon{ID: g.id, Listen: g.cfg.Listen, Name: g.cfg.Name, Class: g.cfg.Class, Protocol: protocolVersion}
			b.Sig = hex.EncodeToString(ed25519.Sign(g.priv, beaconBytes(b)))
			raw, _ := json.Marshal(b)
			if !net.ParseIP(host).IsLoopback() {
				_, _ = c.WriteToUDP(raw, addr)
			}
			_, _ = c.WriteToUDP(raw, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: udpPort(port)})
			select {
			case <-g.done:
				return
			case <-time.After(2 * time.Second):
			}
		}
	}()
}

func udpPort(port string) int {
	n := 7743
	for _, ch := range port {
		if ch < '0' || ch > '9' {
			return 7743
		}
	}
	n = 0
	for _, ch := range port {
		n = n*10 + int(ch-'0')
	}
	if n == 0 {
		return 7743
	}
	return n
}

func listenBeacons(port string, found func(infraBeacon)) {
	if port == "" {
		port = "7743"
	}
	pc, err := net.ListenPacket("udp", ":"+port)
	if err != nil {
		return
	}
	go func() {
		defer pc.Close()
		buf := make([]byte, 2048)
		for {
			n, _, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			var b infraBeacon
			if json.Unmarshal(buf[:n], &b) != nil || b.ID == "" || b.Listen == "" {
				continue
			}
			pub, err := hex.DecodeString(b.ID)
			sig, err2 := hex.DecodeString(b.Sig)
			if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, beaconBytes(b), sig) {
				continue
			}
			if !compatibleProtocol(b.Protocol) || !registryAllows(b.ID) {
				continue
			}
			found(b)
		}
	}()
}

func chooseInfra(nodes []map[string]any) string {
	type cand struct {
		addr    string
		latency float64
		load    float64
	}
	var list []cand
	for _, n := range nodes {
		if n["online"] != true {
			continue
		}
		if proto, _ := n["protocol"].(string); proto != "" && !compatibleProtocol(proto) {
			continue
		}
		addr, _ := n["address"].(string)
		lat, _ := n["latencyMs"].(float64)
		if lat == 0 {
			if v, ok := n["latencyMs"].(int64); ok {
				lat = float64(v)
			}
		}
		load := 0.0
		switch v := n["users"].(type) {
		case float64:
			load = v
		case int:
			load = float64(v)
		}
		list = append(list, cand{addr, lat, load})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].load == list[j].load {
			return list[i].latency < list[j].latency
		}
		return list[i].load < list[j].load
	})
	if len(list) == 0 {
		return ""
	}
	return list[0].addr
}
