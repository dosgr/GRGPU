// SPDX-License-Identifier: AGPL-3.0-only
//go:build !windows

package main

func sealSecret(plain []byte) ([]byte, error) { return append([]byte("plain:"), plain...), nil }

func openSecret(sealed []byte) ([]byte, error) {
	if len(sealed) >= 6 && string(sealed[:6]) == "plain:" {
		return sealed[6:], nil
	}
	return sealed, nil
}
