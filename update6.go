// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type updateManifest struct {
	Version string `json:"version"`
	Channel string `json:"channel"`
	SHA256  string `json:"sha256"`
	File    string `json:"file"`
	MinPrev string `json:"minPrev"`
	Sig     string `json:"sig"`
	Signer  string `json:"signer"`
}

func manifestBytes(m updateManifest) []byte {
	m.Sig = ""
	b, _ := json.Marshal(m)
	return b
}

func verifyUpdate(manifestPath, packagePath, pubHex string) error {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return err
	}
	var m updateManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	if m.Channel != "stable" && m.Channel != "experimental" {
		return fmt.Errorf("unknown update channel")
	}
	pub, err := hex.DecodeString(pubHex)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("update signer key required")
	}
	sig, err := hex.DecodeString(m.Sig)
	if err != nil || !ed25519.Verify(pub, manifestBytes(m), sig) {
		return fmt.Errorf("update signature rejected")
	}
	pkg, err := os.ReadFile(packagePath)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(pkg)
	if hex.EncodeToString(sum[:]) != m.SHA256 {
		return fmt.Errorf("update checksum mismatch")
	}
	return nil
}

func applyUpdate(manifestPath, packagePath, pubHex, dest string) error {
	if err := verifyUpdate(manifestPath, packagePath, pubHex); err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0700); err != nil {
		return err
	}
	current := filepath.Join(dest, "grgpu")
	backup := filepath.Join(dest, "grgpu.prev")
	if _, err := os.Stat(current); err == nil {
		in, err := os.ReadFile(current)
		if err != nil {
			return err
		}
		if err := os.WriteFile(backup, in, 0700); err != nil {
			return err
		}
	}
	pkg, err := os.ReadFile(packagePath)
	if err != nil {
		return err
	}
	if err := os.WriteFile(current, pkg, 0700); err != nil {
		_ = rollbackUpdate(dest)
		return err
	}
	return os.WriteFile(filepath.Join(dest, "update-history.txt"), []byte(packagePath+"\n"), 0600)
}

func rollbackUpdate(dest string) error {
	backup := filepath.Join(dest, "grgpu.prev")
	prev, err := os.ReadFile(backup)
	if err != nil {
		return fmt.Errorf("no rollback image")
	}
	return os.WriteFile(filepath.Join(dest, "grgpu"), prev, 0700)
}

func updateCLI(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("update verify|apply|rollback")
	}
	switch args[0] {
	case "verify":
		if len(args) < 4 {
			return fmt.Errorf("update verify MANIFEST PACKAGE PUBHEX")
		}
		return verifyUpdate(args[1], args[2], args[3])
	case "apply":
		if len(args) < 5 {
			return fmt.Errorf("update apply MANIFEST PACKAGE PUBHEX DEST")
		}
		return applyUpdate(args[1], args[2], args[3], args[4])
	case "rollback":
		if len(args) < 2 {
			return fmt.Errorf("update rollback DEST")
		}
		return rollbackUpdate(args[1])
	default:
		return fmt.Errorf("unknown update command")
	}
}

func backupDataDir(dst string) error {
	if err := os.MkdirAll(dst, 0700); err != nil {
		return err
	}
	entries, err := os.ReadDir(*dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(*dir, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0600); err != nil {
			return err
		}
	}
	return nil
}
