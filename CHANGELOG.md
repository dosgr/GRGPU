# GRGPU ∞ · CHANGELOG

## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Private pretest based exclusively on v0.1.0-alpha.4 (9851dfb). No public release.

- Dedicated browser worker per activation with a verified tile, revision guard, four-second heartbeat, event-driven task delivery, bounded diagnostics and explicit restart.
- CPU, WebGPU and WebGL2 sharing, separate grants, remote engine filters, CPU verification and mixed scheduling. No automatic software switch. Existing both grants exclude WebGL2.
- Device/context loss and local communication failures have separate reasons. Background visibility no longer calls Pause. Redact Station endpoints in Test Center exports.
- Windows x64 cross-build only. Hardware GPU, RDP and Internet validation pending. Read [field guide and QA](PRETEST.txt) first. Prior release documentation and screenshots below are historical.

v0.1.0-alpha.4 · Simplified connectivity. Published. The main screen shows your ID. Connection code creates a temporary code, finds a local Station card automatically, and can start private infrastructure on this computer from the GUI. The other computer connects with that ID and code. The code carries the Station card when one is available. Direct and LAN paths are tried before Relay. A short code works when both computers can already reach the same Station. Infrastructure Center can choose a fixed port, show the detected public IP, check the listener, copy the link and report start errors. Saving a card adds it and keeps the cards already stored. A failed STUN lookup is cached so peer checks are not blocked on every refresh. Start in a fresh folder. Use the same Alpha 4 build on both computers.

The owner tested two Windows computers over the Internet. Computer A: Windows 10, AMD Ryzen 7 1700X, 16 threads, 23.9 GiB RAM, NVIDIA GeForce GT 730 4 GB. Computer B: Windows 11 in VirtualBox on a remote Linux server, 6 CPU threads, 32 GB RAM. Successful: Internet connection, Relay, bidirectional CPU sharing, remote jobs, result verification, PNG return and sharing permissions. Both directions completed 16/16 tiles, about 8.6 tiles/sec, in about 1.86 seconds. WebGPU sharing on the GT 730 auto-paused and was labeled “Σε παύση · WEBGPU manual”. The Copy button places the ID and a labeled code on the clipboard; the Connect code field accepts the code itself.

v0.1.0-alpha.3 · Zero-configuration connectivity. Station cards carry a signed candidate list. The host prefers a user-advertised address, then a STUN-mapped IPv4 address, then an opted-in UPnP or NAT-PMP mapping, then local addresses. Each started Station probes its listener and labels NAT as confirmed or estimated. Invitations carry saved Station cards, try direct routes first, then the first Relay that answers. Network diagnostics show the NAT class, reachability probe, candidates, tried paths and reconnect backoff. Start in a fresh folder. Cards issued by alpha.3 include Candidates and need an alpha.3 client. This build is for private testing and is not an official GitHub release.

v0.1.0-alpha.2 · Private Station with Relay, Rendezvous and Bundle roles, invitation diagnostics, direct-first routing, fallback between trusted cards, CPU swarm recovery and live participation. Start in a fresh folder.

v0.1.0-alpha.1 · Private P2P, bounded CPU rendering, experimental WebGPU, pairing tickets, permissions, Test Center and manual exports. Use fresh data folders for this preview.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
