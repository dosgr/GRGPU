# GRGPU ∞ · BUILD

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
