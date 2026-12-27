# GRGPU ∞ · v0.1.0-alpha.6d · GENESIS_NODE

Normal clients bootstrap automatically. No server upgrade, open port or separate Station is needed for the documented relay exercise. Do not deploy example configs into production.

Η σύνδεση των clients γίνεται αυτόματα. Για τη συγκεκριμένη δοκιμή δεν χρειάζεται αναβάθμιση server, άνοιγμα θύρας ή χωριστό Station. Μη χρησιμοποιήσεις παραδείγματα σε παραγωγή.

[Guide / Οδηγός](docs/alpha6d/Guide.md) · [Windows QA](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md) · [Architecture / Αρχιτεκτονική](docs/alpha6d/Technical.md) · [Developers / Ανάπτυξη](BUILD.md) · [FAQ](FAQ.md) · [Changelog / Αλλαγές](CHANGELOG.md) · [Roadmap / Στόχοι](ROADMAP.md) · [Pages](https://dosgr.github.io/GRGPU/)

---

## Historical reference only / Ιστορικό υλικό προηγούμενων εκδόσεων

# GRGPU ∞ · Genesis Node · alpha.6

A Genesis Node is relay, bootstrap, rendezvous, storage and synchronization infrastructure. Two or three servers run by the same administrator are not independent Byzantine validators and do not finalize public credits.

## Linux install

```sh
sudo useradd --system --home /var/lib/grgpu --shell /usr/sbin/nologin grgpu
sudo mkdir -p /var/lib/grgpu /etc/grgpu
sudo cp grgpu /usr/local/bin/grgpu
sudo cp genesis.example.json /etc/grgpu/genesis.json
sudo cp grgpu-genesis.service /etc/systemd/system/grgpu-genesis.service
sudo chown -R grgpu:grgpu /var/lib/grgpu
sudo systemctl enable --now grgpu-genesis
curl -s http://127.0.0.1:7742/health
```

Edit `/etc/grgpu/genesis.json` and list the other Genesis listen addresses in `peers`.

## Ports and firewall

- TCP 7741: encrypted relay mesh and client registration. TLS 1.3 is required.
- TCP 7742: health check. Keep this on localhost unless a private monitor needs it.

Optional `pins` in the config file map a peer address to that Genesis node public key.

Allow 7741 only from the networks that should reach the relay. Do not publish the health port.

## Backup and restore

Stop the service, copy `/var/lib/grgpu`, then start it again. Restore means putting that directory back before start. The directory must not contain a user Recovery QR. Genesis nodes do not store root keys.

## Logs

Logs show listen address and role. They must not contain Recovery QR content, private keys or invitation secrets.

## Docker

```sh
docker build -f Dockerfile.genesis -t grgpu-genesis .
docker run --rm -p 7741:7741 -v grgpu-genesis:/var/lib/grgpu grgpu-genesis
```

This is optional. The same binary runs without Docker.

## Limits

Relay mesh replication is experimental. Losing every replica loses ledger history. The Recovery QR restores the identity key, not the balance. Credits remain experimental and have no monetary value.
