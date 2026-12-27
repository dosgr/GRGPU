// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"
)

func testMAC(token, grant, op, nonce string) string {
	m := hmac.New(sha256.New, []byte(token))
	_, _ = m.Write([]byte(grant + "|" + op + "|" + nonce))
	return hex.EncodeToString(m.Sum(nil))
}

func runTestNode(args []string) error {
	genesis := ""
	node := "test-node"
	for i := 0; i < len(args); i++ {
		if args[i] == "-genesis" && i+1 < len(args) {
			genesis = args[i+1]
		}
		if args[i] == "-name" && i+1 < len(args) {
			node = args[i+1]
		}
	}
	if genesis == "" {
		if addrs := registryAddresses(); len(addrs) > 0 {
			genesis = addrs[0]
		}
	}
	if genesis == "" {
		return fmt.Errorf("test node needs a genesis address from the signed registry or -genesis")
	}
	fmt.Printf("GRGPU test node %s outbound to %s\n", node, genesis)
	for {
		if err := serveTestNode(genesis, node); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
		}
		time.Sleep(2 * time.Second)
	}
}

func serveTestNode(genesis, node string) error {
	c, _, err := meshDial(genesis, nil, "", 3*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: node, Protocol: protocolVersion})
	if _, err := c.Write(append(hello, '\n')); err != nil {
		return err
	}
	ready, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "test-ready", TTL: 4, From: node, Peer: node, Protocol: protocolVersion})
	_, _ = c.Write(append(ready, '\n'))
	r := bufio.NewReader(c)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return err
		}
		var msg meshMsg
		if json.Unmarshal(line, &msg) != nil {
			continue
		}
		switch msg.Op {
		case "test-exec":
			reply := handleTestExec(msg)
			b, _ := json.Marshal(reply)
			_, _ = c.Write(append(b, '\n'))
		case "test-revoke", "test-stop":
			reply := meshMsg{ID: msg.ID, Op: "test-result", TTL: 6, From: node, To: msg.From}
			var body struct {
				Grant string `json:"grant"`
				ID    string `json:"id"`
				Op    string `json:"op"`
				Nonce string `json:"nonce"`
				MAC   string `json:"mac"`
			}
			grant := ""
			if json.Unmarshal(msg.Payload, &body) != nil {
				reply.Op = "error"
				reply.Error = "test stop requires an authorization"
			} else {
				grant = body.Grant
				if grant == "" {
					grant = body.ID
				}
				if err := authorizeTestControl(grant, msg.Op, body.Nonce, body.MAC); err != nil {
					reply.Op = "error"
					reply.Error = err.Error()
					auditTest("test-denied", grant)
				} else if msg.Op == "test-stop" {
					if err := stopTestGrant(grant); err != nil {
						reply.Op = "error"
						reply.Error = err.Error()
					}
				} else if err := revokeTestPair(grant); err != nil {
					reply.Op = "error"
					reply.Error = err.Error()
				}
			}
			if reply.Op != "error" {
				auditTest(msg.Op, grant)
			}
			b, _ := json.Marshal(reply)
			_, _ = c.Write(append(b, '\n'))
		}
	}
}

func handleTestExec(msg meshMsg) meshMsg {
	var body struct {
		Grant string `json:"grant"`
		Op    string `json:"op"`
		Nonce string `json:"nonce"`
		MAC   string `json:"mac"`
		Token string `json:"token"`
	}
	reply := meshMsg{ID: msg.ID, Op: "test-result", TTL: 6, From: msg.To, To: msg.From}
	if json.Unmarshal(msg.Payload, &body) != nil || !allowedTestOps[body.Op] || body.Token != "" && strings.Contains(body.Op, "shell") {
		reply.Op = "error"
		reply.Error = "test operation is not allowed"
		auditTest("test-reject", body.Op)
		return reply
	}
	if body.Token != "" {
		reply.Op = "error"
		reply.Error = "test token must not be sent"
		return reply
	}
	if err := authorizeTestMAC(body.Grant, body.Op, body.Nonce, body.MAC); err != nil {
		reply.Op = "error"
		reply.Error = err.Error()
		auditTest("test-denied", body.Grant)
		return reply
	}
	out, err := runAllowedTest(body.Op)
	if err != nil {
		reply.Op = "error"
		reply.Error = err.Error()
		return reply
	}
	reply.Payload, _ = json.Marshal(out)
	auditTest("test-run", body.Op)
	return reply
}

func authorizeTestControl(grant, op, nonce, mac string) error {
	if op != "test-stop" && op != "test-revoke" {
		return fmt.Errorf("test authorization rejected")
	}
	return authorizeTestMACOp(grant, op, nonce, mac, true)
}

func authorizeTestMAC(grant, op, nonce, mac string) error {
	if !allowedTestOps[op] {
		return fmt.Errorf("test authorization rejected")
	}
	return authorizeTestMACOp(grant, op, nonce, mac, false)
}

func authorizeTestMACOp(grant, op, nonce, mac string, control bool) error {
	if nonce == "" || mac == "" || grant == "" {
		return fmt.Errorf("test authorization rejected")
	}
	if !control && !allowedTestOps[op] {
		return fmt.Errorf("test authorization rejected")
	}
	now := time.Now().Unix()
	for _, g := range loadTestGrants() {
		if g.ID != grant || g.Revoked || g.Stopped || g.Expires < now || g.MACKey == "" {
			continue
		}
		want := testMAC(g.MACKey, grant, op, nonce)
		if hmac.Equal([]byte(want), []byte(mac)) {
			return nil
		}
	}
	return fmt.Errorf("test authorization rejected")
}

func remoteTestRun(genesis, pin, node, grant, op string) (any, error) {
	return remoteTestRunKey(genesis, pin, node, grant, op, read("test-mac-"+grant))
}

func remoteTestRunKey(genesis, pin, node, grant, op, key string) (any, error) {
	if !allowedTestOps[op] {
		return nil, fmt.Errorf("test operation is not allowed")
	}
	if key == "" {
		return nil, fmt.Errorf("test grant is not available on the controller")
	}
	nonce := newMsgID()
	payload, _ := json.Marshal(map[string]string{"grant": grant, "op": op, "nonce": nonce, "mac": testMAC(key, grant, op, nonce)})
	reply, err := meshRoundTrip(genesis, pin, meshMsg{ID: newMsgID(), Op: "test-exec", TTL: 6, To: node, Payload: payload})
	if err != nil {
		return nil, err
	}
	if reply.Op == "error" || reply.Error != "" {
		return nil, fmt.Errorf("%s", reply.Error)
	}
	var out any
	_ = json.Unmarshal(reply.Payload, &out)
	auditTest("remote-test", op)
	return out, nil
}

func meshRoundTrip(genesis, pin string, msg meshMsg) (meshMsg, error) {
	c, _, err := meshDial(genesis, nil, pin, 3*time.Second)
	if err != nil {
		return meshMsg{}, err
	}
	defer c.Close()
	from := "controller-" + newMsgID()[:8]
	msg.From = from
	hello, _ := json.Marshal(meshMsg{ID: newMsgID(), Op: "hello", TTL: 1, Peer: from, Protocol: protocolVersion})
	_, _ = c.Write(append(hello, '\n'))
	raw, _ := json.Marshal(msg)
	if _, err := c.Write(append(raw, '\n')); err != nil {
		return meshMsg{}, err
	}
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))
	r := bufio.NewReader(c)
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return meshMsg{}, err
		}
		var reply meshMsg
		if json.Unmarshal(line, &reply) != nil {
			continue
		}
		if reply.ID == msg.ID && (reply.Op == "test-result" || reply.Op == "error" || reply.Op == "result") {
			return reply, nil
		}
	}
}

func stopTestsAndNotify() (map[string]any, error) {
	before := 0
	type pendingStop struct{ id, node, key string }
	pending := []pendingStop{}
	for _, g := range loadTestGrants() {
		if !g.Revoked && !g.Stopped {
			before++
		}
		key := g.MACKey
		if key == "" {
			key = read("test-mac-" + g.ID)
		}
		if g.ID == "" || key == "" || g.Revoked {
			continue
		}
		pending = append(pending, pendingStop{g.ID, g.Node, key})
	}
	if err := emergencyStopTests(); err != nil {
		return nil, err
	}
	active := 0
	for _, g := range loadTestGrants() {
		if !g.Revoked && !g.Stopped && g.TokenHash != "" {
			active++
		}
	}
	notified := []string{}
	failed := []string{}
	seenAddr := map[string]bool{}
	addrs := append([]string{}, registryAddresses()...)
	a6.mu.Lock()
	addrs = append(addrs, a6.genesis...)
	a6.mu.Unlock()
	live := []string{}
	for _, genesis := range addrs {
		if genesis == "" || seenAddr[genesis] {
			continue
		}
		seenAddr[genesis] = true
		live = append(live, genesis)
	}
	configured := len(live) > 0
	for _, item := range pending {
		if !configured {
			failed = append(failed, item.id)
			continue
		}
		sent := false
		for _, genesis := range live {
			nodes := []string{}
			if item.node != "" {
				nodes = append(nodes, item.node)
			} else if found, err := listTestNodes(genesis, ""); err == nil {
				nodes = found
			}
			for _, node := range nodes {
				if err := notifyTestStop(genesis, node, item.id, item.key); err != nil {
					continue
				}
				notified = append(notified, item.id)
				sent = true
				break
			}
			if sent {
				break
			}
		}
		if !sent {
			failed = append(failed, item.id)
		}
	}
	return map[string]any{
		"stopped": true, "localGrantsStopped": before, "localGrantsStillActive": active,
		"remoteNotified": notified, "remoteFailed": failed, "genesisConfigured": configured,
		"note": "Local test authorizations were revoked. A remote test node that did not answer keeps its last grant until it receives the stop or the grant expires.",
	}, nil
}

func notifyTestStop(genesis, node, grant, key string) error {
	nonce := newMsgID()
	payload, _ := json.Marshal(map[string]string{
		"grant": grant, "op": "test-stop", "nonce": nonce, "mac": testMAC(key, grant, "test-stop", nonce),
	})
	reply, err := meshRoundTrip(genesis, "", meshMsg{ID: newMsgID(), Op: "test-stop", TTL: 6, To: node, Payload: payload})
	if err != nil {
		return err
	}
	if reply.Op == "error" || reply.Error != "" {
		return fmt.Errorf("%s", reply.Error)
	}
	return nil
}

func listTestNodes(genesis, pin string) ([]string, error) {
	c, _, err := meshDial(genesis, nil, pin, 3*time.Second)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	id := newMsgID()
	msg, _ := json.Marshal(meshMsg{ID: id, Op: "directory", TTL: 1, Protocol: protocolVersion})
	_, _ = c.Write(append(msg, '\n'))
	_ = c.SetReadDeadline(time.Now().Add(3 * time.Second))
	line, err := bufio.NewReader(c).ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var reply meshMsg
	if json.Unmarshal(line, &reply) != nil {
		return nil, err
	}
	var dir struct {
		Users []string `json:"users"`
		Tests []string `json:"tests"`
	}
	_ = json.Unmarshal(reply.Payload, &dir)
	return dir.Tests, nil
}

var _ net.Conn
