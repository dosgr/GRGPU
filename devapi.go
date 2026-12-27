// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
)

var developerAPIOn bool
var developerAPIToken string

func startDeveloperAPI() error {
	if !developerAPIOn {
		return nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	token, err := randomToken()
	if err != nil {
		return err
	}
	developerAPIToken = token
	port := ln.Addr().(*net.TCPAddr).Port
	rec, _ := json.Marshal(map[string]any{"port": port, "token": token, "bind": "127.0.0.1"})
	if err := write("developer-api.json", rec); err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/dev/v1/", developerHTTP)
	go http.Serve(ln, mux)
	return nil
}

func randomToken() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func developerHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-GRGPU-Dev")), []byte(developerAPIToken)) != 1 {
		w.WriteHeader(403)
		return
	}
	op := strings.TrimPrefix(r.URL.Path, "/dev/v1/")
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	out, err := developerDispatch(op, body)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

func developerDispatch(op string, body map[string]any) (any, error) {
	switch op {
	case "health", "ping":
		return map[string]any{"ok": true, "version": version, "protocol": protocolVersion, "developerApi": true}, nil
	case "capabilities":
		return localCapabilities(), nil
	case "infra-status":
		a6.mu.Lock()
		addrs := append([]string{}, a6.genesis...)
		pins := map[string]string{}
		for k, v := range a6.pins {
			pins[k] = v
		}
		active := a6.meshRelay
		a6.mu.Unlock()
		a6.mu.Lock()
		state := a6.meshState
		cached := append([]map[string]any{}, a6.infraNodes...)
		a6.mu.Unlock()
		nodes := probeInfra(addrs, pins)
		if len(nodes) == 0 {
			nodes = cached
		}
		for _, node := range nodes {
			addr, _ := node["address"].(string)
			if node["name"] == "" || node["name"] == nil {
				if name := bootstrapName(addr); name != "" {
					node["name"] = name
				}
			}
			if addr != "" && addr == active && node["online"] == true {
				node["state"] = "active-relay"
			} else if node["online"] == true {
				node["state"] = "standby-relay"
			} else if state == "reconnecting" && addr == active {
				node["state"] = "reconnecting"
			}
		}
		public := make([]map[string]any, 0, len(nodes))
		seenName := map[string]int{}
		for _, node := range nodes {
			id, _ := node["id"].(string)
			addr, _ := node["address"].(string)
			name, _ := node["name"].(string)
			shown := publicNodeName(id, addr, name)
			item := map[string]any{
				"name": shown, "state": node["state"], "online": node["online"],
				"protocol": node["protocol"], "latencyMs": node["latencyMs"], "peers": node["peers"], "class": node["class"],
			}
			if i, ok := seenName[shown]; ok {
				prev := public[i]
				if node["online"] == true && prev["online"] != true {
					public[i] = item
				} else if node["state"] == "active-relay" {
					public[i] = item
				}
				continue
			}
			seenName[shown] = len(public)
			public = append(public, item)
		}
		return map[string]any{"nodes": public, "activeName": publicNodeName("", active, ""), "state": state, "partial": true}, nil
	case "pair-create":
		id, payload, err := createTestPair("", 900)
		if err != nil {
			return nil, err
		}
		png, err := testPairPNG(payload)
		if err != nil {
			return nil, err
		}
		return map[string]any{"id": id, "kind": "developer-test-pairing", "payload": payload, "png": png, "expiresIn": 900}, nil
	case "pair-accept":
		payload, _ := body["payload"].(string)
		token, err := acceptTestPair(payload, "")
		if err != nil {
			return nil, err
		}
		return map[string]any{"token": token}, nil
	case "pair-list":
		return testGrantPublic(), nil
	case "pair-revoke":
		id, _ := body["id"].(string)
		return "ok", revokeTestPair(id)
	case "emergency-stop":
		return "ok", emergencyStopTests()
	case "test-run":
		token, _ := body["token"].(string)
		name, _ := body["op"].(string)
		if err := authorizeTestToken(token, name); err != nil {
			return nil, err
		}
		auditTest("test-run", name)
		return runAllowedTest(name)
	case "test-nodes":
		genesis, _ := body["genesis"].(string)
		return listTestNodes(genesis, "")
	case "test-remote":
		genesis, _ := body["genesis"].(string)
		node, _ := body["node"].(string)
		grant, _ := body["grant"].(string)
		name, _ := body["op"].(string)
		return remoteTestRun(genesis, "", node, grant, name)
	case "shell", "exec", "command":
		return nil, fmt.Errorf("remote shell is not allowed")
	default:
		return nil, fmt.Errorf("unknown developer operation")
	}
}
