# GRGPU ∞ · Master Architecture

Status date: 2026-12-26. Product version in progress: `0.1.0-alpha.6b`. Protocol: `0.6a`. This is not a stable release.

This document is the current overall architecture. It keeps the approved studies and states what is implemented, what is only studied, and what must happen before the two real Genesis nodes are installed.

The historical specification `GRGPU-MASTER-ARCHITECTURE-SPECIFICATION.md` remains the long-range reference through Stable 1.0. Published alpha.5b, its tag, and its release assets stay unchanged.

Status words: **ALREADY IMPLEMENTED**, **VERIFIED**, **EXPERIMENTAL**, **PROPOSED**, **PLANNED**, **NOT TESTED**, **NOT SUPPORTED**.

## 1. Current priority

Finish and stabilize alpha.6a so the two real Genesis nodes can be installed afterward and full Internet tests can start.

Do not implement, in this phase:

- Agent Ecosystem
- Web Client
- Web Widget
- Corporate compute donation

Those studies are approved as the basis for later development. They are not current code.

## 2. Approved studies, kept unchanged

| Study | Files | Status |
|---|---|---|
| Agent ecosystem | `GRGPU-AGENT-ARCHITECTURE.md`, `GRGPU-AGENT-ARCHITECTURE.el.md`, `GRGPU-AGENT-UI-MOCKUP.html` | PROPOSED |
| Compute donation | `GRGPU-COMPUTE-DONATION.md`, `GRGPU-COMPUTE-DONATION.el.md` | PROPOSED |
| Corporate participation | `GRGPU-CORPORATE-PARTICIPATION.md`, `GRGPU-CORPORATE-PARTICIPATION.el.md` | PROPOSED |
| Sponsors and supporters | `GRGPU-SUPPORT-AND-SPONSORS.md`, `GRGPU-SUPPORT-AND-SPONSORS.el.md` | PROPOSED |
| Web Client | `GRGPU-WEB-ARCHITECTURE.md`, `GRGPU-WEB-ARCHITECTURE.el.md`, `GRGPU-WEB-UI-MOCKUP.html` | PROPOSED |
| Web Widget | `GRGPU-WEB-WIDGET.md`, `GRGPU-WEB-WIDGET.el.md` | PROPOSED |

Conclusions that still govern the next install:

- The two Genesis nodes can be installed for the alpha.6a Internet test without a Web Client and without an agent runtime.
- A browser cannot dial Genesis TLS 1.3 on TCP 7741. A later Web Gateway, if built, must stay optional and must not become a mandatory central service.
- Agents, cloud controllers, and corporate donors cannot use the current stdio MCP or loopback developer API as a public interface.
- Sharing stays off until the owner of the computer explicitly allows it.
- Credits stay experimental, non-transferable, and without cash value. The mandatory 1% applies only to compute the user offers while sharing is on.

## 3. What alpha.6a already is

One Go binary, `grgpu`, serves the desktop client and the infrastructure roles.

| Part | Status |
|---|---|
| Desktop dashboard on `127.0.0.1` | ALREADY IMPLEMENTED |
| Local API with session token, Origin check | ALREADY IMPLEMENTED |
| Identity and one Recovery QR per identity | ALREADY IMPLEMENTED |
| Jobs: Mandelbrot, Monte Carlo, image, audio, matrix | ALREADY IMPLEMENTED, some workloads EXPERIMENTAL |
| CPU, WebGPU, WebGL2 backends | ALREADY IMPLEMENTED. Physical GPU remains unconfirmed until the owner tests real hardware |
| Genesis mesh, TLS 1.3, TCP 7741 | ALREADY IMPLEMENTED. Real Internet path NOT TESTED |
| Health on `127.0.0.1:7742` | ALREADY IMPLEMENTED |
| UDP 7743 LAN beacon only | ALREADY IMPLEMENTED |
| Signed registry refresh | ALREADY IMPLEMENTED. Embedded registry is empty |
| Developer pairing, remote TestLab, stdio MCP | ALREADY IMPLEMENTED for the private test path |
| Experimental credits and mandatory 1% while sharing | EXPERIMENTAL |
| Windows x64 portable client | Built. Owner execution of this new build is NOT TESTED here |
| Linux x64 infrastructure package | Built and started as a local process. Real server install NOT TESTED |

Genesis nodes of the same operator help relay, discovery, storage, and sync. They are not independent Byzantine validators.

## 4. alpha.6a stabilization in this build

These items were approved and implemented for the stable alpha.6a build:

1. Stop tests revokes local test authorizations and sends an authenticated stop to remote test nodes that answer. The dashboard asks for confirmation and then shows the result.
2. Recovery accepts pasted text, a PNG file, and drag and drop. A Developer Pairing payload is rejected as Recovery.
3. Help opens in the dashboard language.
4. Developer Pairing can be accepted in the dashboard by paste, PNG, or drag and drop. The token is not displayed.
5. A browser adapter name is reported as `name-reported`. The UI says the physical GPU is unconfirmed. A pixel check is not treated as proof of a physical adapter.
6. Previous fixes stay covered by the Go regression tests.
7. Windows client and Linux infrastructure are built from the same source and protocol. Windows execution is a separate pending test.
8. A safe procedure exists for later Recovery and remote TestLab tests by the owner.
9. A safe procedure exists for a future production registry authority key under the owner's exclusive control.

Remote stop requires the grant MAC. An unauthenticated stop is rejected. If a remote node does not answer, its grant remains until it receives the stop or the grant expires. The dashboard reports that case.

## 5. Trust and keys

The current embedded registry authority public key is:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

This is the existing test authority for the private Genesis trial. The private seed stays offline, out of the repository, and out of the server package.

A future production authority key must be created only by the owner, offline, and only when the owner decides to replace the test authority. See `GRGPU-PRODUCTION-REGISTRY-KEY.md`.

The Recovery QR is the only identity recovery method. Anyone who has it controls the identity. It must not be pasted into chat, logs, tickets, or screenshots that leave the owner's computer.

## 6. Network boundary for the next install

When the owner later approves installation:

- TCP 7741 is the only port Genesis nodes need from the Internet.
- TCP 7742 stays on localhost.
- UDP 7743 is LAN only.
- Windows Test Nodes and the Cursor controller make outbound connections to TCP 7741. They do not need an inbound management port.
- Public Genesis addresses are written into the registry only after the real servers exist. This architecture does not invent those addresses.

No firewall change, server install, domain purchase, push, or release is part of this build.

## 6b. alpha.6b local additions

**EXPERIMENTAL**, local only:

- Invitation pairing tries the direct path, then the existing Station path, then Genesis relay. A failed direct dial does not stop the relay path.
- Same-Genesis and cross-Genesis relay were tested with local station-only clients. That test is not a real Internet test.
- Public names are GENESIS 01 ∞ and GENESIS 02 ∞. Connection endpoints are not shown on the main dashboard.
- Presence records are signed, expire, and default to private. A public record does not grant compute.
- The explorer labels its counts partial. Missing measurements stay Unknown or Unavailable.
- Financial support reuses the enabled PYTHAGORAS destinations. Sponsors stay empty until the owner approves names.
- No new public port was opened. The installed Genesis nodes were not changed.

## 7. Later work, not started

After the alpha.6a Internet tests, and only with a later approval:

- Optional Web Gateway and Web Client, as studied.
- Optional Web Widget with explicit share consent.
- Agent interfaces that do not weaken identity, pairing, or the prohibition on remote shell.
- Corporate donation and sponsor records that stay separate from compute authority.
- Production registry authority, if the owner decides the test authority must be replaced before wider distribution.

## 8. Related procedures

- Greek Genesis install guide: `GENESIS_INSTALL.el.md`
- Safe Recovery and remote TestLab tests: `GRGPU-SAFE-RECOVERY-AND-TESTLAB.md`
- Production registry authority: `GRGPU-PRODUCTION-REGISTRY-KEY.md`
- Roadmap: `ROADMAP.md`
