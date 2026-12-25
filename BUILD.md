## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.



Remote WebGL2 now supports verified tiles. Explicit render requests and results use Info.Engine. Existing both grants cover CPU and WebGPU only. Use webgl2 or all for WebGL2. Use the same version on both ends. See the manual for current behavior. Earlier notes below are historical.

# GRGPU ∞ · BUILD

After sh build.sh run these on Linux x64.
```sh
sh stations.sh
python3 tests/station.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/meet.py dist/linux-amd64/grgpu dist/stations/GRGPU-Station-linux-amd64
python3 tests/swarm.py dist/linux-amd64/grgpu
sha256sum -c BINARY-SHA256.txt
```


Go 1.27.5, POSIX shell and Python 3.10+. Source includes vendor. Run in project root. Compare binary hashes with BINARY-SHA256.txt. Packaging does not promise identical archive timestamps. Optional GUI tests require Playwright and isolated Chrome, idle.py requires psutil.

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

After both build scripts, run the following at the release tag with full Git history. Use a new output directory. The patch covers the full delta from alpha.4 and the bundle retains the tested parent. Compare raw binaries independently of archive metadata. PRETEST files are historical test records from before owner validation.

    export CGO_ENABLED=0 GOPROXY=off
    python3 release_check.py
    python3 package_release.py ../release
    (cd ../release && sha256sum -c SHA256SUMS.txt)
