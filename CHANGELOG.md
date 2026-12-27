# GRGPU ∞ · v0.1.0-alpha.6d · CHANGELOG

[6d release notes / Σημειώσεις 6d](CHANGELOG-6d.md)

6c unified remote dispatch and job history. 6d improves private peer discovery, refreshes provider permissions and exports per-block relay evidence.

Η 6c ενοποίησε την ανάθεση και το ιστορικό. Η 6d βελτιώνει την ανακάλυψη, ανανεώνει τις άδειες παρόχων και εξάγει στοιχεία relay ανά τμήμα.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

## v0.1.0-alpha.6b · Genesis relay, Network Explorer, and support footer

Experimental local build. Not a stable release. Published alpha.5b is unchanged.

- Invitation pairing can use Genesis relay after a failed direct path. Local station-only tests passed on one Genesis and across two Genesis. Real Internet client-to-client through the installed Genesis nodes is not confirmed, because those servers were not upgraded.
- Public screens name the infrastructure GENESIS 01 ∞ and GENESIS 02 ∞.
- Network Explorer shows a partial directory. Presence defaults to private. A public listing does not grant compute.
- Support footer reuses the existing Bitcoin, Revolut, and Facebook destinations. PayPal stays disabled. Sponsors stay empty.
- Voluntary donation start, pause, and stop stay separate from the mandatory 1%.

## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.

## Owner field test · Two Windows PCs over the Internet · private Station Bundle · Relay E2E

A provided WebGPU at 50% duty on Windows 10 x64, Ryzen 7 1700X (8 cores, 16 threads), 24 GB RAM and NVIDIA GeForce GT 730 4 GB. B requested work on Windows 11 x64 in VirtualBox on a dedicated Linux host, 6 CPU threads, 32 GB RAM, Microsoft Basic Display Adapter, NAT and TCP port forwarding. Peer and resource discovery, WebGPU permission, remote assignment, tile checks, PNG return and reconnection succeeded. WebGPU stayed enabled after completion.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

No elapsed time was reported for the second job. These are owner results on the named installation. They are separate from Linux Chromium SwiftShader software automation (42 jobs in 67.2 s, forced Relay, both browser backends, device and context recovery).

Remote WebGL2 now supports verified tiles. Explicit render requests and results use Info.Engine. Existing both grants cover CPU and WebGPU only. Use webgl2 or all for WebGL2. Use the same version on both ends. See the manual for current behavior. Earlier notes below are historical.

- Dedicated browser worker per activation with a verified tile, revision guard, four-second heartbeat, event-driven task delivery, bounded diagnostics and explicit restart.
- CPU, WebGPU and WebGL2 sharing, separate grants, remote engine filters, CPU verification and mixed scheduling. No automatic software switch. Existing both grants exclude WebGL2.
- Device/context loss and local communication failures have separate reasons. Background visibility no longer calls Pause. Redact Station endpoints in Test Center exports.
v0.1.0-alpha.4 · Simplified connectivity. Published. The main screen shows your ID. Connection code creates a temporary code, finds a local Station card automatically, and can start private infrastructure on this computer from the GUI. The other computer connects with that ID and code. The code carries the Station card when one is available. Direct and LAN paths are tried before Relay. A short code works when both computers can already reach the same Station. Infrastructure Center can choose a fixed port, show the detected public IP, check the listener, copy the link and report start errors. Saving a card adds it and keeps the cards already stored. A failed STUN lookup is cached so peer checks are not blocked on every refresh. Start in a fresh folder. Use the same Alpha 4 build on both computers.

The owner tested two Windows computers over the Internet. Computer A: Windows 10, AMD Ryzen 7 1700X, 16 threads, 23.9 GiB RAM, NVIDIA GeForce GT 730 4 GB. Computer B: Windows 11 in VirtualBox on a remote Linux server, 6 CPU threads, 32 GB RAM. Successful: Internet connection, Relay, bidirectional CPU sharing, remote jobs, result verification, PNG return and sharing permissions. Both directions completed 16/16 tiles, about 8.6 tiles/sec, in about 1.86 seconds. WebGPU sharing on the GT 730 auto-paused and was labeled “Σε παύση · WEBGPU manual”. The Copy button places the ID and a labeled code on the clipboard; the Connect code field accepts the code itself.

v0.1.0-alpha.3 · Zero-configuration connectivity. Station cards carry a signed candidate list. The host prefers a user-advertised address, then a STUN-mapped IPv4 address, then an opted-in UPnP or NAT-PMP mapping, then local addresses. Each started Station probes its listener and labels NAT as confirmed or estimated. Invitations carry saved Station cards, try direct routes first, then the first Relay that answers. Network diagnostics show the NAT class, reachability probe, candidates, tried paths and reconnect backoff. Start in a fresh folder. Cards issued by alpha.3 include Candidates and need an alpha.3 client. This build is for private testing and is not an official GitHub release.

v0.1.0-alpha.2 · Private Station with Relay, Rendezvous and Bundle roles, invitation diagnostics, direct-first routing, fallback between trusted cards, CPU swarm recovery and live participation. Start in a fresh folder.

v0.1.0-alpha.1 · Private P2P, bounded CPU rendering, experimental WebGPU, pairing tickets, permissions, Test Center and manual exports. Use fresh data folders for this preview.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
