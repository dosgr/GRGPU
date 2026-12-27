// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"

	"github.com/skip2/go-qrcode"
)

func recoveryQRPNG() (string, error) {
	st := loadIdentity()
	if st.RootPub == "" {
		return "", fmt.Errorf("identity missing")
	}
	if st.Confirmed {
		return "", errNoRecoveryExport()
	}
	seedHex := readSecret("root6.seed")
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != 32 {
		return "", fmt.Errorf("root key unavailable")
	}
	png, err := qrcode.Encode(recoveryPayload(seed), qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

func publicIdentityQR() (string, error) {
	st := loadIdentity()
	if st.RootPub == "" || !st.Confirmed {
		return "", fmt.Errorf("confirmed identity required")
	}
	png, err := qrcode.Encode("grgpu-public-v1."+st.RootPub, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}
