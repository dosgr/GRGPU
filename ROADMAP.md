# GRGPU ∞ · v0.1.0-alpha.6d · ROADMAP

Next validation priorities are cold pairing across different Genesis nodes, failover during active work, native hardware evidence and mixed-engine verification. No delivery dates are promised.

Later Core work, recorded only and not started here: cross-Genesis pairing reliability, relay readiness, automatic recovery, production failover, official DNS bootstrap, TCP gateways, infrastructure privacy, physical GPU verification, larger GPU workloads, CPU/GPU benchmarks, multiple providers and requesters, credits verification, scheduled resource donation, public API, Network Explorer, global statistics, corporate dashboard, browser-to-mesh gateway, SDK, widgets, LLM inference, AI workloads, distributed scientific computing and mobile compatibility. alpha.6e is a separate future order. Core and Station stay unchanged in this supplementary documentation update.

Προτεραιότητες είναι η αρχική σύνδεση μέσω διαφορετικών Genesis, το failover κατά την εκτέλεση, η πιστοποίηση υλικού και ο έλεγχος μικτών μηχανών. Δεν έχουν οριστεί ημερομηνίες.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · ROADMAP

Current line: `v0.1.0-alpha.6b`. Date: 2026-12-26. This is not a stable release.

Published alpha.5b remains the public release. This roadmap does not replace that release and does not start a new publication.

## Now

Priority remains real client-to-client connection through the two Genesis nodes. Local station-only pairing through one Genesis and across two Genesis passed in this workspace. The installed Genesis nodes still run the earlier binary, so the real Internet path stays blocked until the owner upgrades them.

Implemented locally in alpha.6b, and not yet confirmed on the real Internet:

- Genesis relay for invitation pairing, with direct dial first and Genesis relay after a failed direct path.
- Bootstrap entries for GENESIS 01 ∞ and GENESIS 02 ∞. Public screens use those names only.
- Partial Network Explorer and a consent-based public directory.
- Support footer with the existing Bitcoin, Revolut, and Facebook destinations. PayPal stays disabled.
- Voluntary donation start, pause, and stop, separate from the mandatory 1%.

Still not finished:

- Real Windows client-to-client through the installed Genesis nodes.
- Real distributed jobs on that path.
- Production registry signing key. The owner creates it before official distribution.
- Public website API, scheduled donation, corporate dashboards, and a complete global census.
- Agent ecosystem, Web Client, and Web Widget remain studies.

See `GRGPU-MASTER-ARCHITECTURE.md`.

## alpha.6a before the Genesis install

Done in the current local build, subject to the owner's Windows retest:

- Stop tests revokes local authorizations and notifies reachable test nodes.
- Recovery QR import from PNG and drag and drop.
- Help follows the dashboard language.
- Graphical Developer Pairing acceptance.
- GPU wording that does not claim a physical adapter from a browser name or a pixel check.

Still required from the owner, and not done here:

- Run the new Windows x64 client.
- Confirm or reject a physical GPU on the owner's machine.
- Install the two Linux Genesis nodes.
- Open TCP 7741 only when the owner decides.
- Test Windows nodes, Genesis, and the controller over the real Internet.

## After the alpha.6a Internet tests

Only with a later approval:

1. Optional Web Gateway, then Web Client. The gateway must not become a mandatory central service.
2. Optional Web Widget, sharing off until explicit consent.
3. Agent interfaces that keep identity, pairing, and the ban on remote shell.
4. Corporate donation and sponsor records, separate from compute authority.
5. Production registry authority key, created only by the owner, if the test authority must be replaced before wider distribution.

## Long-range names

| Version | Codename | Objective |
|---|---|---|
| v0.1.0-alpha | Genesis P2P | Decentralized Computing Core |
| v0.2.0-alpha | GPU Swarm | Real GPU Computing |
| v0.3.0-alpha | Connect | Global Internet P2P Connectivity |
| v0.4.0-alpha | Everywhere | Cross-platform Expansion |
| v0.5.0-alpha | Community | Community Computing Networks |
| v0.6.0-alpha | Exchange | Experimental Compute Economy |
| v0.7.0-alpha | Intelligence | Distributed AI & Machine Learning |
| v0.8.0-alpha | Science | Scientific & Research Computing |
| v0.9.0-beta | Global Network | Public Experimental Network |
| v1.0.0 | Genesis Stable | First Stable Release |

The product is still on the alpha.6a infrastructure line. The table above is the historical long-range naming. It is not a claim that later lines are implemented.

## Earlier owner field test, kept for the record

Two Windows PCs over the Internet, private Station Bundle, Relay E2E, on the published alpha.5b line. Those results belong to that earlier installation. They are not results of this alpha.6a build.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
