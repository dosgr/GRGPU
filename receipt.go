// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type computeReceipt struct {
	Job     string `json:"job"`
	Chunk   string `json:"chunk"`
	Type    string `json:"type"`
	Digest  string `json:"digest"`
	Units   int64  `json:"units"`
	Backend string `json:"backend"`
	Root    string `json:"root"`
	Device  string `json:"device"`
	Sig     string `json:"sig"`
	Hash    string `json:"hash"`
}

func receiptHash(r computeReceipt) string {
	r.Hash = ""
	r.Sig = ""
	b, _ := json.Marshal(r)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func signReceipt(priv ed25519.PrivateKey, r *computeReceipt) {
	r.Hash = receiptHash(*r)
	r.Sig = hex.EncodeToString(ed25519.Sign(priv, []byte(r.Hash)))
}

func verifyReceipt(r computeReceipt, st identityState) error {
	if st.Revoked[r.Device] {
		return fmt.Errorf("device revoked")
	}
	certHex, ok := st.Devices[r.Device]
	if !ok {
		return fmt.Errorf("unknown device")
	}
	dev, err := hex.DecodeString(r.Device)
	if err != nil || len(dev) != ed25519.PublicKeySize {
		return fmt.Errorf("bad device key")
	}
	root, err := hex.DecodeString(st.RootPub)
	if err != nil {
		return fmt.Errorf("bad root key")
	}
	cert, err := hex.DecodeString(certHex)
	if err != nil || !ed25519.Verify(root, dev, cert) {
		return fmt.Errorf("device certificate rejected")
	}
	sig, err := hex.DecodeString(r.Sig)
	if err != nil || receiptHash(r) != r.Hash || !ed25519.Verify(dev, []byte(r.Hash), sig) {
		return fmt.Errorf("receipt signature rejected")
	}
	return nil
}

func localReceipt(req JobRequest, res JobResult, jobID, chunkID string) (computeReceipt, error) {
	st := loadIdentity()
	if st.DevicePriv == "" || st.RootPub == "" {
		return computeReceipt{}, fmt.Errorf("identity required for a signed receipt")
	}
	priv, err := hex.DecodeString(st.DevicePriv)
	if err != nil {
		return computeReceipt{}, err
	}
	r := computeReceipt{
		Job: jobID, Chunk: chunkID, Type: req.Type, Digest: res.Digest,
		Units: res.Units, Backend: "cpu", Root: st.RootPub, Device: st.DevicePub,
	}
	signReceipt(ed25519.PrivateKey(priv), &r)
	return r, nil
}
