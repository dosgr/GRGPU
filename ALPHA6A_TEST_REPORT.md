# GRGPU ∞ · alpha.6a test report

Date: 2026-12-25. Environment: Linux x64 cloud workspace.

| Check | Result | Class |
|---|---|---|
| `go test -mod=vendor -trimpath .` | PASS | Software test, Linux x64 |
| Existing join regression | PASS | Local software test |
| Recovery create response omits the secret, QR available only before confirmation | PASS | Unit and local API |
| Contribution disable rejected, duplicate chunk counted once | PASS | Unit test |
| TestLab allowlisted smoke manifest | PASS | Local software test |
| Browser: launcher-independent UI, QR order, job picker, mandatory 1%, Greek and English help | PASS | Local browser, Linux |
| Matrix job from the dialog | PASS | Local browser, Linux |
| Physical NVIDIA GPU | NOT TESTED | Requires owner hardware |
| Windows client launch | NOT TESTED | Cross-compiled only |
| Owner Internet path between two Windows PCs | NOT TESTED | Requires owner machines |
| Genesis 01 and Genesis 02 on the owner's Linux servers | NOT TESTED | Install not approved |
| Cursor connection to owner test nodes | NOT TESTED | No route from this environment |
| Two local infrastructure nodes, client status, protocol reject | PASS | Local software test |
| Developer pairing, revoke, shell rejection, MCP tools | PASS | Local software and stdio test |
| Signed update apply and rollback | PASS | Local software test |
| Windows service start | NOT TESTED | Cross-compiled only |

Loopback and local browser results are not Internet results and not physical GPU results.
