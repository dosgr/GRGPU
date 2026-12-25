## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Private pretest based exclusively on v0.1.0-alpha.4 (9851dfb). No public release.

- Dedicated browser worker per activation with a verified tile, revision guard, four-second heartbeat, event-driven task delivery, bounded diagnostics and explicit restart.
- CPU, WebGPU and WebGL2 sharing, separate grants, remote engine filters, CPU verification and mixed scheduling. No automatic software switch. Existing both grants exclude WebGL2.
- Device/context loss and local communication failures have separate reasons. Background visibility no longer calls Pause. Redact Station endpoints in Test Center exports.
- Windows x64 cross-build only. Hardware GPU, RDP and Internet validation pending. Read [field guide and QA](PRETEST.txt) first. Prior release documentation and screenshots below are historical.

---

# GRGPU ∞ · KNOWN LIMITATIONS

Trusted private testing only. Unsigned. No public infrastructure. GO-2024-3218 remains open.

v0.1.0-alpha.4 is published. Start in a fresh folder. Both computers need this same Alpha 4 build.

Owner test over the Internet, two computers:

- Computer A: Windows 10, AMD Ryzen 7 1700X, 16 threads, 23.9 GiB RAM, NVIDIA GeForce GT 730 4 GB VRAM.
- Computer B: Windows 11 in VirtualBox on a remote Linux server, 6 CPU threads, 32 GB RAM.
- Successful: Internet connection, Relay, bidirectional CPU sharing, remote jobs, result verification, PNG return and sharing permissions.
- Both directions completed 16/16 tiles, about 8.6 tiles/sec, in about 1.86 seconds.
- On computer A, WebGPU sharing auto-paused and the interface labeled it “Σε παύση · WEBGPU manual”. CPU sharing is the verified remote path in this version.

Linux x64 was also tested here with separate processes, including two isolated network namespaces that could not reach each other directly and joined through a reachable Station using only the issuer ID and the connection code. The Windows packages in this release were rebuilt from the Alpha 4 source. This publication environment ran Linux x64. Other client targets were cross-built.

Limits that software cannot remove automatically:

- Both computers need a path that already works: same LAN, a forwarded TCP port, or a Station that the other computer can reach. CGNAT without such a Station still needs that reachable relay.
- STUN learns a public IPv4 address. It does not open a port. In the earlier local pretest, STUN/UDP did not answer, so the public IP stayed unknown and the NAT label stayed estimated unless a local address already showed the class.
- A successful dial from the same computer confirms the local listener only.
- Windows may ask before allowing inbound connections. GRGPU does not accept that prompt and does not change the firewall or router silently.
- UPnP and NAT-PMP work only when the router allows them and only after consent.
- The short code works only when both computers can already query the same Station. The first connection uses the full connection code, which carries the Station card and must stay private.
- The Copy button places the ID and a labeled code on the clipboard. The Connect code field accepts the code itself. Paste the code without the ID label or the short-code label.
- Alpha 4 invitations include the issuer ID. Both computers need the same Alpha 4 build. An older client already running is refused instead of being reused.
- Hole punching is attempted by the private libp2p host. It is not guaranteed across every NAT. Relay remains the fallback.
- WebGPU sharing on the tested GT 730 auto-paused and was shown as manual. Do not treat WebGPU sharing as a verified remote path in this version. WebGL2 remains a local test.
- No automatic public reachability proof, friendly lookup without infrastructure, native mobile service or real GPU pool.
- Windows Server remains untested as a deployment. The remote Windows 11 computer in the owner test ran inside VirtualBox.

Only Mandelbrot integer rendering. Full CPU recomputation costs time. No CUDA, ROCm, AI, NPU, arbitrary tasks, autonomous web peer, per-peer power quotas or public network. Sensor coverage varies. GPU duty approximates time, never a hard utilization cap. Wh estimates cover provider work only. No driver installation. UI uses an installed browser.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
