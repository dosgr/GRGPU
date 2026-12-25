[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

# GRGPU ∞ · PORTABLE

**One File. One Click. One More Node.** Each download combines Relay, Rendezvous and Server Bundle. Choose a role after launch. No GPU or account. Test only with trusted contacts. Unsigned builds. Check SHA256SUMS.txt against a trusted copy. On Unix chmod +x the selected file. Read [server](SERVER.md) before starting. Online status alone does not demonstrate external reachability.

| Station | MB | EN / EL |
|---|---:|---|
| [GRGPU-Station-darwin-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-darwin-amd64) | 8.37 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-darwin-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-darwin-arm64) | 7.76 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-freebsd-amd64) | 8.13 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-freebsd-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-freebsd-arm64) | 7.54 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-386](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-386) | 7.93 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-amd64) | 8.21 | Tested / Δοκιμή Linux x64 |
| [GRGPU-Station-linux-arm](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-arm) | 8.06 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-arm64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-arm64) | 7.54 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-mipsle](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-mipsle) | 9.04 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-linux-riscv64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-linux-riscv64) | 7.21 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-netbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-netbsd-amd64) | 8.09 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-openbsd-amd64](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-openbsd-amd64) | 8.13 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-386.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-386.exe) | 8.15 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-amd64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-amd64.exe) | 8.44 | Build only / Μόνο μεταγλώττιση |
| [GRGPU-Station-windows-arm64.exe](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/GRGPU-Station-windows-arm64.exe) | 7.65 | Build only / Μόνο μεταγλώττιση |

Client tested on Linux amd64 here. The owner tested Windows amd64 CPU sharing over the Internet. Client builds also for Linux arm64, Windows arm64 and both macOS targets. Station uses Go 1.27.5 with vendored dependencies. GOARM=7, MIPS little-endian hard float. See [Go ports](https://go.dev/doc/install/source). Experimental mappings below require OS and CPU checks, executable permissions and private writable storage.

| Target | Status and choice |
|---|---|
| Windows Server, VPS, dedicated | Untested deployment. Match OS and CPU. Headless uses explicit flags. |
| Pi | Experimental Linux armv7 or arm64, no ARMv6 build |
| Synology / QNAP | Experimental Linux amd64/arm64. Firmware sandbox, ACL and vendor policies apply. |
| OpenWrt | Experimental matching Linux ISA only. Check ABI, RAM and flash first. No softfloat image. |
| Docker | Experimental scratch recipe. No runtime test. |
| Android | Unsupported. A native port needs user-visible lifecycle, network-change handling, battery safeguards and [foreground service restrictions](https://developer.android.com/develop/background-work/services/fgs/restrictions-bg-start). Review store declarations before distribution. |
| iOS / iPadOS | Unsupported. [Scheduled background work](https://developer.apple.com/documentation/backgroundtasks/choosing-background-strategies-for-your-app) provides no always-on relay guarantee. Plan a signed foreground controller with local-network consent and App Review. |
| Browser, other ports | No standalone server. Browser controls the local executable. |


[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
