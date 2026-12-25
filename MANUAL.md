# GRGPU ∞ · User manual v0.1.0-alpha.5b

[Ελληνικά](MANUAL.el.md) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.5b) · [Troubleshooting](TROUBLESHOOTING.md)

A private group can render one Mandelbrot image together. The same client can provide and request work at once. Each requester schedules its own work. No account or central scheduler is required. This experimental build is for trusted participants only. There has been no complete independent security audit.

## Install and start

Use a private writable directory with space for extraction, history and PNGs, a recent browser for the local dashboard and a route to your peers. No minimum RAM or OS release has been certified. Obtain the correct archive and SHA256SUMS.txt. Binaries are unsigned. Compare the entire hash with a trusted copy before launch. Stop on any mismatch.

| Platform | Verification and launch |
|---|---|
| Windows x64 or ARM64 | PowerShell `Get-FileHash .\FILE.zip -Algorithm SHA256`. Extract all, open START.bat. DEMO-CPU.bat starts temporary local peers. |
| Linux x64 or ARM64 | `sha256sum FILE.tar.gz`, then `tar -xzf FILE.tar.gz`. Run `./start.sh` inside GRGPU. |
| macOS Intel or Apple Silicon | `shasum -a 256 FILE.tar.gz`. Extract and open START.command or run `./start.sh` in Terminal. Respect OS security controls. |

Replace FILE with the actual name. Quit the old client and back up its directory privately. Extract to a separate directory per device. Never copy data between machines. It contains identity, permissions, secrets and history. Empty data creates a new peer and requires pairing again. Keep the agent running. Closing the dashboard alone does not quit the node.

## First checks

1. Confirm alpha.5b on both PCs. Inspect CPU, threads, RAM, display adapters and sensor readings. A missing value does not mean zero power. Compare inventory with the operating system.
2. Select New job → Local CPU only → 256 × 256 at 128 iterations. Expect eight verified tiles. Sharing stays off.
3. Run Test WebGPU and Test WebGL2 separately on the provider. Browser and driver support are required. WebGL2 uses OffscreenCanvas in a worker. PASS verifies sample pixels. Hardware-reported is a browser hint. Check the actual adapter and activity in Task Manager. Software, SwiftShader and WARP indicate software rendering. Unconfirmed means acceleration is uncertain. Decline the extra confirmation when testing physical hardware. Do not enable unsafe flags.

## Identification and routing

| Term | Meaning |
|---|---|
| GRGPU Peer ID | Identity of one device. Verify through another trusted channel before granting access. |
| Swarm ID | Short label for the shared private group. It cannot grant membership or authorize work. |
| Short connection code | Temporary lookup when both parties can reach the same Rendezvous. |
| Full invitation | Private single-use pairing link such as `grgpu://invite/…`. Carries temporary secret and routing details. |
| Station card | Private infrastructure access such as `grgpu://station/…`. Neither group membership nor a compute grant. |
| Direct | Peers exchange data without a relay. |
| Rendezvous, Relay, Bundle | Peer discovery, forwarding an encrypted stream, or both roles in one Station. |

## LAN and private group

On a trusted LAN try the full invitation procedure below first. Check local access and avoid guest Wi-Fi with client isolation. Automatic discovery cannot enroll a stranger. Issue one invitation per new member. A direct connection can take priority even with a Station online.

## Internet and Relay

**In the tested setup, B hosted the Relay and imported its own Station card as well.** This workaround succeeded on alpha.4 and alpha.5b. It establishes neither a universal requirement nor a code defect. **Station Online only confirms that this client reaches that infrastructure. It does not confirm pairing or peer connectivity.**

### 1. On B, the infrastructure host

1. Open GRGPU → Infrastructure Center → Host private infrastructure. Choose bundle, a fixed TCP port such as 49917 and the reachable external address with port. Replace the illustrative `relay.example.org:49917` with your own authorized endpoint.
2. Verify permitted inbound TCP access. Behind NAT use an existing reachable route or approved forwarding from the external port to the Station's internal IP and port. Keep firewalls enabled. Restrict access to approved participants where possible.
3. For Windows under VirtualBox NAT on Linux check VM Settings → Network → NAT adapter → Advanced → Port Forwarding. Example TCP rule uses the intended host interface, host port 49917, guest private IP and guest port 49917. Check hosting-provider filters, Linux and Windows separately. A second upstream NAT needs its own route. Do not expose the loopback management interface.
4. UPnP and NAT-PMP require consent. Client port mapping and Station port mapping are distinct options. Under CGNAT or double NAT, mapping the nearest router alone may be insufficient. Use an approved reachable private Relay. STUN observation does not open a port.
5. Start hosting. Copy the complete Station card and transmit it privately. Check saved cards. Remove all clears active entries too. Use it only after privately preserving the ones you still need.
6. On B itself paste the new card into the import field and press Add cards. Reopen Infrastructure Center and confirm Online.

### 2. On A

Open Infrastructure Center, review obsolete entries, paste the exact same card and press Add cards. Verify Online and independently confirm the card's origin. If previously paired peers reconnect automatically, skip issuing a new invitation.

### 3. Pair and verify

Choose Connection code, a lifetime and the intended recipient ID where possible. Avoid starting a second host when one is already active. Create and privately send the ID and full invitation. Keep the issuer running. On the other PC choose Connect, enter the ID and paste just the code in its field without clipboard labels. Press Connect. After restart check the same Swarm ID and the other peer on each PC. For the reported topology look for Relay · E2E. Direct is a working route but does not demonstrate Relay use.

## Provide and request

1. On A select CPU, GPU — WebGPU or GPU — WebGL2. Set duty, thermal cap, assumed W and daily Wh budget. A 50% duty setting controls pacing and cannot guarantee utilization. The Wh estimate tracks provider work per UTC day. Missing temperature readings block computation when a thermal cap is active.
2. Review previous grants before Start. Start and confirm. Keep the GPU window open. In Peer permissions verify B, select Grant, the matching backend and a short duration such as 15 minutes. Apply. Legacy both covers CPU and WebGPU only. Use webgl2 or the explicit three-engine scope for WebGL2.
3. On B select New job, the specific engine and A as provider. Try 512 × 512 at 256 iterations. Submit. Inspect incoming work on A, outgoing work on B, 16/16 verified tiles and PNG output. B recomputes every 32-row tile on CPU before assembly and needs no GPU. Remote swarm may mix engines. Hybrid adds a local CPU lane.
4. Pause suspends supply. Resume reprobes a browser worker. Stop ends supply but does not revoke all grants. Revoke or block separately. Requester jobs have separate controls. Stop the Station separately when finished.

## Diagnostics and privacy

Test Center runs selected checks and may submit small tasks. Export GPU diagnostics to JSON before restarting. Inspect timestamps, code, engine, worker, heartbeat, job state and visibility. Review local exports and redact them before sharing. Never publish IPs, IDs, keys, cards, session URLs, temporary codes or data folders. Relay operators see traffic metadata. External STUN servers may observe the source of requests. Read [Security](SECURITY.md) and [Limitations](KNOWN_LIMITATIONS.md).

## FAQ

- **Online but zero peers?** Infrastructure responded. You still need membership and a working peer route. See [troubleshooting](TROUBLESHOOTING.md).
- **Always a new code?** No, if saved identities and group reconnect. After a Station restart refresh the card first.
- **Can I run my own program?** Only the built-in Mandelbrot workload is accepted. Test credits have no cash value.

[Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
