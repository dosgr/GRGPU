// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

type testGrant struct {
	ID         string   `json:"id"`
	CodeHash   string   `json:"codeHash"`
	Node       string   `json:"node"`
	Expires    int64    `json:"expires"`
	Revoked    bool     `json:"revoked"`
	Stopped    bool     `json:"stopped"`
	Categories []string `json:"categories"`
	TokenHash  string   `json:"tokenHash,omitempty"`
	MACKey     string   `json:"macKey,omitempty"`
}

var allowedTestOps = map[string]bool{
	"ping": true, "capabilities": true, "identity-status": true, "job-montecarlo": true, "health": true,
}

func hashSecret(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func loadTestGrants() []testGrant {
	var grants []testGrant
	if raw := read("test-grants.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &grants)
	}
	return grants
}

func saveTestGrants(grants []testGrant) error {
	b, err := json.Marshal(grants)
	if err != nil {
		return err
	}
	return write("test-grants.json", b)
}

func createTestPair(node string, seconds int64) (string, string, error) {
	if seconds <= 0 || seconds > 86400 {
		seconds = 900
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", "", err
	}
	code := base64.RawURLEncoding.EncodeToString(raw[:])
	id := hashSecret(code)[:16]
	grant := testGrant{
		ID: id, CodeHash: hashSecret(code), Node: node, Expires: time.Now().Unix() + seconds,
		Categories: []string{"ping", "capabilities", "identity-status", "job-montecarlo", "health"},
	}
	grants := append(loadTestGrants(), grant)
	if err := saveTestGrants(grants); err != nil {
		return "", "", err
	}
	_ = write("test-mac-"+id, []byte(code))
	payload := fmt.Sprintf("grgpu-test-pair-v1.%s.%d", code, grant.Expires)
	return id, payload, nil
}

func testPairPNG(payload string) (string, error) {
	if strings.Contains(payload, "grgpu-recovery-v1") {
		return "", fmt.Errorf("pairing QR must stay separate from Recovery QR")
	}
	png, err := qrcode.Encode(payload, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func acceptTestPair(payload, node string) (string, error) {
	parts := strings.Split(payload, ".")
	if len(parts) != 3 || parts[0] != "grgpu-test-pair-v1" {
		return "", fmt.Errorf("not a developer test pairing payload")
	}
	code := parts[1]
	var expires int64
	fmt.Sscan(parts[2], &expires)
	grants := loadTestGrants()
	now := time.Now().Unix()
	known := false
	for _, g := range grants {
		if g.CodeHash == hashSecret(code) {
			known = true
		}
	}
	if !known && expires >= now {
		grants = append(grants, testGrant{
			ID: hashSecret(code)[:16], CodeHash: hashSecret(code), Node: node, Expires: expires,
			Categories: []string{"ping", "capabilities", "identity-status", "job-montecarlo", "health"},
		})
	}
	for i := range grants {
		g := &grants[i]
		if g.CodeHash != hashSecret(code) || g.Revoked || g.Stopped || g.Expires < now {
			continue
		}
		if node != "" {
			g.Node = node
		}
		var tok [16]byte
		if _, err := rand.Read(tok[:]); err != nil {
			return "", err
		}
		token := hex.EncodeToString(tok[:])
		g.TokenHash = hashSecret(token)
		g.MACKey = code
		if err := saveTestGrants(grants); err != nil {
			return "", err
		}
		_ = write("test-mac-"+g.ID, []byte(code))
		auditTest("pair-accept", g.ID)
		return token, nil
	}
	return "", fmt.Errorf("pairing rejected")
}

func authorizeTestToken(token, op string) error {
	if !allowedTestOps[op] {
		return fmt.Errorf("test operation is not allowed")
	}
	now := time.Now().Unix()
	for _, g := range loadTestGrants() {
		if g.TokenHash == hashSecret(token) && !g.Revoked && !g.Stopped && g.Expires >= now {
			for _, c := range g.Categories {
				if c == op {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("test authorization rejected")
}

func revokeTestPair(id string) error {
	grants := loadTestGrants()
	found := false
	for i := range grants {
		if grants[i].ID == id {
			grants[i].Revoked = true
			grants[i].TokenHash = ""
			grants[i].MACKey = ""
			found = true
		}
	}
	if !found {
		return fmt.Errorf("pairing not found")
	}
	auditTest("pair-revoke", id)
	return saveTestGrants(grants)
}

func stopTestGrant(id string) error {
	grants := loadTestGrants()
	found := false
	for i := range grants {
		if grants[i].ID == id {
			grants[i].Stopped = true
			grants[i].TokenHash = ""
			grants[i].MACKey = ""
			found = true
		}
	}
	if !found {
		return fmt.Errorf("pairing not found")
	}
	auditTest("test-stop", id)
	return saveTestGrants(grants)
}

func emergencyStopTests() error {
	grants := loadTestGrants()
	for i := range grants {
		grants[i].Stopped = true
		grants[i].TokenHash = ""
		grants[i].MACKey = ""
	}
	auditTest("emergency-stop", "all")
	return saveTestGrants(grants)
}

func runAllowedTest(op string) (any, error) {
	switch op {
	case "ping", "health":
		return map[string]any{"ok": true, "version": version, "protocol": protocolVersion}, nil
	case "capabilities":
		return localCapabilities(), nil
	case "identity-status":
		st := loadIdentity()
		return map[string]any{"confirmed": st.Confirmed, "devices": len(st.Devices), "rootPresent": st.RootPub != ""}, nil
	case "job-montecarlo":
		req := JobRequest{Type: "montecarlo-v1", Samples: 1000, Seed: 9, Chunks: 1}
		res, err := executeJob(req)
		if err != nil {
			return nil, err
		}
		if err := verifyJob(req, res); err != nil {
			return nil, err
		}
		return map[string]any{"type": res.Type, "digest": res.Digest, "verified": true}, nil
	default:
		return nil, fmt.Errorf("test operation is not allowed")
	}
}

func auditTest(action, id string) {
	line, _ := json.Marshal(map[string]any{"at": time.Now().Unix(), "action": action, "id": id})
	_ = write("test-audit.log", append([]byte(read("test-audit.log")), append(line, '\n')...))
}

func testGrantPublic() []map[string]any {
	now := time.Now().Unix()
	var out []map[string]any
	for _, g := range loadTestGrants() {
		out = append(out, map[string]any{
			"id": g.ID, "node": g.Node, "expires": g.Expires, "revoked": g.Revoked,
			"stopped": g.Stopped, "active": !g.Revoked && !g.Stopped && g.Expires >= now && g.TokenHash != "",
		})
	}
	return out
}
