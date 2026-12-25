# GRGPU ∞ · BUILD

Μετά το sh build.sh εκτέλεσε σε Linux x64.
```sh
sh stations.sh
python3 tests/station.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/meet.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/swarm.py dist/linux-amd64/grgpu
sha256sum -c BINARY-SHA256.txt
```


Go 1.27.5, κέλυφος POSIX και Python 3.10+. Περιλαμβάνεται το vendor. Εκτέλεσε στη ρίζα. Σύγκρινε τα εκτελέσιμα με BENCHMARKS.md. Οι χρονικές σημάνσεις των πακέτων μπορεί να διαφέρουν. Για γραφικές δοκιμές χρειάζονται Playwright και απομονωμένο Chrome, για idle.py το psutil.

```sh
export CGO_ENABLED=0 GOPROXY=off
go test -mod=vendor -trimpath .
go vet -mod=vendor ./...
sh build.sh
python3 tests/join.py dist/linux-amd64/grgpu
python3 tests/permissions.py dist/linux-amd64/grgpu
python3 tests/mesh.py dist/linux-amd64/grgpu
```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
