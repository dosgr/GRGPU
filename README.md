## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Private pretest based exclusively on v0.1.0-alpha.4 (9851dfb). No public release.

- Dedicated browser worker per activation with a verified tile, revision guard, four-second heartbeat, event-driven task delivery, bounded diagnostics and explicit restart.
- CPU, WebGPU and WebGL2 sharing, separate grants, remote engine filters, CPU verification and mixed scheduling. No automatic software switch. Existing both grants exclude WebGL2.
- Device/context loss and local communication failures have separate reasons. Background visibility no longer calls Pause. Redact Station endpoints in Test Center exports.
- Windows x64 cross-build only. Hardware GPU, RDP and Internet validation pending. Read [field guide and QA](PRETEST.txt) first. Prior release documentation and screenshots below are historical.

---

[English](README.md) · [Ελληνικά](README.el.md) · [Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.4)

# GRGPU ∞ v0.1.0-alpha.4 — Simplified Connectivity

**Experimental Developer Preview · Pre-release**

Render an image with a friend. One agent can request and supply work at the same time. Private groups, local decisions, zero direct-sharing fees. No account or central scheduler.

Alpha 4 keeps private Station roles and simplifies connection to an ID and a temporary code. The client finds a local Station card, can start private infrastructure from the GUI, and puts the infrastructure details inside the connection code. Direct paths stay preferred. Start in a fresh folder. Published downloads are v0.1.0-alpha.4.

The owner connected two Windows computers over the Internet. Computer A ran Windows 10 on an AMD Ryzen 7 1700X. Computer B ran Windows 11 in VirtualBox on a remote Linux server. Internet connection, Relay, bidirectional CPU sharing, remote jobs, result verification, PNG return and sharing permissions succeeded. Both directions completed 16/16 tiles, about 8.6 tiles/sec, in about 1.86 seconds. On the GT 730, WebGPU sharing auto-paused and the interface labeled it “Σε παύση · WEBGPU manual”. See [Known Limitations](KNOWN_LIMITATIONS.md).

[Quick Start](QUICK_START.md) · [Server](SERVER.md) · [Portable](PORTABLE.md) · [Windows Server](WINDOWS_SERVER.md) · [Docker](DOCKER.md) · [Relay](RELAY.md) · [Rendezvous](RENDEZVOUS.md) · [Infrastructure](INFRASTRUCTURE.md) · [Networking](NETWORKING.md) · [Nat Traversal](NAT_TRAVERSAL.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Privacy](PRIVACY.md) · [Architecture](ARCHITECTURE.md) · [Protocol](PROTOCOL.md) · [Distributed](DISTRIBUTED.md) · [Benchmarks](BENCHMARKS.md) · [Known Limitations](KNOWN_LIMITATIONS.md) · [Infrastructure Contributors](INFRASTRUCTURE_CONTRIBUTORS.md)

![Station](docs/station.png)

Only Mandelbrot integer rendering. Full CPU recomputation costs time. No CUDA, ROCm, AI, NPU, arbitrary tasks, autonomous web peer, per-peer power quotas or public network. Sensor coverage varies. GPU duty approximates time, never a hard utilization cap. Wh estimates cover provider work only. No driver installation. This publication environment did not run a second physical computer. The owner’s Internet test is recorded above. DHT advisory in SECURITY.md. UI uses an installed browser.

Linux x64 CPU verified here. The owner verified Windows 10 and Windows 11 CPU sharing over the Internet. Windows ARM64, macOS Intel/Apple Silicon and Linux ARM64 compile only. WebGPU experimental. WebGPU sharing on the tested GT 730 auto-paused. WebGL2 local test only. Driver version requires manual review. See docs/hardware.json. Community records require human review of version, backend, hardware, units and consent, then a pull request. Self-reports remain distinct from reproduced results.

Unsigned downloads. Start with DEMO-CPU.bat or ./demo.sh.

![Genesis](docs/english.png)

1. Extract the client to a new private folder. Run START.bat on Windows or ./start.sh on Unix. The main screen shows your GRGPU ID. Sharing stays off. Never copy the data folder between computers.
2. On the computer that can host, or on either computer when a reachable Station already exists, choose Connection code → Create. Copy the ID and the code separately and send them privately. The Copy button also places labels on the clipboard. The Connect code field accepts the code itself. A first connection needs the full code. A short code works after both computers can reach the same Station.
3. On the other computer choose Connect, enter the ID and the code, then Connect. Allow up to 30 seconds. GRGPU tries LAN and a direct path first, then Relay. Both computers must run Alpha 4. If Windows asks to allow the app on the network, that choice stays yours.
4. After both sides show the peer, approve the full ID under Peer permissions and press Start only if you want to share compute. A connection code does not grant sharing. Grant CPU, set limits, submit a job, and inspect verified rows and the PNG. Reverse the grant to test the other direction.
5. For a swarm, connect each extra computer with its own ID and code, then grant the requester. The requester chooses eligible members automatically.
6. Pause stops local supply until Resume. Stop cancels supply. Revoke removes a grant. Block denies compute. Grants survive Stop until expiry. Quit ends both roles. Stop a Station you started separately. Never post IDs, codes, cards or session URLs. No commission.

Each agent owns both roles. Go embeds the local UI. mesh.go handles discovery, access.go pairs devices, api.go enforces local sessions, hardware.go monitors limits, work.go schedules, renders and verifies. Optional relays carry ciphertext. The website can disappear without stopping existing peers.

```mermaid
flowchart TD
 A[Requester] --> B[Local tile queue]
 D[mDNS / PEX / private DHT] --> B
 B --> C[Provider A ACL]
 B --> E[Provider B ACL]
 C --> F[CPU or WebGPU]
 E --> G[CPU or WebGPU]
 G --> H[CPU verification]
 F --> H
 H -->|retry| B
 H -->|verified| I[PNG and optional test credits]
```

[INSTALL](INSTALL.md) · [DIRECT SHARING](DIRECT_SHARING.md) · [ARCHITECTURE](ARCHITECTURE.md) · [SECURITY](SECURITY.md) · [PRIVACY](PRIVACY.md) · [KNOWN LIMITATIONS](KNOWN_LIMITATIONS.md) · [BUILD](BUILD.md) · [TESTING](TESTING.md) · [BENCHMARKS](BENCHMARKS.md) · [HARDWARE COMPATIBILITY](HARDWARE_COMPATIBILITY.md) · [COMMUNITY FEEDBACK](COMMUNITY_FEEDBACK.md) · [ROADMAP](ROADMAP.md) · [EXCHANGE](EXCHANGE.md) · [FAQ](FAQ.md) · [CONTRIBUTING](CONTRIBUTING.md) · [CODE OF CONDUCT](CODE_OF_CONDUCT.md) · [CONTRIBUTORS](CONTRIBUTORS.md) · [CHANGELOG](CHANGELOG.md) · [PROTOCOL](PROTOCOL.md) · [THIRD PARTY NOTICES](THIRD_PARTY_NOTICES.md)

Developers, researchers, gamers, Linux and AI users, translators and GPU owners are welcome. Reproduce in a private group. Open a focused issue or pull request with platform, consent, tests and provenance. Keep code AGPL-3.0-only and original content CC BY-SA 4.0. No secrets or unreviewed binaries.

Direct, personal, family, donated, community and independent exchanges or forks incur zero GRGPU commission. Credits are optional local test counters. No wallets, cash or cryptocurrency. The future optional official Exchange proposes 99% provider and 1% operations before taxes and external charges. This split concerns transaction value only. Economic and legal review pending.

**GRGPU ∞ — Global Resources GPU**

**The BitTorrent of Computing Power.**

Original concept, design and development by Lykourgos Kekempanos (Λυκ) | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Created with the assistance of GPT.

Created in Greece. Open to the world.

Ιδέα & δημιουργία: Λυκούργος Κεκεμπάνος | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Με τη συνδρομή της τεχνητής νοημοσύνης GPT.

Δημιουργήθηκε στην Ελλάδα. Ανοιχτό σε όλο τον κόσμο.

(ↄ) [Copyleft](https://en.wikipedia.org/wiki/Copyleft) 2026–2027 — [AGPL v3](https://www.gnu.org/licenses/agpl-3.0.html) / Λυκ · [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)

[🔗 GitHub GRGPU](https://github.com/dosgr/GRGPU)

🇬🇷 Born in Greece. Powered by the World. 🌍

Computing Power Without Borders.

Your GPU. Your Power. Your Freedom.

Share with a friend. Share with a community. Share with the world.

99% Yours. 1% Ours. 100% Open Source.

[Exchange](EXCHANGE.md)
