# GRGPU ∞ · INSTALL · v0.1.0-alpha.5b

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.


Use a private writable directory with space for extraction, history and PNGs, a recent browser for the local dashboard and a route to your peers. No minimum RAM or OS release has been certified. Obtain the correct archive and SHA256SUMS.txt. Binaries are unsigned. Compare the entire hash with a trusted copy before launch. Stop on any mismatch.

| Platform | Verification and launch |
|---|---|
| Windows x64 or ARM64 | PowerShell `Get-FileHash .\FILE.zip -Algorithm SHA256`. Extract all, open START.bat. DEMO-CPU.bat starts temporary local peers. |
| Linux x64 or ARM64 | `sha256sum FILE.tar.gz`, then `tar -xzf FILE.tar.gz`. Run `./start.sh` inside GRGPU. |
| macOS Intel or Apple Silicon | `shasum -a 256 FILE.tar.gz`. Extract and open START.command or run `./start.sh` in Terminal. Respect OS security controls. |

Replace FILE with the actual name. Quit the old client and back up its directory privately. Extract to a separate directory per device. Never copy data between machines. It contains identity, permissions, secrets and history. Empty data creates a new peer and requires pairing again. Keep the agent running. Closing the dashboard alone does not quit the node.



1. Confirm alpha.5b on both PCs. Inspect CPU, threads, RAM, display adapters and sensor readings. A missing value does not mean zero power. Compare inventory with the operating system.
2. Select New job → Local CPU only → 256 × 256 at 128 iterations. Expect eight verified tiles. Sharing stays off.
3. Run Test WebGPU and Test WebGL2 separately on the provider. Browser and driver support are required. WebGL2 uses OffscreenCanvas in a worker. PASS verifies sample pixels. Hardware-reported is a browser hint. Check the actual adapter and activity in Task Manager. Software, SwiftShader and WARP indicate software rendering. Unconfirmed means acceleration is uncertain. Decline the extra confirmation when testing physical hardware. Do not enable unsafe flags.

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
