// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT · https://github.com/dosgr/GRGPU/blob/main/AUTHORS.md
package main

import "testing"

func TestShortCodeNormalize(t *testing.T) {
	if !shortMeet("ab3d-ef7h") || normalizeCode("ab3d-ef7h") != "AB3DEF7H" {
		t.Fatal(normalizeCode("ab3d-ef7h"))
	}
	if shortMeet("grgpu://invite/abc") || shortMeet("IIIIIIII") {
		t.Fatal("accepted non short code")
	}
	sealed, err := sealMeet("AB3DEF7H", "grgpu://invite/ticket")
	if err != nil {
		t.Fatal(err)
	}
	got, err := openMeet("AB3DEF7H", sealed)
	if err != nil || got != "grgpu://invite/ticket" {
		t.Fatalf("roundtrip %s %v", got, err)
	}
	if _, err = openMeet("ZZZZZZZZ", sealed); err == nil {
		t.Fatal("opened with wrong code")
	}
}
