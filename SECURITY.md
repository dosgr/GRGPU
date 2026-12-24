# GRGPU ∞ · SECURITY

Station operators see IPs, timing, sizes and opaque rendezvous identifiers. Store station.key and station.card under restrictive ACLs. Treat cards as bearer secrets. A signature alone cannot establish trust. Check the pin with the operator independently. Restart to rotate token and redistribute privately. Card lifetime up to seven days. Keep session URLs, invitations, keys, IDs and addresses out of reports. Inspect exports before sharing.

Experimental, trusted devices only. Report sensitive findings privately through GitHub private vulnerability reporting when enabled. Never publish secrets or sample keys. Local management binds 127.0.0.1 with Host, Origin and random session-token checks. Protect the entire data folder with OS permissions and disk encryption. Keys are local plaintext. Group insiders can copy membership. Use ID-bound invitations. No arbitrary files, plugins, shell or user shader input. The fixed renderer runs in process without a VM. Pending GPU commands can finish after cancellation.

Internal review, not an independent audit. Go module verification and vet passed. Updated pion/dtls/v3 from 3.1.4 to 3.1.14. govulncheck still flags [GO-2024-3218](https://pkg.go.dev/vuln/GO-2024-3218) in kad-dht v0.43.1, no listed fix. Discovery availability is at risk with hostile members. Private PSK, separate prefix, no public IPFS bootstraps, explicit addresses and independent permissions bound exposure. Keep untrusted networks disabled. Review again before broader release.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
