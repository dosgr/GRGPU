# GRGPU ∞ · v0.1.0-alpha.6d · GENESIS_UPGRADE

Normal clients bootstrap automatically. No server upgrade, open port or separate Station is needed for the documented relay exercise. Do not deploy example configs into production.

Η σύνδεση των clients γίνεται αυτόματα. Για τη συγκεκριμένη δοκιμή δεν χρειάζεται αναβάθμιση server, άνοιγμα θύρας ή χωριστό Station. Μη χρησιμοποιήσεις παραδείγματα σε παραγωγή.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · Genesis upgrade guide

This guide is for the owner. This local build did not upgrade, log in to, or reconfigure any real Genesis server.

Public names: **GENESIS 01 ∞** and **GENESIS 02 ∞**.

## Why an upgrade is required

The clients in this build can relay invitations through Genesis and can publish a signed presence record. Genesis alpha.6a ignores those new operations. Real client-to-client connection through the installed nodes, and the public directory on those nodes, stay blocked until the owner upgrades both Genesis nodes.

## Preserve identity

1. Stop one Genesis service only when the owner approves the upgrade.
2. Keep `node.seed` and the data directory. The node ID must stay the same.
3. Replace only the binary with the new Linux AMD64 infrastructure package.
4. Start that node and confirm the same node ID on the local health page.
5. Repeat for the second Genesis.
6. Do not open new ports. TCP 7741 remains the mesh port. Health stays on localhost.

## What this build does not do

- It does not create the production registry signing key. The development key is not a production key.
- It does not change firewall, NAT, or DNS.
- It does not mark the version stable.
