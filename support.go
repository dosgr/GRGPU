// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

// Destinations copied from the public PYTHAGORAS support configuration.
// PayPal remains disabled. QR images are embedded with the dashboard.
func supportConfig() map[string]any {
	return map[string]any{
		"support": true,
		"paypal":  map[string]any{"enabled": false},
		"bitcoin": map[string]any{
			"enabled": true,
			"address": "bc1qaa9nqzsff4lfxv8krynxye8vdfy887pym3sklr",
			"qr":      "/support/qr/bitcoin.png",
			"logo":    "/support/logos/bitcoin.svg",
		},
		"revolut": map[string]any{
			"enabled": true,
			"url":     "https://revolut.me/stream",
			"qr":      "/support/qr/revolut.png",
			"logo":    "/support/logos/revolut.png",
		},
		"facebook": map[string]any{
			"enabled": true,
			"url":     "https://www.facebook.com/kekempanos/support/",
			"qr":      "/support/qr/facebook.png",
			"logo":    "/support/logos/facebook.svg",
		},
		"sponsors": []any{},
	}
}
