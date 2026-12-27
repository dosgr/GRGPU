// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

import "strings"

// Bootstrap fallbacks for the two installed Genesis nodes.
// These addresses are not a signed production registry. Later nodes arrive
// through a signed registry and do not require a client upgrade.
var bootstrapNodes = []registryNode{
	{ID: "e0b712d6086869923c05ed5f1d9bd284fb16a8fa472a370fba58c38131a6e0a3", Name: "GENESIS 01 ∞", Class: "genesis", Address: "server.radiomastixa.top:7741", Protocol: "0.6a"},
	{ID: "e0b712d6086869923c05ed5f1d9bd284fb16a8fa472a370fba58c38131a6e0a3", Name: "GENESIS 01 ∞", Class: "genesis", Address: "65.109.112.223:7741", Protocol: "0.6a"},
	{ID: "d611ed3d61cf26db37f0875d5e971218380892e9a2064b9e2ff53826ea6a9525", Name: "GENESIS 02 ∞", Class: "genesis", Address: "radia.synra.top:7741", Protocol: "0.6a"},
	{ID: "d611ed3d61cf26db37f0875d5e971218380892e9a2064b9e2ff53826ea6a9525", Name: "GENESIS 02 ∞", Class: "genesis", Address: "95.217.201.32:7741", Protocol: "0.6a"},
}

func bootstrapAddresses() []string {
	var out []string
	for _, n := range bootstrapNodes {
		out = append(out, n.Address)
	}
	return out
}

func bootstrapPins() map[string]string {
	pins := map[string]string{}
	for _, n := range bootstrapNodes {
		pins[n.Address] = n.ID
	}
	return pins
}

func bootstrapName(addr string) string {
	for _, n := range bootstrapNodes {
		if n.Address == addr {
			return n.Name
		}
	}
	return ""
}

func publicNodeName(id, addr, fallback string) string {
	for _, n := range bootstrapNodes {
		if id != "" && n.ID == id || addr != "" && n.Address == addr {
			return n.Name
		}
	}
	if fallback != "" && !strings.Contains(fallback, ".") && !strings.Contains(fallback, ":") {
		return fallback
	}
	return "Infrastructure node"
}
