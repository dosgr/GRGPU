// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"encoding/json"
	"strings"
	"time"
)

func containsPin(err error) bool {
	return err != nil && strings.Contains(err.Error(), "genesis pin mismatch")
}

func probeInfra(addrs []string, pins map[string]string) []map[string]any {
	var out []map[string]any
	for _, addr := range addrs {
		start := time.Now()
		item := map[string]any{
			"address": addr, "online": false, "latencyMs": int64(-1),
			"name": "", "class": "genesis", "version": "", "protocol": "",
			"services": []string{}, "peers": 0, "users": 0, "health": "offline",
		}
		c, id, err := meshDial(addr, nil, pins[addr], 2*time.Second)
		if err != nil {
			item["state"] = "unreachable"
			if err.Error() == "genesis pin mismatch" || containsPin(err) {
				item["state"] = "incompatible"
				item["health"] = "incompatible"
			}
			out = append(out, item)
			continue
		}
		msg, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "status", TTL: 1, Protocol: protocolVersion})
		_, _ = c.Write(append(msg, '\n'))
		_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
		line, err := bufio.NewReader(c).ReadBytes('\n')
		_ = c.Close()
		item["latencyMs"] = time.Since(start).Milliseconds()
		item["id"] = id
		if err == nil {
			var reply meshMsg
			if json.Unmarshal(line, &reply) == nil && reply.Op == "status-result" {
				var st map[string]any
				_ = json.Unmarshal(reply.Payload, &st)
				for k, v := range st {
					item[k] = v
				}
				if proto, _ := item["protocol"].(string); proto != "" && !compatibleProtocol(proto) {
					item["online"] = false
					item["health"] = "incompatible"
					item["state"] = "incompatible"
				} else {
					item["online"] = true
					item["health"] = "online"
					item["state"] = "online"
				}
			} else if reply.Op == "error" {
				item["state"] = "incompatible"
				item["health"] = "incompatible"
			} else {
				item["state"] = "unreachable"
			}
		} else {
			item["state"] = "unreachable"
		}
		out = append(out, item)
	}
	return out
}

func (g *genesisNode) statusPayload() json.RawMessage {
	g.mu.Lock()
	defer g.mu.Unlock()
	raw, _ := json.Marshal(map[string]any{
		"id": g.id, "name": g.cfg.Name, "class": g.cfg.Class, "version": version,
		"protocol": protocolVersion, "services": g.cfg.Roles, "peers": livePeers(g.peers),
		"users": liveUsers(g.users), "uptimeSec": int(time.Since(g.started).Seconds()),
		"sync": "replica", "bft": false, "encrypted": true,
	})
	return raw
}
