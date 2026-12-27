# GRGPU ∞ · v0.1.0-alpha.6d · GENESIS_INSTALL

Normal clients bootstrap automatically. No server upgrade, open port or separate Station is needed for the documented relay exercise. Do not deploy example configs into production.

Η σύνδεση των clients γίνεται αυτόματα. Για τη συγκεκριμένη δοκιμή δεν χρειάζεται αναβάθμιση server, άνοιγμα θύρας ή χωριστό Station. Μη χρησιμοποιήσεις παραδείγματα σε παραγωγή.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · install two Genesis nodes and two Windows test nodes

This is a preparation guide. No real server was installed, no port was opened, and no firewall was changed.

alpha.6b clients use the public names GENESIS 01 ∞ and GENESIS 02 ∞. Real client-to-client relay and the public directory need the Genesis binary from this build. Upgrade one node at a time and keep `node.seed`. See `GENESIS_UPGRADE.md`. This repository build did not perform that upgrade.

This development package trusts registry public key:

`214f53a31bd1dc37a1792523d05a1caf105820e683acf9001ef94142ca08421e`

The private seed is not stored in the repository. Keep it offline. A new authority key requires a client rebuild before distribution. After that, a newer signed registry does not require another client upgrade.

## Ports

- TCP 7741: TLS 1.3 mesh. This is the only Internet port clients and test nodes need.
- TCP 7742: health on localhost only.
- UDP 7743: local beacon. It is not the Internet discovery path.
- Test nodes open no administration port. They only connect outbound to TCP 7741.

## Linux Genesis 01 and Genesis 02

Repeat on both servers. Change only the name and `peers`.

1. Copy the Linux x64 binary and `infra.example.json`.
2. Create the service user and directories, and install `registry-authority.pub` into `/var/lib/grgpu-infra/`.
3. Genesis 01 uses `"name": "genesis-01"` and peers with Genesis 02 on TCP 7741.
4. Genesis 02 uses `"name": "genesis-02"` and peers with Genesis 01 on TCP 7741.
5. Do not invent addresses before the servers exist.
6. Start the systemd service only when the real installation is approved.
7. Read the node `id` from `http://127.0.0.1:7742/health`. Keep `node.seed` private.

## Signed registry

Sign on a machine that is not a Genesis server.

1. Write `registry.json` with both real node ids and public `address:7741` values.
2. Place the offline seed in the signer data directory as `registry-authority.seed`.
3. Run `grgpu registry sign registry.json`.
4. Copy the signed file to both Genesis data directories as `registry.json`.
5. A later node is added by signing a registry with a higher `issued` value. Connected clients refresh it without a binary upgrade.

## Internet discovery

The embedded registry is empty. A fresh client cannot guess public addresses.

The client already has the authority public key. It needs the signed registry file once, or one known Genesis address. It verifies the signature, pins the node id, connects with TLS 1.3, and then asks the Genesis for a newer signed registry. If one Genesis is down, it tries the other address from the same registry.

## Windows test nodes

On each Windows computer, keep `grgpu.exe`, open no inbound TestLab port, accept the developer pairing locally, and start:

```bat
grgpu.exe test-node -name win-test-01 -genesis GENESIS_ADDRESS:7741
```

The controller sends only allowlisted tests. The request carries a grant, nonce, and HMAC, not the token. Shell, personal files, Recovery QR, and private keys are rejected.
