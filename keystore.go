// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

func writeSecret(name string, plain []byte) error {
	sealed, err := sealSecret(plain)
	if err != nil {
		return err
	}
	return write(name, []byte(hex.EncodeToString(sealed)))
}

func readSecret(name string) string {
	raw := read(name)
	if raw == "" {
		return ""
	}
	sealed, err := hex.DecodeString(raw)
	if err != nil {
		// Upgrade path for an earlier plaintext hex secret.
		return raw
	}
	plain, err := openSecret(sealed)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(plain))
}

func secretExists(name string) bool {
	_, err := os.Stat(file(name))
	return err == nil
}

func redactSecret(s string) string {
	if strings.Contains(s, "grgpu-recovery-v1") || strings.Contains(s, "root6.seed") {
		return "[redacted]"
	}
	return s
}

func errNoRecoveryExport() error {
	return fmt.Errorf("recovery material is shown only on this device before confirmation")
}
