// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
)

type ledgerEntry struct {
	Seq      int64  `json:"seq"`
	Prev     string `json:"prev"`
	Kind     string `json:"kind"`
	Account  string `json:"account"`
	Amount   int64  `json:"amount"`
	Job      string `json:"job,omitempty"`
	Chunk    string `json:"chunk,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Device   string `json:"device"`
	Signer   string `json:"signer,omitempty"`
	Sig      string `json:"sig"`
	Hash     string `json:"hash"`
	TestOnly bool   `json:"testOnly,omitempty"`
}

type accountState struct {
	Available int64  `json:"available"`
	Reserved  int64  `json:"reserved"`
	Seq       int64  `json:"seq"`
	Head      string `json:"head"`
}

type experimentalLedger struct {
	mu       sync.Mutex
	Accounts map[string]*accountState `json:"accounts"`
	Log      []ledgerEntry            `json:"log"`
	Seen     map[string]bool          `json:"seen"`
}

func newLedger() *experimentalLedger {
	return &experimentalLedger{Accounts: map[string]*accountState{}, Seen: map[string]bool{}}
}

func entryHash(e ledgerEntry) string {
	e.Hash = ""
	e.Sig = ""
	b, _ := json.Marshal(e)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (l *experimentalLedger) account(id string) *accountState {
	if l.Accounts[id] == nil {
		l.Accounts[id] = &accountState{}
	}
	return l.Accounts[id]
}

func signEntry(priv ed25519.PrivateKey, e *ledgerEntry) {
	e.Signer = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	e.Hash = entryHash(*e)
	e.Sig = hex.EncodeToString(ed25519.Sign(priv, []byte(e.Hash)))
}

func verifyEntry(pub ed25519.PublicKey, e ledgerEntry) bool {
	sig, err := hex.DecodeString(e.Sig)
	if err != nil || entryHash(e) != e.Hash {
		return false
	}
	return ed25519.Verify(pub, []byte(e.Hash), sig)
}

func (l *experimentalLedger) apply(pub ed25519.PublicKey, e ledgerEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if e.TestOnly && e.Kind != "test-note" {
		return fmt.Errorf("test credits cannot enter the experimental balance")
	}
	if !verifyEntry(pub, e) {
		return fmt.Errorf("bad signature")
	}
	if l.Seen[e.Hash] {
		return nil
	}
	acc := l.account(e.Account)
	if e.Seq != acc.Seq+1 || e.Prev != acc.Head {
		return fmt.Errorf("sequence or rollback rejected")
	}
	switch e.Kind {
	case "issue":
		if e.Amount <= 0 {
			return fmt.Errorf("invalid issue")
		}
		acc.Available += e.Amount
	case "reserve":
		if e.Amount <= 0 || acc.Available < e.Amount {
			return fmt.Errorf("insufficient credits")
		}
		acc.Available -= e.Amount
		acc.Reserved += e.Amount
	case "release":
		if e.Amount <= 0 || acc.Reserved < e.Amount {
			return fmt.Errorf("invalid release")
		}
		acc.Reserved -= e.Amount
		acc.Available += e.Amount
	case "settle":
		if e.Amount <= 0 || acc.Reserved < e.Amount {
			return fmt.Errorf("invalid settlement")
		}
		acc.Reserved -= e.Amount
	case "credit":
		if e.Amount <= 0 {
			return fmt.Errorf("invalid credit")
		}
		acc.Available += e.Amount
	default:
		return fmt.Errorf("unknown ledger kind")
	}
	acc.Seq = e.Seq
	acc.Head = e.Hash
	l.Seen[e.Hash] = true
	l.Log = append(l.Log, e)
	return nil
}

func settleCredits(available, reserved, cost, release int64) (int64, int64, error) {
	if cost < 0 || release < 0 || reserved < cost+release {
		return 0, 0, fmt.Errorf("invalid settlement")
	}
	return available + release, reserved - cost - release, nil
}

func (l *experimentalLedger) snapshot() map[string]accountState {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]accountState{}
	for k, v := range l.Accounts {
		out[k] = *v
	}
	return out
}
