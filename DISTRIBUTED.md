# GRGPU ∞ · v0.1.0-alpha.6d

[Current architecture / Τρέχουσα αρχιτεκτονική](docs/alpha6d/Technical.md) · [Guide / Οδηγίες](docs/alpha6d/Guide.md) · [Windows](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md)

## Historical reference / Ιστορικά στοιχεία

## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.



Remote WebGL2 now supports verified tiles. Explicit render requests and results use Info.Engine. Existing both grants cover CPU and WebGPU only. Use webgl2 or all for WebGL2. Use the same version on both ends. See the manual for current behavior. Earlier notes below are historical.

# GRGPU ∞ · DISTRIBUTED

**One Job. Many Devices. One Result.** A requester coordinates its own manifest. No global queue. Example local authenticated POST /api/dispatch

    {"Type":"mandelbrot-i32-v1","Size":1024,"Iterations":512,"Mode":"hybrid"}

Modes local, remote, cpu, webgpu and hybrid. Targets optionally restricts remote peer IDs. CPU and WebGPU grants are separate from membership. A remote peer is a scheduling unit. One local CPU lane in hybrid. Eligible workers claim the next available 32-row tile through requester scheduling, up to eight slots. New peers can qualify during the job. Measured turnaround, busy status and retries affect selection. Recompute each tile on CPU, reject mismatches, write to deterministic offsets and assemble PNG. Save partials every four verified tiles. POST /api/recover with ID after interruption or dispatch matching manifest with Resume set to prior ID. Recheck partials and count credits only for new work. Protect data directory. No durable multi-host coordinator election.

## GPU Swarm proposal, gated on field connectivity

Represent tasks by manifest digest, deterministic index, inputs, result schema and parent IDs. Reject cycles and excessive fan-out. Ready queues per device backend. Use expiring leases, attempt numbers and one accepted result per task. An idle device may request an unleased shard from a busy queue. On lost heartbeat return expired work, ignore duplicates, checkpoint accepted outputs by hash and unlock children. Use peer plus stable device ID for multi-adapter hosts. Gate on trust, supported kernels, precision, free RAM/VRAM with headroom, thermal limits and owner energy policy. Minimize predicted queue seconds + RTT + bytes/usable bandwidth + work/rate + verification + failure penalty. Learn rates per kernel and throttle stragglers with smaller tiles. Report unique hosts, devices, useful units/s, transport bytes, retry count, path and verified share. Withhold ETA during unstable sampling. Keep personal, family and private sets as explicit allowlists. Community disabled pending review.

| Workload | Partition | Network |
|---|---|---|
| Blender, image generation, batch | Independent frames, tiles with halos, deterministic seeds | WAN after staging assets, verify seams |
| Video and audio | GOP boundaries or overlapping windows, ordered merge | WAN for longer segments, account for codecs and transfer |
| Simulation, science | Independent trials or domain decomposition | WAN for trials, low latency LAN for boundary exchange |
| Compilation, agents | DAG of isolated units, private inputs | Trusted network only, arbitrary execution excluded |
| LLM inference | Requests, layer pipelines, tensor shards | Batches over WAN, pipeline on LAN, tensor on fast interconnect |
| Training | Data replicas with gradient collectives, model parallelism | High bandwidth cluster, synchronization dominates WAN |

Example with two devices each having 8 GiB free and 12 GiB weights. Try 6 GiB per stage only if cache, workspace, activations and allocator reserves fit the remaining 2 GiB on each. A single oversized layer needs further partitioning. 4 MiB at 100 Mbit/s costs about 336 ms per crossing before latency. Aggregate VRAM is inventory, never one address space. Compare identical input, digest or tolerance, cold/warm runs, queue, I/O, verification and merged end-to-end time for local, remote, 2/4/8+ adapters and mixed pools. [Parallelism reference](https://docs.vllm.ai/en/stable/serving/parallelism_scaling/).

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
