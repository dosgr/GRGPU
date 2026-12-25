# GRGPU ∞ · QUICK START · v0.1.0-alpha.5b

[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)


1. Confirm alpha.5b on both PCs. Inspect CPU, threads, RAM, display adapters and sensor readings. A missing value does not mean zero power. Compare inventory with the operating system.
2. Select New job → Local CPU only → 256 × 256 at 128 iterations. Expect eight verified tiles. Sharing stays off.
3. Run Test WebGPU and Test WebGL2 separately on the provider. Browser and driver support are required. WebGL2 uses OffscreenCanvas in a worker. PASS verifies sample pixels. Hardware-reported is a browser hint. Check the actual adapter and activity in Task Manager. Software, SwiftShader and WARP indicate software rendering. Unconfirmed means acceleration is uncertain. Decline the extra confirmation when testing physical hardware. Do not enable unsafe flags.



1. On A select CPU, GPU — WebGPU or GPU — WebGL2. Set duty, thermal cap, assumed W and daily Wh budget. A 50% duty setting controls pacing and cannot guarantee utilization. The Wh estimate tracks provider work per UTC day. Missing temperature readings block computation when a thermal cap is active.
2. Review previous grants before Start. Start and confirm. Keep the GPU window open. In Peer permissions verify B, select Grant, the matching backend and a short duration such as 15 minutes. Apply. Legacy both covers CPU and WebGPU only. Use webgl2 or the explicit three-engine scope for WebGL2.
3. On B select New job, the specific engine and A as provider. Try 512 × 512 at 256 iterations. Submit. Inspect incoming work on A, outgoing work on B, 16/16 verified tiles and PNG output. B recomputes every 32-row tile on CPU before assembly and needs no GPU. Remote swarm may mix engines. Hybrid adds a local CPU lane.
4. Pause suspends supply. Resume reprobes a browser worker. Stop ends supply but does not revoke all grants. Revoke or block separately. Requester jobs have separate controls. Stop the Station separately when finished.

[Manual](MANUAL.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
