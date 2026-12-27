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
)

type developerGrant struct {
	Name    string `json:"name"`
	Pub     string `json:"pub"`
	Role    string `json:"role"`
	Sig     string `json:"sig"`
	Revoked bool   `json:"revoked,omitempty"`
}

type developerBook struct {
	Owner  string           `json:"owner"`
	Grants []developerGrant `json:"grants"`
}

func grantBytes(g developerGrant) []byte {
	g.Sig = ""
	g.Revoked = false
	b, _ := json.Marshal(g)
	return b
}

func loadDeveloperBook() developerBook {
	var book developerBook
	if raw := read("developers.json"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &book)
	}
	return book
}

func saveDeveloperBook(book developerBook) error {
	b, err := json.Marshal(book)
	if err != nil {
		return err
	}
	return write("developers.json", b)
}

func developerInit() (string, error) {
	if read("developer-owner.seed") != "" {
		book := loadDeveloperBook()
		return book.Owner, nil
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	if err := write("developer-owner.seed", []byte(hex.EncodeToString(priv.Seed()))); err != nil {
		return "", err
	}
	book := developerBook{Owner: hex.EncodeToString(pub)}
	return book.Owner, saveDeveloperBook(book)
}

func ownerKey() (ed25519.PrivateKey, error) {
	seed, err := hex.DecodeString(read("developer-owner.seed"))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("developer owner key is not on this machine")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func grantDeveloper(name string, pubHex string) (developerGrant, error) {
	priv, err := ownerKey()
	if err != nil {
		return developerGrant{}, err
	}
	if _, err := hex.DecodeString(pubHex); err != nil || len(pubHex) != 64 {
		return developerGrant{}, fmt.Errorf("developer public key required")
	}
	g := developerGrant{Name: name, Pub: pubHex, Role: "superuser"}
	g.Sig = hex.EncodeToString(ed25519.Sign(priv, grantBytes(g)))
	book := loadDeveloperBook()
	book.Owner = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	book.Grants = append(book.Grants, g)
	return g, saveDeveloperBook(book)
}

func revokeDeveloper(pubHex string) error {
	book := loadDeveloperBook()
	found := false
	for i := range book.Grants {
		if book.Grants[i].Pub == pubHex {
			book.Grants[i].Revoked = true
			found = true
		}
	}
	if !found {
		return fmt.Errorf("developer grant not found")
	}
	return saveDeveloperBook(book)
}

func authorizedDeveloper(pubHex, sigHex, action string) error {
	book := loadDeveloperBook()
	owner, err := hex.DecodeString(book.Owner)
	if err != nil || len(owner) != ed25519.PublicKeySize {
		return fmt.Errorf("superuser mode is not initialized")
	}
	var grant *developerGrant
	for i := range book.Grants {
		if book.Grants[i].Pub == pubHex {
			grant = &book.Grants[i]
		}
	}
	if grant == nil || grant.Revoked {
		return fmt.Errorf("developer is not authorized")
	}
	sig, err := hex.DecodeString(grant.Sig)
	if err != nil || !ed25519.Verify(owner, grantBytes(*grant), sig) {
		return fmt.Errorf("developer grant signature rejected")
	}
	pub, err := hex.DecodeString(pubHex)
	if err != nil {
		return err
	}
	act, err := hex.DecodeString(sigHex)
	if err != nil || !ed25519.Verify(pub, []byte(action), act) {
		return fmt.Errorf("developer action signature rejected")
	}
	return nil
}

func developerCLI(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("developer init|grant|revoke")
	}
	switch args[0] {
	case "init":
		owner, err := developerInit()
		if err != nil {
			return err
		}
		fmt.Println(owner)
		return nil
	case "grant":
		if len(args) < 3 {
			return fmt.Errorf("developer grant NAME PUBHEX")
		}
		g, err := grantDeveloper(args[1], args[2])
		if err != nil {
			return err
		}
		fmt.Println(g.Pub)
		return nil
	case "revoke":
		if len(args) < 2 {
			return fmt.Errorf("developer revoke PUBHEX")
		}
		return revokeDeveloper(args[1])
	case "keygen":
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err := os.WriteFile(file("developer.key"), []byte(hex.EncodeToString(priv)), 0600); err != nil {
			return err
		}
		fmt.Println(hex.EncodeToString(pub))
		return nil
	default:
		return fmt.Errorf("unknown developer command")
	}
}
