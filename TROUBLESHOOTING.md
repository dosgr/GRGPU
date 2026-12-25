# GRGPU ∞ · TROUBLESHOOTING · v0.1.0-alpha.5b

Symptom | Check
---|---
Station Offline | Check process, listener, advertised IP/DNS, TCP port and firewall at every hop. Restart rotates access. Replace stale cards on both PCs. Cards last at most seven days.
ROUTE / Issuer unreachable | Keep issuer open. Check both ends have the same valid card. Test from another network. Check upstream NAT, VirtualBox and host versus guest port. An internal listener is insufficient.
Ticket withdrawn / USED / EXPIRED | A later ticket, Stop or withdrawal can invalidate the first one. Check clocks, target ID and lifetime. Use a fresh full invitation once without labels.
Pairing reconnecting | Wait for the route to re-register. Avoid repeated issuance. If it persists check Station limits and re-import the new card on the host as well.
Online / 0 peers | Online only confirms infrastructure response. Verify matching Swarm IDs. If different, verify identities and pair into the intended group. Rejoining changes membership.
Relay / NAT | Use relay or bundle, not discovery alone. Check quotas, public port and both outbound paths. With CGNAT use another approved reachable Station. Do not disable the firewall.
Unauthorized / no provider | Check exact Peer ID, block list, grant lifetime, matching engine and provider On. Review busy state, requester filter and duty. Legacy both excludes WebGL2.
unsupported / shader / mismatch | Run the selected local check in a supported browser. Inspect adapter and driver. Stop after mismatch. Select the other backend manually and renew permission if appropriate.
software / unconfirmed | Check the active adapter, VM or RDP session and acceleration settings. Decline software for hardware testing. Record the observed class.
heartbeat-timeout / local-api | A four-second heartbeat lapse can indicate a frozen or closed local worker. Inspect JSON, return to the local window and Resume. This alone cannot diagnose Internet loss.
device-lost / context-lost | WebGPU device or WebGL2 context was lost. After sleep or RDP check adapter again. Resume reprobes. If repeated, Stop, export and retest locally.
manual / thermal / energy | Manual indicates explicit pause. For automatic pauses inspect the reason and sensor availability. Check cooling and UTC budget. Keep safeguards enabled.
Offline / restart | Close stale tabs. Quit the old process from its own directory, relaunch one copy and use its new local window. Reuse the same private data directory on the same machine. Refresh Station cards before re-pairing.


Test Center runs selected checks and may submit small tasks. Export GPU diagnostics to JSON before restarting. Inspect timestamps, code, engine, worker, heartbeat, job state and visibility. Review local exports and redact them before sharing. Never publish IPs, IDs, keys, cards, session URLs, temporary codes or data folders. Relay operators see traffic metadata. External STUN servers may observe the source of requests. Read [Security](SECURITY.md) and [Limitations](KNOWN_LIMITATIONS.md).

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
