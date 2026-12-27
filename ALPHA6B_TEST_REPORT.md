# GRGPU ∞ · alpha.6b test report

Date: 2026-12-26. Environment: Linux x64 cloud workspace. This is not a stable release.

Local software tests, local browser checks, and real Internet observations are separated below. A local pass is not an owner Windows result.

## Routing cause

The earlier Windows failure `ROUTE — Issuer unreachable or ticket withdrawn` happened because invitation pairing used only a direct libp2p dial and the legacy Station card. Both test PCs were behind NAT. The direct dial aimed at a private address. Genesis registration alone did not carry the invitation.

This build adds Genesis relay operations. Pairing still tries the direct path first. If that path fails, the client uses Genesis relay. Installed Genesis nodes that still run alpha.6a ignore the new operations, so the real Internet client-to-client path stays blocked until the owner upgrades those servers. This build did not upgrade them.

## Results

| Check | Result | Class |
|---|---|---|
| `go test -mod=vendor -trimpath .` | PASS | Local software test, Linux x64 |
| `go test -mod=vendor ./infra` | PASS | Local software test |
| Station-only pairing through one local Genesis | PASS | Local simulated NAT |
| Station-only pairing across two local Genesis | PASS | Local simulated NAT |
| Public presence listed, private presence removed | PASS | Local Genesis |
| Friends-only presence hidden from a stranger | PASS | Local Genesis |
| Duplicate device counted once, fake signature rejected | PASS | Local Genesis |
| Expired presence rejected | PASS | Unit test |
| Presence sync from one local Genesis to another | PASS | Local Genesis mesh |
| Unsigned connect request rejected, signed request stored without a resource grant | PASS | Local Genesis |
| Donation start without consent rejected | PASS | Local client API |
| Donation start, pause, and stop | PASS | Local client API |
| Mandatory 1% remains locked | PASS | Unit test |
| Public Genesis name hides hosting name and endpoint | PASS | Unit test |
| Support destinations match the PYTHAGORAS configuration | PASS | Unit test |
| Bitcoin, Revolut, and Facebook QR payloads | PASS | Local QR decode |
| PayPal remains disabled | PASS | Unit test |
| Sponsors list empty | PASS | Unit test |
| Presence settings persist on disk | PASS | Unit test |
| Dashboard explorer, support cards, copy confirmation, Greek and English, light and dark, mobile stack | PASS | Local browser, Linux |
| Public dashboard HTML omits hosting names and the two Genesis IPs | PASS | Local HTTP check |
| This workspace reached GENESIS 02 ∞ and showed it online | WARNING | Environment observation, not an owner test |
| This workspace showed GENESIS 01 ∞ unreachable | WARNING | Environment observation, not an owner test |
| Real Windows client-to-client through the installed Genesis nodes | NOT TESTED | Servers were not upgraded |
| Real distributed job through those nodes | NOT TESTED | Requires the owner machines and upgraded Genesis |
| Windows client launch | NOT TESTED | Cross-compiled only |
| Production registry authority key | NOT TESTED | Owner must create it before official distribution |
| Public website API | PLANNED | No new public port was opened |
| Scheduled donation, idle-only donation, corporate dashboard | PLANNED | Not in this build |
| Complete global census, Sybil resistance | EXPERIMENTAL | Signed presence is not proof of a separate physical computer |

## Owner decisions still required

- Approve sequential Genesis upgrades that keep each `node.seed`.
- Create the production registry signing key. Do not use the development key as the production key.
- Confirm real Windows client-to-client and distributed work after that upgrade.
- Approve any public sponsor names before they are listed.
