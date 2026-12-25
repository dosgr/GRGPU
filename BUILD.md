## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

Private pretest based exclusively on v0.1.0-alpha.4 (9851dfb). No public release.

- Dedicated browser worker per activation with a verified tile, revision guard, four-second heartbeat, event-driven task delivery, bounded diagnostics and explicit restart.
- CPU, WebGPU and WebGL2 sharing, separate grants, remote engine filters, CPU verification and mixed scheduling. No automatic software switch. Existing both grants exclude WebGL2.
- Device/context loss and local communication failures have separate reasons. Background visibility no longer calls Pause. Redact Station endpoints in Test Center exports.
- Windows x64 cross-build only. Hardware GPU, RDP and Internet validation pending. Read [field guide and QA](PRETEST.txt) first. Prior release documentation and screenshots below are historical.

---

# GRGPU ∞ · BUILD

After sh build.sh run these on Linux x64.
```sh
sh stations.sh
python3 tests/station.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/meet.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/swarm.py dist/linux-amd64/grgpu
sha256sum -c BINARY-SHA256.txt
```


Go 1.27.5, POSIX shell and Python 3.10+. Source includes vendor. Run in project root. Compare binary hashes with BENCHMARKS.md. Packaging does not promise identical archive timestamps. Optional GUI tests require Playwright and isolated Chrome, idle.py requires psutil.

```sh
export CGO_ENABLED=0 GOPROXY=off
go test -mod=vendor -trimpath .
go vet -mod=vendor ./...
sh build.sh
python3 tests/join.py dist/linux-amd64/grgpu
python3 tests/permissions.py dist/linux-amd64/grgpu
python3 tests/mesh.py dist/linux-amd64/grgpu
```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
