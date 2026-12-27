// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type identityState struct {
	RootPub    string            `json:"rootPub"`
	DevicePub  string            `json:"devicePub"`
	DevicePriv string            `json:"-"`
	Confirmed  bool              `json:"confirmed"`
	Devices    map[string]string `json:"devices"`
	Revoked    map[string]bool   `json:"revoked"`
}

func recoveryPayload(seed []byte) string {
	sum := sha256.Sum256(seed)
	return "grgpu-recovery-v1." + base64.RawURLEncoding.EncodeToString(seed) + "." + hex.EncodeToString(sum[:4])
}

func parseRecovery(payload string) ([]byte, error) {
	payload = strings.TrimSpace(payload)
	parts := strings.Split(payload, ".")
	if len(parts) != 3 || parts[0] != "grgpu-recovery-v1" {
		return nil, fmt.Errorf("invalid recovery QR content")
	}
	seed, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("invalid recovery QR content")
	}
	sum := sha256.Sum256(seed)
	if hex.EncodeToString(sum[:4]) != parts[2] {
		return nil, fmt.Errorf("recovery checksum mismatch")
	}
	return seed, nil
}

func loadIdentity() identityState {
	var st identityState
	raw := read("identity6.json")
	if raw == "" {
		return st
	}
	_ = json.Unmarshal([]byte(raw), &st)
	if st.Devices == nil {
		st.Devices = map[string]string{}
	}
	if st.Revoked == nil {
		st.Revoked = map[string]bool{}
	}
	st.DevicePriv = readSecret("device6.key")
	if st.DevicePriv == "" {
		st.DevicePriv = read("device6.key")
	}
	return st
}

func saveIdentity(st identityState) error {
	if st.DevicePriv != "" {
		if err := writeSecret("device6.key", []byte(st.DevicePriv)); err != nil {
			return err
		}
	}
	st.DevicePriv = ""
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return write("identity6.json", b)
}

func createIdentity() (identityState, string, error) {
	if loadIdentity().RootPub != "" {
		return identityState{}, "", fmt.Errorf("identity already exists")
	}
	_, rootPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return identityState{}, "", err
	}
	devPub, devPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return identityState{}, "", err
	}
	rootPub := rootPriv.Public().(ed25519.PublicKey)
	cert := ed25519.Sign(rootPriv, devPub)
	st := identityState{
		RootPub:    hex.EncodeToString(rootPub),
		DevicePub:  hex.EncodeToString(devPub),
		DevicePriv: hex.EncodeToString(devPriv),
		Devices:    map[string]string{hex.EncodeToString(devPub): hex.EncodeToString(cert)},
		Revoked:    map[string]bool{},
	}
	if err := writeSecret("root6.seed", []byte(hex.EncodeToString(rootPriv.Seed()))); err != nil {
		return identityState{}, "", err
	}
	if err := saveIdentity(st); err != nil {
		return identityState{}, "", err
	}
	st.DevicePriv = hex.EncodeToString(devPriv)
	return st, recoveryPayload(rootPriv.Seed()), nil
}

func recoverIdentity(payload string) (identityState, error) {
	seed, err := parseRecovery(payload)
	if err != nil {
		return identityState{}, err
	}
	rootPriv := ed25519.NewKeyFromSeed(seed)
	devPub, devPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return identityState{}, err
	}
	cert := ed25519.Sign(rootPriv, devPub)
	st := identityState{
		RootPub:    hex.EncodeToString(rootPriv.Public().(ed25519.PublicKey)),
		DevicePub:  hex.EncodeToString(devPub),
		DevicePriv: hex.EncodeToString(devPriv),
		Confirmed:  true,
		Devices:    map[string]string{hex.EncodeToString(devPub): hex.EncodeToString(cert)},
		Revoked:    map[string]bool{},
	}
	if err := writeSecret("root6.seed", []byte(hex.EncodeToString(seed))); err != nil {
		return identityState{}, err
	}
	return st, saveIdentity(st)
}

func pairDevice(devicePubHex string) (string, error) {
	seed, err := hex.DecodeString(readSecret("root6.seed"))
	if err != nil || len(seed) != ed25519.SeedSize {
		return "", fmt.Errorf("root key is not on this device")
	}
	dev, err := hex.DecodeString(devicePubHex)
	if err != nil || len(dev) != ed25519.PublicKeySize {
		return "", fmt.Errorf("device public key required")
	}
	root := ed25519.NewKeyFromSeed(seed)
	cert := ed25519.Sign(root, dev)
	st := loadIdentity()
	if st.Devices == nil {
		st.Devices = map[string]string{}
	}
	st.Devices[devicePubHex] = hex.EncodeToString(cert)
	if err := saveIdentity(st); err != nil {
		return "", err
	}
	return hex.EncodeToString(cert), nil
}

func revokeDevice(devicePubHex string) error {
	st := loadIdentity()
	if st.DevicePub == devicePubHex {
		return fmt.Errorf("cannot revoke the device currently in use")
	}
	if st.Revoked == nil {
		st.Revoked = map[string]bool{}
	}
	st.Revoked[devicePubHex] = true
	delete(st.Devices, devicePubHex)
	return saveIdentity(st)
}

func confirmIdentity() error {
	st := loadIdentity()
	if st.RootPub == "" {
		return fmt.Errorf("identity missing")
	}
	st.Confirmed = true
	return saveIdentity(st)
}

func identityCLI(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("identity create|recover|status")
	}
	switch args[0] {
	case "create":
		st, payload, err := createIdentity()
		if err != nil {
			return err
		}
		fmt.Println(st.RootPub)
		fmt.Println(payload)
		return nil
	case "recover":
		if len(args) < 2 {
			return fmt.Errorf("recovery content required")
		}
		st, err := recoverIdentity(args[1])
		if err != nil {
			return err
		}
		fmt.Println(st.RootPub)
		return nil
	case "status":
		st := loadIdentity()
		fmt.Printf("root=%s confirmed=%v\n", st.RootPub, st.Confirmed)
		return nil
	default:
		return fmt.Errorf("unknown identity command")
	}
}

func wipeRootSeed() {
	_ = os.Remove(file("root6.seed"))
}
