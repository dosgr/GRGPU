[English](README.md) · [Ελληνικά](README.el.md) · [Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.2)

# GRGPU ∞ v0.1.0-alpha.2 — Connectivity, Community Infrastructure & Usability Update

**Experimental Developer Preview · Pre-release**

Render an image with a friend. One agent can request and supply work at the same time. Private groups, local decisions, zero direct-sharing fees. No account or central scheduler.

Private Station with Relay, Rendezvous and Bundle roles, invitation diagnostics, direct-first routing, fallback between trusted cards, CPU swarm recovery and live participation. Start in a fresh folder.

[Quick Start](QUICK_START.md) · [Server](SERVER.md) · [Portable](PORTABLE.md) · [Windows Server](WINDOWS_SERVER.md) · [Docker](DOCKER.md) · [Relay](RELAY.md) · [Rendezvous](RENDEZVOUS.md) · [Infrastructure](INFRASTRUCTURE.md) · [Networking](NETWORKING.md) · [Nat Traversal](NAT_TRAVERSAL.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Privacy](PRIVACY.md) · [Architecture](ARCHITECTURE.md) · [Protocol](PROTOCOL.md) · [Distributed](DISTRIBUTED.md) · [Benchmarks](BENCHMARKS.md) · [Known Limitations](KNOWN_LIMITATIONS.md) · [Infrastructure Contributors](INFRASTRUCTURE_CONTRIBUTORS.md)

![Station](docs/station.png)

Only Mandelbrot integer rendering. Full CPU recomputation costs time. No CUDA, ROCm, AI, NPU, arbitrary tasks, autonomous web peer, per-peer power quotas or public network. Sensor coverage varies. GPU duty approximates time, never a hard utilization cap. Wh estimates cover provider work only. No driver installation. No physical GPU, second computer, real LAN, WAN, NAT or sustained thermal testing here. Use direct TCP or shared Station relay. DHT advisory in SECURITY.md. UI uses an installed browser.

Linux x64 CPU verified. Windows x64/ARM64, macOS Intel/Apple Silicon and Linux ARM64 compile only. WebGPU experimental, WebGL2 local test only. Driver version requires manual review. See docs/hardware.json. Community records require human review of version, backend, hardware, units and consent, then a pull request. Self-reports remain distinct from reproduced results.

Unsigned downloads. Start with DEMO-CPU.bat or ./demo.sh.

![Genesis](docs/english.png)

1. Start separate installations on A and B on one trusted IPv4 LAN. Never copy data between machines. Compare My GRGPU ID over a second trusted channel.
2. A chooses Invite, enters B’s full ID, sets 15 minutes and creates a ticket. Send the link privately or transfer its QR with a trusted reader. Leave A running. No public rendezvous or automatic URI handler. A short ID alone cannot connect.
3. B chooses Connect, pastes and confirms. The agent restarts with sharing off. Look for each other in Peers. If pairing fails, check isolation, firewall and address reachability. Pairing uses a separate temporary TCP port. Generate a fresh ticket. Advanced can retract an unused one.
4. A opens Peer permissions, verifies B’s full ID, selects Grant, cpu, 15 minutes, Apply. Select CPU, 10–50% duty, realistic watts and Wh. Start and confirm. B chooses New job → 256 pixels → 128 iterations → Submit. Inspect verified rows, history and PNG. Reverse the grant and repeat in the opposite direction. Both may run at once.
5. For a swarm invite C separately. A and C grant B and start. Let B run 1024 pixels. Compare the providers in Outgoing. The requester chooses eligible members automatically. To restrict to one provider leave only that provider active.
6. Pause stops local supply until Resume. Stop cancels supply and pending invitation. Revoke removes a grant. Block denies compute. Grants survive Stop until expiry. Neither action removes a known group key. To exclude a member form a new group and re-invite only retained peers. Quit also ends requests. No commission.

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
