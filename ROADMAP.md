# GRGPU ∞ · ROADMAP · v0.1.0-alpha.5b

## Owner field test · Two Windows PCs over the Internet · private Station Bundle · Relay E2E

A provided WebGPU at 50% duty on Windows 10 x64, Ryzen 7 1700X (8 cores, 16 threads), 24 GB RAM and NVIDIA GeForce GT 730 4 GB. B requested work on Windows 11 x64 in VirtualBox on a dedicated Linux host, 6 CPU threads, 32 GB RAM, Microsoft Basic Display Adapter, NAT and TCP port forwarding. Peer and resource discovery, WebGPU permission, remote assignment, tile checks, PNG return and reconnection succeeded. WebGPU stayed enabled after completion.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

No elapsed time was reported for the second job. These are owner results on the named installation. They are separate from Linux Chromium SwiftShader software automation (42 jobs in 67.2 s, forced Relay, both browser backends, device and context recovery).

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

[Project](https://github.com/users/dosgr/projects/1)

| Version | Codename | Objective |
|---|---|---|
| v0.1.0-alpha | Genesis P2P | Decentralized Computing Core |
| v0.2.0-alpha | GPU Swarm | Real GPU Computing |
| v0.3.0-alpha | Connect | Global Internet P2P Connectivity |
| v0.4.0-alpha | Everywhere | Cross-platform Expansion |
| v0.5.0-alpha | Community | Community Computing Networks |
| v0.6.0-alpha | Exchange | Experimental Compute Economy |
| v0.7.0-alpha | Intelligence | Distributed AI & Machine Learning |
| v0.8.0-alpha | Science | Scientific & Research Computing |
| v0.9.0-beta | Global Network | Public Experimental Network |
| v1.0.0 | Genesis Stable | First Stable Release |

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
