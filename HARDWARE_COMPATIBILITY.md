# GRGPU ∞ · HARDWARE COMPATIBILITY · v0.1.0-alpha.5b

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

## Owner field test · Two Windows PCs over the Internet · private Station Bundle · Relay E2E

A provided WebGPU at 50% duty on Windows 10 x64, Ryzen 7 1700X (8 cores, 16 threads), 24 GB RAM and NVIDIA GeForce GT 730 4 GB. B requested work on Windows 11 x64 in VirtualBox on a dedicated Linux host, 6 CPU threads, 32 GB RAM, Microsoft Basic Display Adapter, NAT and TCP port forwarding. Peer and resource discovery, WebGPU permission, remote assignment, tile checks, PNG return and reconnection succeeded. WebGPU stayed enabled after completion.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

No elapsed time was reported for the second job. These are owner results on the named installation. They are separate from Linux Chromium SwiftShader software automation (42 jobs in 67.2 s, forced Relay, both browser backends, device and context recovery).


1. Confirm alpha.5b on both PCs. Inspect CPU, threads, RAM, display adapters and sensor readings. A missing value does not mean zero power. Compare inventory with the operating system.
2. Select New job → Local CPU only → 256 × 256 at 128 iterations. Expect eight verified tiles. Sharing stays off.
3. Run Test WebGPU and Test WebGL2 separately on the provider. Browser and driver support are required. WebGL2 uses OffscreenCanvas in a worker. PASS verifies sample pixels. Hardware-reported is a browser hint. Check the actual adapter and activity in Task Manager. Software, SwiftShader and WARP indicate software rendering. Unconfirmed means acceleration is uncertain. Decline the extra confirmation when testing physical hardware. Do not enable unsafe flags.

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
