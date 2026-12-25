# GRGPU ∞ · INSTALL

Use a private writable folder. Compare SHA-256 against SHA256SUMS.txt before extracting. No commercial signing, Apple notarization or installer. Keep platform protections enabled. Linux x64 ran here. The owner ran Alpha 4 on Windows 10 and on Windows 11. The Windows packages in this release were rebuilt from that source. Other binaries were cross-built.

1. Windows x64 or ARM64. In PowerShell run `Get-FileHash .\GRGPU*Portable.zip -Algorithm SHA256`. Extract all files. Run DEMO-CPU.bat and confirm Y to launch two temporary peers. Expect PASS and two matching renders. Then run START.bat. Allow local network access only on a trusted network. No administrator account required by the client.
2. Linux or macOS. Check with `sha256sum` or `shasum -a 256`, extract with `tar -xzf FILE`, enter the folder. Run `./demo.sh` then `./start.sh`. On macOS build from source if local policy rejects unsigned downloads.
3. If the desktop window does not open, run `grgpu.exe -dir data link` or `./grgpu -dir data link` locally. Treat the URL like a password. Use a fixed -web port for repeat PWA access. Closing the window leaves the agent running. Quit ends both roles. STOP.bat or ./stop.sh exits the agent.
4. Start with Quick Test and CPU. On legacy GPUs run WebGL2 and WebGPU separately before considering GPU sharing. Never enable unsafe browser flags for ordinary use. Missing sensors are unknown. Do not rely on an assumed wattage as a meter.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
