// SPDX-License-Identifier: AGPL-3.0-only
// GRGPU ∞ · Lykourgos Kekempanos / Λυκ · GPT
package main

const (
	protocolVersion = "0.6a"
	apiVersion      = "0.6a"
	minProtocol     = "0.6.0"
)

type capabilityAd struct {
	Protocol     string   `json:"protocol"`
	API          string   `json:"api"`
	MinProtocol  string   `json:"minProtocol"`
	Jobs         []string `json:"jobs"`
	Services     []string `json:"services"`
	Backends     []string `json:"backends"`
	Planned      []string `json:"planned"`
	Contribution string   `json:"contribution"`
}

func localCapabilities() capabilityAd {
	return capabilityAd{
		Protocol: protocolVersion, API: apiVersion, MinProtocol: minProtocol,
		Jobs:         supportedJobs(),
		Services:     []string{"relay", "rendezvous", "bootstrap", "discovery", "registry", "storage", "sync", "ledger-replica", "verification"},
		Backends:     []string{"cpu", "webgpu", "webgl2"},
		Planned:      []string{"video", "rendering", "distributed-ai", "distributed-llm", "npu", "cuda", "rocm", "vulkan", "opencl", "metal", "directml"},
		Contribution: "1% of offered compute while sharing is on",
	}
}

func compatibleProtocol(remote string) bool {
	return remote == "" || remote == protocolVersion || remote == "0.6.0" || remote == "0.6a"
}
