# GRGPU ∞ · v0.1.0-alpha.6d · SECURITY

Experimental, unsigned. Trusted peers only. Public Genesis hostnames and IPs are intentional. Operators see metadata. Protect local profiles, use temporary restricted grants and report issues privately through GitHub security reporting if enabled. Keep the existing GO-2024-3218 warning under review.

Πειραματική, ανυπόγραφη έκδοση μόνο για έμπιστους κόμβους. Οι διευθύνσεις Genesis δημοσιεύονται σκόπιμα. Οι διαχειριστές βλέπουν μεταδεδομένα. Προστάτευσε τα προφίλ, δώσε προσωρινές περιορισμένες άδειες και ανάφερε ιδιωτικά προβλήματα μέσω GitHub αν η λειτουργία είναι διαθέσιμη. Παραμένει η προειδοποίηση GO-2024-3218.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.


Test Center runs selected checks and may submit small tasks. Export GPU diagnostics to JSON before restarting. Inspect timestamps, code, engine, worker, heartbeat, job state and visibility. Review local exports and redact them before sharing. Never publish IPs, IDs, keys, cards, session URLs, temporary codes or data folders. Relay operators see traffic metadata. External STUN servers may observe the source of requests.

---

# GRGPU ∞ · SECURITY

Station operators see IPs, timing, sizes and opaque rendezvous identifiers. Store station.key and station.card under restrictive ACLs. Treat cards as bearer secrets. A signature alone cannot establish trust. Check the pin with the operator independently. Restart to rotate token and redistribute privately. Card lifetime up to seven days. Keep session URLs, invitations, keys, IDs and addresses out of reports. Inspect exports before sharing.

Experimental, trusted devices only. Report sensitive findings privately through GitHub private vulnerability reporting when enabled. Never publish secrets or sample keys. Local management binds 127.0.0.1 with Host, Origin and random session-token checks. Protect the entire data folder with OS permissions and disk encryption. Keys are local plaintext. Group insiders can copy membership. Use ID-bound invitations. No arbitrary files, plugins, shell or user shader input. The fixed renderer runs in process without a VM. Pending GPU commands can finish after cancellation.

Internal review, not an independent audit. Go module verification and vet passed. Updated pion/dtls/v3 from 3.1.4 to 3.1.14. govulncheck still flags [GO-2024-3218](https://pkg.go.dev/vuln/GO-2024-3218) in kad-dht v0.43.1, no listed fix. Discovery availability is at risk with hostile members. Private PSK, separate prefix, no public IPFS bootstraps, explicit addresses and independent permissions bound exposure. Keep untrusted networks disabled. Review again before broader release.

## GO-2024-3218 assessment for alpha.6d

This note records the advisory. It does not change Core, Station, dependencies, or the published alpha.6d binaries.

- Identifiers: [GO-2024-3218](https://pkg.go.dev/vuln/GO-2024-3218), [CVE-2023-26248](https://nvd.nist.gov/vuln/detail/CVE-2023-26248), [GHSA-mqr9-hjr8-2m9w](https://github.com/advisories/GHSA-mqr9-hjr8-2m9w).
- Published severity: Medium. CVSS 3.1 base score 5.3 (`AV:N/AC:L/PR:N/UI:N/S:U/C:L/I:N/A:N`). The GitHub advisory lists `github.com/libp2p/go-libp2p-kad-dht` `<= 0.20.0` with no patched version. The Go vulnerability database marks every version of that module, and lists no fix.
- Installed module: `github.com/libp2p/go-libp2p-kad-dht` v0.43.1. The Genesis check still reports this one reachable finding.
- What the advisory describes: a Sybil peer can place itself near a DHT key and interfere with provider lookup. In public IPFS that can hide who holds content.
- What alpha.6d actually calls: `mesh.go` advertises and searches the service name through `RoutingDiscovery`, which calls `IpfsDHT.Provide` and `IpfsDHT.FindProvidersAsync`. Value records are disabled. The DHT uses protocol prefix `/grgpu`, an empty bootstrap list, and a private-network key.
- Effect on GRGPU: a member who already has the group key could try to hide or delay discovery of other members. That is an availability problem for peer discovery. It does not by itself break the SHA256 check of a completed Mandelbrot chunk, and it is not remote code execution.
- What limits exposure: a peer without the private-network key cannot join. Direct addresses, the relay, and separate permissions still exist. The release remains for trusted groups.
- What this work does not do: it does not upgrade kad-dht, and it does not claim a fix. Any dependency change belongs to a later Core release.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
