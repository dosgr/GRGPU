// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The shipped registry contains no public addresses. Real Genesis addresses are
// added only after those servers exist and the owner signs the registry.
var embeddedRegistry = []byte(`{"version":1,"nodes":[],"note":"No official Genesis address is published in this development build."}`)

// Public half of the development registry authority. The private seed is not stored in the repository.
const embeddedRegistryPub = "214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e"

type registryNode struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Class    string   `json:"class"`
	Address  string   `json:"address"`
	Protocol string   `json:"protocol"`
	Services []string `json:"services"`
}

type nodeRegistry struct {
	Version int            `json:"version"`
	Issued  int64          `json:"issued,omitempty"`
	Nodes   []registryNode `json:"nodes"`
	Note    string         `json:"note,omitempty"`
	Signer  string         `json:"signer,omitempty"`
	Sig     string         `json:"sig,omitempty"`
}

func registryBytes(reg nodeRegistry) []byte {
	reg.Sig = ""
	b, _ := json.Marshal(reg)
	return b
}

func verifyRegistry(raw []byte, authorityHex string) (nodeRegistry, error) {
	var reg nodeRegistry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return reg, err
	}
	if len(reg.Nodes) == 0 {
		return reg, nil
	}
	if authorityHex == "" || reg.Sig == "" || reg.Signer != authorityHex {
		return reg, fmt.Errorf("registry signature required")
	}
	pub, err := hex.DecodeString(authorityHex)
	sig, err2 := hex.DecodeString(reg.Sig)
	if err != nil || err2 != nil || len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, registryBytes(reg), sig) {
		return reg, fmt.Errorf("registry signature rejected")
	}
	for _, n := range reg.Nodes {
		if n.ID == "" || n.Address == "" || (n.Class != "genesis" && n.Class != "community") {
			return reg, fmt.Errorf("registry node rejected")
		}
		if !compatibleProtocol(n.Protocol) {
			return reg, fmt.Errorf("registry protocol rejected")
		}
	}
	return reg, nil
}

func loadAuthority() string {
	if pub := strings.TrimSpace(read("registry-authority.pub")); pub != "" {
		return pub
	}
	return embeddedRegistryPub
}

func loadTrustedRegistry() nodeRegistry {
	if raw := read("registry-cache.json"); raw != "" {
		if reg, err := verifyRegistry([]byte(raw), loadAuthority()); err == nil {
			return reg
		}
	}
	reg, _ := verifyRegistry(embeddedRegistry, loadAuthority())
	return reg
}

func saveTrustedRegistry(raw []byte) error {
	reg, err := verifyRegistry(raw, loadAuthority())
	if err != nil {
		return err
	}
	if cached := read("registry-cache.json"); cached != "" {
		old, err := verifyRegistry([]byte(cached), loadAuthority())
		if err == nil && old.Issued > reg.Issued {
			return fmt.Errorf("registry is older than the cached registry")
		}
	}
	return write("registry-cache.json", raw)
}

func registryPins() map[string]string {
	pins := map[string]string{}
	for _, n := range loadTrustedRegistry().Nodes {
		pins[n.Address] = n.ID
	}
	return pins
}

func (g *genesisNode) acceptRegistry(raw []byte) error {
	authority := embeddedRegistryPub
	if b, err := os.ReadFile(filepath.Join(g.cfg.Data, "registry-authority.pub")); err == nil && strings.TrimSpace(string(b)) != "" {
		authority = strings.TrimSpace(string(b))
	}
	reg, err := verifyRegistry(raw, authority)
	if err != nil {
		return err
	}
	if len(reg.Nodes) == 0 {
		return nil
	}
	if current := g.registryRaw(); len(current) > 0 {
		old, err := verifyRegistry(current, authority)
		if err == nil && old.Issued > reg.Issued && len(old.Nodes) > 0 {
			return fmt.Errorf("registry is older than the installed registry")
		}
	}
	return os.WriteFile(filepath.Join(g.cfg.Data, "registry.json"), raw, 0600)
}

func registryAllows(id string) bool {
	reg := loadTrustedRegistry()
	if len(reg.Nodes) == 0 {
		return true
	}
	for _, n := range reg.Nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

func registryAddresses() []string {
	var out []string
	for _, n := range loadTrustedRegistry().Nodes {
		out = append(out, n.Address)
	}
	return out
}

func registryCLI(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("registry init|sign|show")
	}
	switch args[0] {
	case "init":
		if read("registry-authority.seed") != "" {
			fmt.Println(read("registry-authority.pub"))
			return nil
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err := write("registry-authority.seed", []byte(hex.EncodeToString(priv.Seed()))); err != nil {
			return err
		}
		if err := write("registry-authority.pub", []byte(hex.EncodeToString(pub))); err != nil {
			return err
		}
		fmt.Println(hex.EncodeToString(pub))
		return nil
	case "sign":
		if len(args) < 2 {
			return fmt.Errorf("registry sign registry.json")
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var reg nodeRegistry
		if err := json.Unmarshal(raw, &reg); err != nil {
			return err
		}
		seed, err := hex.DecodeString(read("registry-authority.seed"))
		if err != nil || len(seed) != ed25519.SeedSize {
			return fmt.Errorf("registry authority key missing")
		}
		priv := ed25519.NewKeyFromSeed(seed)
		if reg.Issued == 0 {
			reg.Issued = time.Now().Unix()
		}
		reg.Signer = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
		reg.Sig = hex.EncodeToString(ed25519.Sign(priv, registryBytes(reg)))
		out, _ := json.MarshalIndent(reg, "", "  ")
		fmt.Println(string(out))
		return nil
	case "show":
		fmt.Println(string(embeddedRegistry))
		fmt.Println(embeddedRegistryPub)
		return nil
	case "install":
		if len(args) < 2 {
			return fmt.Errorf("registry install registry.json")
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		return saveTrustedRegistry(raw)
	default:
		return fmt.Errorf("unknown registry command")
	}
}
