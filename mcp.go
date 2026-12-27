// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

type mcpReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

func runMCP() error {
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return nil
		}
		var req mcpReq
		if json.Unmarshal(line, &req) != nil {
			continue
		}
		resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		switch req.Method {
		case "initialize":
			resp["result"] = map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo":      map[string]any{"name": "grgpu-testlab", "version": version},
				"capabilities":    map[string]any{"tools": map[string]any{}},
			}
		case "tools/list":
			resp["result"] = map[string]any{"tools": []map[string]any{
				{"name": "grgpu_health", "description": "Read local GRGPU health. No secrets."},
				{"name": "grgpu_capabilities", "description": "Read protocol capabilities."},
				{"name": "grgpu_infra_status", "description": "Probe configured infrastructure nodes."},
				{"name": "grgpu_test_run", "description": "Run one allowlisted local test. No shell."},
				{"name": "grgpu_test_nodes", "description": "List authorized test nodes visible through the Genesis mesh."},
				{"name": "grgpu_test_remote", "description": "Run one allowlisted test on an authorized remote test node."},
				{"name": "grgpu_test_stop", "description": "Emergency stop for paired tests."},
			}}
		case "tools/call":
			var p struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			out, err := mcpCall(p.Name, p.Arguments)
			if err != nil {
				resp["error"] = map[string]any{"code": -32000, "message": err.Error()}
			} else {
				b, _ := json.Marshal(out)
				resp["result"] = map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}}
			}
		case "notifications/initialized":
			continue
		default:
			resp["error"] = map[string]any{"code": -32601, "message": "method not found"}
		}
		b, _ := json.Marshal(resp)
		fmt.Println(string(b))
	}
}

func mcpCall(name string, args map[string]any) (any, error) {
	switch name {
	case "grgpu_health":
		return developerDispatch("health", nil)
	case "grgpu_capabilities":
		return localCapabilities(), nil
	case "grgpu_infra_status":
		return developerDispatch("infra-status", nil)
	case "grgpu_test_run":
		op, _ := args["op"].(string)
		if !allowedTestOps[op] {
			return nil, fmt.Errorf("test operation is not allowed")
		}
		return runAllowedTest(op)
	case "grgpu_test_nodes":
		genesis, _ := args["genesis"].(string)
		return listTestNodes(genesis, "")
	case "grgpu_test_remote":
		genesis, _ := args["genesis"].(string)
		node, _ := args["node"].(string)
		grant, _ := args["grant"].(string)
		op, _ := args["op"].(string)
		return remoteTestRun(genesis, "", node, grant, op)
	case "grgpu_test_stop":
		return "ok", emergencyStopTests()
	default:
		return nil, fmt.Errorf("unknown tool")
	}
}
