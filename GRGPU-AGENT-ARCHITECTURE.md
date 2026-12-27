# GRGPU ∞ · Agent ecosystem architecture study

Status of this document: **PROPOSED** research. No agent subsystem was implemented. Functional code was not changed. The two real Genesis nodes are not installed. Internet communication among Genesis nodes, Windows Test Nodes, and Cursor Cloud is **NOT TESTED**.

Date of research: 2026-12-26. Code baseline: alpha.6a, Windows client commit `323e89aa`, local guide commit `6abef51` not pushed.

Status words used throughout:

- **ALREADY IMPLEMENTED**: present in the current code.
- **VERIFIED**: checked by a named test. The test environment is stated.
- **EXPERIMENTAL**: present, but not production-ready.
- **PROPOSED**: recommended design, not built.
- **PLANNED**: agreed future work, not built.
- **NOT TESTED**: not exercised in the required environment.
- **NOT SUPPORTED**: not available.

GitHub star counts below were read from the GitHub API on 2026-12-26. Stars measure attention, not fitness.

## 1. Verdict

The current alpha.6a core can carry a later agent ecosystem without replacing the mesh, the job engine, or the identity keys. It cannot host that ecosystem today.

What already exists and can be reused:

- One Go binary with separate client, infrastructure, TestLab, and test-node modes. **ALREADY IMPLEMENTED**.
- Genesis mesh over TLS 1.3 on TCP 7741, signed registry, protocol compatibility check. **ALREADY IMPLEMENTED**. Local Linux checks exist. Real Internet mesh is **NOT TESTED**.
- Human identity with Ed25519 root, device certificates, recovery payload `grgpu-recovery-v1`, device pairing and revocation. **ALREADY IMPLEMENTED**. Windows recovery from a PNG file is **NOT TESTED** as a finished user flow.
- Developer pairing `grgpu-test-pair-v1`, allowlisted remote tests, HMAC requests, revoke, and emergency stop. **ALREADY IMPLEMENTED**. Local software tests passed. Owner Internet TestLab is **NOT TESTED**.
- Local MCP over stdio, named `grgpu-testlab`, protocol version advertised as `2024-11-05`. Tools are health, capabilities, infrastructure status, and TestLab only. **ALREADY IMPLEMENTED**. This is not the future Agent API.
- Loopback developer API on `127.0.0.1`, enabled only with `-developer-api`. **ALREADY IMPLEMENTED**.
- Experimental credit ledger with signed sequence, reserve, release, settle, and separation of test credits. **EXPERIMENTAL**.
- Mandatory 1% of offered compute while sharing is on. **ALREADY IMPLEMENTED**. Disable attempts are rejected.

What does not exist:

- Agent identity, Agent Pairing QR, Agent Manager, Agent Gateway, Agent SDK, REST/OpenAPI agent API, remote MCP, A2A, compute donation, organization identity, fleet control, contributor badges. **NOT SUPPORTED**.
- A cloud agent cannot use GRGPU today by MCP or REST alone unless a local GRGPU process is already running beside it and can dial Genesis. Cloud platforms that only call public HTTPS cannot reach the current stdio MCP or the loopback developer API. **NOT SUPPORTED** as a finished path.

Recommendation: install the two Genesis nodes for the alpha.6a Internet test without adding agent services. Do not redesign the Genesis protocol before that test. Record the extension points in this study. Implement agents only after a new approval, and only after the owner decides whether the Cursor Cloud registry key remains a test key.

## 2. Current alpha.6a evaluation

### 2.1 Subsystems

| Subsystem | Current state | Reuse for agents |
|---|---|---|
| GRGPU Client | Dashboard, local jobs, identity, Genesis addresses | Keep as the human console. Agents should not need the dashboard. |
| GRGPU Infrastructure | `grgpu infra`, roles, limits, health on localhost | Keep lightweight. Add optional agent directory roles later, off by default. |
| GRGPU TestLab | Allowlisted local and remote tests | Keep separate from the Agent API. |
| Developer API | Loopback, token file, test pairing | Pattern for a future local Agent API. Do not expose the developer token to agents. |
| MCP | Stdio TestLab tools | Replace with a separate agent MCP server. Keep TestLab tools out of ordinary agent sessions. |
| Identity | Root key, device certs, recovery | Delegated agents should be device-like certificates, never the root key. |
| Ledger | Experimental credits | Do not issue agent credits until the ledger review. |
| GPUTorrent Engine | Named direction, not a separate shipped engine | Future job routing can sit behind the existing job types. |

### 2.2 Workloads and backends

Implemented job names include `mandelbrot-i32-v1`, image resize/convert/compress, batch image, audio convert/analyze, `matrix-i32-v1`, and `montecarlo-v1`. Advertised backends are `cpu`, `webgpu`, and `webgl2`. Planned and not implemented: CUDA, ROCm, OpenCL, Vulkan, Metal, DirectML, NPU, video, rendering, distributed AI, distributed LLM.

Windows report from the owner on build `323e89aa`: START.bat, dashboard, job selection, local job completion, verified chunks, bilingual help, Infrastructure Center, Genesis address dialog, Developer Pairing QR, existing identity, Recovery dialog open and close, Test Center. Test Center: 7 PASS, 3 WARNING, 10 NOT TESTED, 1 NOT SUPPORTED, 0 FAIL. WebGPU and WebGL2 pixel checks passed. Physical GPU use was not confirmed. **VERIFIED** only to the extent of that owner report. This study did not re-run those Windows tests.

Pending Windows items, unchanged by this study:

- Stop tests does not show a confirmation. Real revocation still needs an explicit check.
- Recovery needs PNG import, and drag and drop should be considered.
- Help should follow the dashboard language.
- Developer pairing acceptance needs a graphical flow. Today acceptance is a local API call.
- Physical GPU adapter identification is unresolved.
- Recovery and remote TestLab still need real owner tests.

### 2.3 What the mesh already gives a future agent

A future agent runtime can dial any reachable Genesis on TCP 7741, the same way a test node does. Genesis does not need a GPU and does not need to run inference. Health stays on localhost. Registry refresh does not require a client upgrade when the signed registry is newer and the authority key is unchanged.

Genesis currently rejects incompatible protocol versions. Unknown future message types must be ignored or rejected explicitly. That rule is the compatibility budget for alpha.7.

## 3. Proposed architecture

Keep one protocol and one job verifier. Split processes only where the operator needs a smaller install.

```mermaid
flowchart LR
  Human[Human dashboard]
  Agent[AI agent]
  Thin[Thin agent runtime]
  Worker[Headless worker]
  GW[Optional local Agent Gateway]
  G1[Genesis 01]
  G2[Genesis 02]
  Donor[Donation worker]
  Human --> G1
  Agent --> Thin
  Thin --> GW
  GW --> G1
  Worker --> G1
  Donor --> G2
  G1 --- G2
```

Proposed packages, independently startable:

| Package | Role | Required for a consumer agent | Required for a provider |
|---|---|---|---|
| Client | Human UI | No | No |
| Headless node | Identity, jobs, mesh | Yes, or a thinner runtime with the same protocol | Yes |
| Infrastructure | Relay, registry, storage | No GPU, no inference | No |
| Agent Gateway | Local MCP and REST in front of the headless node | Optional. Useful, not mandatory. | No |
| Worker | Executes allowlisted jobs | No | Yes |
| TestLab | Developer tests | No | No |

The Agent Gateway is a local adapter. It is not a required global control plane. An agent that can speak the native protocol does not need the gateway. A cloud agent that can only call HTTPS needs some reachable gateway operated by the user or the organization. That gateway may run on the user's server. It must not become a mandatory GRGPU cloud.

Common core, no duplicated job engine:

- `protocol`: messages, version negotiation, capability ads
- `identity`: keys, certificates, revocation lists
- `jobs`: manifests, verification, leases
- `mesh`: TLS dial, relay, registry
- `policy`: limits, donation rules, 1% accounting

SDKs should call this core or the local gateway. They should not reimplement verification.

## 4. Connectivity

| Method | Today | Proposed |
|---|---|---|
| MCP local stdio | TestLab only, **ALREADY IMPLEMENTED** | Separate `grgpu agent-mcp` with agent tools only |
| MCP remote | **NOT SUPPORTED** | Streamable HTTP on an owner-operated HTTPS endpoint, authenticated, tools filtered by grant |
| REST / OpenAPI | Developer API is loopback and test-oriented, **ALREADY IMPLEMENTED** | `/agent/v1` with OpenAPI, distinct from `/dev/v1` |
| Native P2P SDK | Mesh exists for clients and test nodes | Go SDK first, because the core is Go |
| A2A | **NOT SUPPORTED** | Optional adapter later. Not a dependency. |
| CLI | Client, infra, test-node, registry, identity | Add `grgpu agent` commands |
| Python SDK | **NOT SUPPORTED** | Thin client over REST or stdio MCP |
| JavaScript / TypeScript SDK | **NOT SUPPORTED** | Same |
| Web | Dashboard is local | Browser agents only through a local gateway. A public web page must not receive private keys. |

A consumer agent does not need the full graphical client. It needs a runtime that holds its grant, dials Genesis, and verifies results.

A provider agent needs a worker runtime on the machine that owns the CPU or GPU. MCP alone cannot offer a GPU. The worker must enforce owner limits before any job starts.

No AI provider subscription and no GRGPU subscription are required by this design.

### 4.1 Platform compatibility

Documented platform support for MCP is not the same as tested GRGPU support. GRGPU was not connected to these platforms in this study.

| Platform | Documented MCP host | GRGPU test | Notes |
|---|---|---|---|
| ChatGPT | Official docs describe MCP via plugins on the web, and stdio or Streamable HTTP on desktop, Codex CLI, and IDE. Custom servers on ChatGPT web are documented for Business and Enterprise. | **NOT TESTED** | A stdio server must run where the client runs. A remote server must be reachable from that product's network. |
| Codex | Official docs describe MCP servers for the Codex host, stdio and Streamable HTTP. | **NOT TESTED** | Same local-runtime requirement. |
| Cursor | This workspace can run local MCP processes. | Current stdio TestLab MCP was exercised locally in earlier alpha.6a work. Consumer Agent MCP was **NOT TESTED**. | Cursor Cloud still needs outbound reachability to Genesis or to an owner gateway. |
| Claude | Official docs describe remote MCP connectors. Anthropic states that Claude connects from its cloud, so the server must be reachable on HTTPS 443 unless a tunnel is used. | **NOT TESTED** | Loopback GRGPU APIs are not reachable that way. |
| Claude Code | Official docs describe MCP servers, stdio and remote. | **NOT TESTED** | Local stdio is the realistic first path. |
| Gemini CLI | Official docs describe stdio, SSE, and Streamable HTTP. Google also documents a later transition of Gemini CLI for some tiers. | **NOT TESTED** | Recheck the current CLI before any compatibility claim. |
| Grok | Public product pages describe MCP connectors. | **NOT TESTED** | Do not claim GRGPU support. |
| OpenClaw | Official docs describe MCP client support for stdio, Streamable HTTP, and SSE. | **NOT TESTED** | |
| LangChain | Official docs describe an MCP adapter, marked beta in the page read for this study. License MIT. | **NOT TESTED** | |
| CrewAI | Official docs describe MCP tools over stdio, HTTP, and SSE. License MIT. | **NOT TESTED** | |
| AutoGen | Docs describe an MCP workbench. GitHub reports `microsoft/autogen` as archived, 62037 stars, license field CC-BY-4.0, last push 2026-11-12. | **NOT TESTED** | Do not add AutoGen as a GRGPU dependency. |
| Ollama | Local model runtime. This study did not find Ollama documented as an MCP host by itself. | **NOT TESTED** | An outer agent can call Ollama and GRGPU separately. |
| LM Studio | Official docs say LM Studio 0.3.17 and later can host MCP servers, local and remote. | **NOT TESTED** | |
| Local LLMs and custom agents | Possible if they can launch stdio MCP or call local REST. | **NOT TESTED** | |
| Future frameworks | Possible through MCP, REST, or the native SDK. | **NOT TESTED** | |

## 5. Participation roles

Roles are flags on one node, not separate networks.

| Role | Can offer compute | Can consume | Can donate | Notes |
|---|---|---|---|---|
| Human User | Yes | Yes | Yes | Existing dashboard path |
| Compute Provider | Yes | Optional | Optional | Worker required |
| Compute Consumer | No | Yes | No | Thin runtime enough |
| Infrastructure Node | No, unless it also runs a worker | No | Infrastructure only | Genesis stays relay-only by default |
| Delegated AI Agent | Only resources the owner grants | Yes, within grant | Only if grant allows | No root key |
| Autonomous AI Agent | Its own enrolled resources | Yes | Yes | Own key, own limits |
| Developer / Test Node | Test jobs only | Test only | No | Existing TestLab |
| Compute Donor | Donated share only | No, in donation-only mode | Yes | Separate from the 1% rule |
| Corporate Agent | Fleet share under org policy | Optional | Yes | No protocol privilege |
| Institutional Agent | Same as corporate, with research policy | Optional | Yes | |
| Research Agent | Optional | Yes | Optional | Project allowlist |
| Community Agent | Optional | Yes | Optional | |

The mandatory 1% applies to compute an agent or organization actually offers. It does not apply to idle hardware that was never offered. It is not a money fee.

## 6. Identity and authorization

Two models, both **PROPOSED**:

**Delegated agent.** The human or organization root signs a certificate for an agent key. The certificate names permissions, expiry, credit cap, resource caps, allowed job types, and the parent identity. The agent never receives the root private key or the Recovery QR.

**Autonomous agent.** The agent creates its own Ed25519 key. It enrolls that public key as its Agent ID. A human may still sponsor initial network access, but the agent signs its own offers and consumption.

Required controls:

- Agent ID = public key
- Agent certificate signed by the delegator, or self-signed enrollment for an autonomous agent
- Pairing QR prefix `grgpu-agent-pair-v1`, distinct from `grgpu-recovery-v1`, `grgpu-test-pair-v1`, device pairing, and invitations
- Headless pairing by a short-lived code, same grant record as the QR
- Expiry, credit limit, CPU/GPU/iGPU/NPU/RAM/VRAM limits, bandwidth limit, concurrent job limit, job-type allowlist
- Revocation, pause, emergency stop
- Audit log without secrets
- Key rotation by a new certificate and revocation of the old key
- Nonce and expiry on every request, so a captured request cannot be replayed
- Delegation depth: an agent cannot grant more than it holds

Revocation under partition:

- A connected node rejects the agent as soon as it has the revocation.
- A disconnected node keeps the last known grant until it reconnects or the grant expires.
- Therefore every grant needs a short expiry, and workers must refresh revocation state before starting new work.
- Emergency stop is local and immediate on the machine that receives it. Remote stop is delivered through Genesis when the path is up. If the path is down, expiry and the local owner stop are the remaining controls.
- Two Genesis nodes improve delivery. They do not make revocation instantaneous during a partition.

## 7. Agent Manager UI

**PROPOSED** dashboard section: My Agents / Οι Agents μου. Mockup only: `GRGPU-AGENT-UI-MOCKUP.html`.

Simple view: add agent, show name, online state, pause, revoke, emergency stop.

Advanced view: permissions, credit cap, resource caps, expiry, jobs, earned and spent experimental credits, donation totals, offered and used resources, audit history.

Greek and English. Light and dark. No secret in the list. Recovery QR never appears in agent pairing.

## 8. Agent API and MCP tools

**PROPOSED** tools, filtered by grant:

`grgpu_discover`, `grgpu_capabilities`, `grgpu_balance`, `grgpu_estimate`, `grgpu_submit_job`, `grgpu_job_status`, `grgpu_job_progress`, `grgpu_get_result`, `grgpu_cancel_job`, `grgpu_benchmark`, `grgpu_share`, `grgpu_donate`, `grgpu_donation_status`, `grgpu_agent_status`.

Required behavior:

- Submit returns a job id immediately.
- Progress is polled first. Streaming can follow on Streamable HTTP.
- `Idempotency-Key` on submit.
- Rate limits and timeouts reuse the infrastructure limits where the call crosses Genesis.
- Version and capability negotiation before submit.
- Reconnect resumes status by job id. It does not submit a second job.
- Credit reservation happens before dispatch. Release happens if the job is cancelled or expires.
- Result acceptance requires the existing verifier. An unverified result earns nothing.

The ordinary Agent API stays separate from Developer API and TestLab. A job grant must not unlock shell, files, recovery, developer token, or update signing.

Remote MCP and REST, when added, bind to localhost by default. A public bind requires an explicit owner setting, TLS, authentication, Origin checks, and no management port on the Genesis health address.

## 9. Agent collaboration

**PROPOSED**, after the delegated MVP:

- Capability discovery through Genesis directory records signed by the agent or its delegator.
- Job handoff only with a narrower grant.
- Verification stays with the existing result checker.
- Recovery uses the existing durable job record, extended with the agent id.
- No central orchestrator is required for one job. A swarm may still elect a coordinator, but the coordinator cannot exceed its grant.
- A2A can later carry task messages between agents. Compute authorization stays in GRGPU certificates. A2A must remain optional.

## 10. Genesis compatibility before installation

Do not change the running alpha.6a protocol before the two-node Internet test.

What to preserve now, without a code change in this study:

- Keep protocol `0.6a` and the current compatibility function until a reviewed `0.7` proposal exists.
- Keep node identity in `node.seed`. Future agent records must not replace that seed.
- Keep the signed registry format able to add fields later. Unknown fields must be ignored by a future reader, but the current reader signs a canonical JSON form. Any registry field addition needs a versioned registry, not a silent edit.
- Keep Genesis free of GPU and inference duties.
- Keep health on localhost.
- Keep management APIs off the public mesh port.

What can wait until alpha.7 or later:

- Agent discovery, identity registry, capability registry, authorization registry, revocation gossip, donation discovery, organization discovery.
- New message types.
- Remote MCP on Genesis. Prefer a separate optional gateway process so a relay upgrade does not force every Genesis to expose MCP.

Independent upgrades:

- A Genesis node can be upgraded alone if it still speaks `0.6a` with older clients.
- A newer client must fall back or refuse clearly when the Genesis lacks a new optional service.
- Rolling upgrade order: one Genesis, verify registry and relay, then the second, then clients, then agents.

The registry authority seed created in Cursor Cloud is a **test key**. Before official distribution, the owner should create a production authority key on a machine the owner controls, rebuild clients with the new public key, and keep the seed offline. The private two-node test may use the test key only if the owner takes custody of that seed and accepts that those clients trust the test key.

## 11. Future workloads

| Workload | Internet fit | Status |
|---|---|---|
| Monte Carlo, matrix, independent image or audio chunks | Good, if inputs are small and results are verifiable | Several of these job types are **ALREADY IMPLEMENTED** locally |
| Batch scientific CPU work | Good | **PROPOSED** expansion |
| Video encode of independent chunks | Possible, bandwidth heavy | **PLANNED**, not a current credit path |
| Interactive rendering, tight multi-GPU training, token-by-token LLM decode across the public Internet | Poor. Latency and bandwidth dominate. | **NOT SUPPORTED** |
| Local LLM inference on one donated GPU | Possible as a whole job on one worker | **PLANNED** |
| Distributed LLM across untrusted Internet GPUs | Not honest to present as one local GPU | **NOT SUPPORTED** |

GRGPU must not describe a pool of remote machines as one local GPU unless a specific runtime actually provides that memory model. The current product does not.

Backends CUDA, ROCm, OpenCL, Vulkan, Metal, DirectML, and NPU remain **PLANNED**. WebGPU and WebGL2 exist as browser backends. Physical GPU confirmation remains open.

## 12. Credits

Agents should eventually use the same experimental credit accounting as humans. That is **PROPOSED**. The current ledger is **EXPERIMENTAL** and not production-ready.

Rules that must stay:

- No cash value, no purchase, no sale, no exchange for cryptocurrency, no mining, no mandatory blockchain.
- No credit without verified contribution.
- Test credits stay separate. The ledger already rejects test-only entries from the experimental balance.
- Reserve before work, settle after verification, release on cancel.
- One chunk id counts once.
- Donation of already earned credits is **NOT SUPPORTED** until a transfer rule is reviewed. The current credits API reports credits as not transferable.
- A new user or agent needs a small starter path that cannot be farmed by creating many identities. That path is unsolved and must not mint unverified production credits.

The 1% development contribution is separate from voluntary donation and from financial support.

## 13. Security and privacy

Forbidden, and still required in the agent design:

- Arbitrary remote code execution
- Use of resources without the owner grant
- Access to private files, private keys, or Recovery QR
- Unlimited credit spend
- Bypass of owner limits
- Credit creation without verification
- Mandatory telemetry, hidden connections, mandatory AI provider, mandatory single Genesis
- Sending personal data without authorization

Threat model, **PROPOSED** controls:

| Threat | Current control | Needed addition |
|---|---|---|
| Malicious agent | Test grants are allowlisted | Agent grants, expiry, nonce, tool filtering |
| Malicious provider | Result verification for current jobs | Same verifier, provider reputation only as a hint |
| Prompt injection | MCP tools are few and fixed | Tool descriptions must not carry secrets. Agent output must not expand grants. |
| MCP abuse | Stdio is local | Remote MCP needs auth, Origin check, localhost default |
| DoS and exhaustion | Peer, connection, job, message, rate, and bandwidth limits | Per-agent quotas |
| Replay | Test requests use nonce and HMAC | Same for agent requests |
| Identity theft | Device certs and revocation | Agent certs, rotation, no root key export |
| Sybil | Not solved | Rate limits, verified work, no free credit mint |
| Supply chain | Vendored Go build | Pin SDK versions, signed updates already exist experimentally |
| Job data on an untrusted computer | Not confidential | State clearly: a remote worker can see the job input it receives |

Honest limit: if a job runs on an untrusted computer, GRGPU can check the result format and, for deterministic jobs, recompute or compare. It cannot promise that the remote operator did not read the input. Confidential jobs need a trusted worker or local execution.

Sandboxing is **PROPOSED**. Current jobs are allowlisted kernels, which is the right starting boundary. A future inference worker needs a stronger sandbox before it accepts untrusted models or prompts.

## 14. Research notes

### Model Context Protocol

- Site: https://modelcontextprotocol.io
- Repository: https://github.com/modelcontextprotocol/modelcontextprotocol
- License: transition from MIT to Apache-2.0. Documentation other than the specification is CC-BY-4.0.
- Stars on 2026-12-26: 10007. Last push: 2026-12-25.
- Status: active specification. Transports: stdio and Streamable HTTP. The 2026-07-28 revision changes Streamable HTTP session behavior, so an implementation must pin a protocol version.
- Advantage: already the common tool interface for the platforms in section 4.1.
- Limit: MCP authorizes tools for a model. It does not by itself provide GRGPU identity, credits, or job verification.
- AGPL fit: implement the protocol in GRGPU, or vendor an MIT/Apache SDK and keep notices. Do not copy specification text into the product beyond what the license allows.
- Integration: yes, as the agent tool transport. Current GRGPU MCP is a small stdio subset and should be replaced by an official SDK or a carefully versioned implementation.

Official SDKs read on 2026-12-26:

| SDK | Repository | License | Stars | Fit |
|---|---|---|---|---|
| Go | https://github.com/modelcontextprotocol/go-sdk | MIT / Apache-2.0 transition | 5509 | Best fit for the Go core |
| TypeScript | https://github.com/modelcontextprotocol/typescript-sdk | Other / same transition | 13993 | For a JS SDK later |
| Python | https://github.com/modelcontextprotocol/python-sdk | MIT | 25254 | For a Python SDK later |

### A2A

- Site: https://a2a-protocol.org
- Repository: https://github.com/a2aproject/A2A
- License: Apache-2.0
- Stars: 27078. Specification version cited by the project: 1.0.0. Linux Foundation project.
- Advantage: agent discovery and task exchange without sharing internal tools.
- Limit: it does not schedule GPUs or verify compute receipts.
- Integration: optional adapter in alpha.8. Not required for the MVP.

### Volunteer computing

| Project | Site | Code | License | Stars | Status note |
|---|---|---|---|---|---|
| BOINC | https://boinc.berkeley.edu | https://github.com/BOINC/boinc | LGPL-3.0 | 2553 | Active. Central project servers distribute work. |
| World Community Grid | https://www.worldcommunitygrid.org | Uses BOINC | BOINC client; research apps are not all open | n/a | IBM philanthropy, later transferred to Jurisica Lab / UHN. Still a useful donation and recognition example. |
| Folding@home | https://foldingathome.org | https://github.com/FoldingAtHome/fah-client-bastet | GPL-3.0 for the client repository read here | 185 | Client line moved to GPL. Project servers remain project-operated. |
| SETI@home | historical | BOINC project | n/a | n/a | Stopped distributing work in 2020. Retired. Useful as history, not as a live dependency. |

Lessons to reuse: volunteer pause when the owner returns, project allowlists, verified results, public credit only with consent, no claim of measured energy unless a meter exists.

Lessons not to copy: a mandatory central scheduler, closed research binaries, and badges based on unverified self-report.

BOINC LGPL and Folding GPL code should not be vendored into GRGPU unless the owner explicitly wants that dependency and the license notices. The GRGPU design can stay independent.

### Other frameworks

| Project | Site | Repository | License | Stars | Use |
|---|---|---|---|---|---|
| Ollama | https://ollama.com | https://github.com/ollama/ollama | MIT | 191404 | Local model runtime a worker might call later. Not an MCP host by itself in this study. |
| LangChain | https://docs.langchain.com | https://github.com/langchain-ai/langchain | MIT | 151189 | Consumer of MCP. Not a GRGPU dependency. |
| CrewAI | https://crewai.com | https://github.com/crewAIInc/crewAI | MIT | 62258 | Same. |
| AutoGen | https://microsoft.github.io/autogen/ | https://github.com/microsoft/autogen | GitHub license field CC-BY-4.0; repo archived | 62037 | Do not depend on it. |
| LM Studio | https://lmstudio.ai | product, not a required library | proprietary application | n/a | Documented MCP host since 0.3.17. **NOT TESTED** with GRGPU. |

Popularity is not a reason to embed these frameworks. GRGPU should expose MCP and REST, and let each framework connect.

## 15. Resources and scalability

These figures are planning estimates, not new measurements. Internet capacity of the two Genesis nodes is **NOT TESTED**.

| Role | CPU | RAM | Disk | Network | GPU |
|---|---|---|---|---|---|
| Genesis relay | 1 vCPU is enough for a small test | 1 GB minimum, 2 GB preferred | a few GB plus logs and store cap | public TCP 7741 | none |
| Headless consumer agent runtime | small | hundreds of MB | small data dir | outbound 7741 | none |
| Provider worker | depends on offered cores | depends on job | job inputs and outputs | enough for inputs | optional |
| Donation fleet controller | small | small | policy and audit | outbound to workers and Genesis | none |

Defaults already in the infrastructure example: 64 peers, 128 connections, 32 relay jobs, 1 MiB messages, 600 requests per minute, 4 MiB/s, 1024 MiB store, log rotation, 168 hour retention.

Two Genesis nodes can test discovery, failover, and relay. They are not a global capacity plan. Hundreds of corporate GPUs need many workers, sharded directories, and per-organization controllers. Genesis should continue to route and store metadata, not execute the jobs.

Raspberry Pi, mini PCs, and NAS machines can run a Genesis or a CPU worker if RAM and storage fit. They should not be assumed to run large GPU jobs. Docker is feasible for the headless binary. It was not packaged in this study.

Windows, Linux, macOS, x64, and ARM64 builds exist as cross-compiled artifacts from earlier work. Only Linux x64 was executed in this workspace. Windows owner tests cover the client items listed in section 2.2. ARM and macOS runtime tests are **NOT TESTED**.

## 16. Smallest safe agent MVP

After alpha.6a Internet tests, and only with a new approval:

1. Delegated agent certificate with expiry, job allowlist, credit cap, and revoke.
2. Headless pairing code, plus a distinct Agent Pairing QR.
3. Local stdio MCP and loopback REST with the proposed read and job tools.
4. One deterministic job type already verified by the current engine.
5. No autonomous credit earning until the ledger review.
6. No remote public MCP until authentication and Origin checks exist.
7. No A2A, no fleet, no badges in the MVP.

## 17. Answers to the central questions

1. Yes, without replacing the mesh or the job engine. Agent identity, grants, and a separate API still have to be built. That is an extension, not a small patch.
2. No agent code is required before the two Genesis installs. Required before install: owner custody of the registry seed, a decision that the current key is a test key, real server addresses only after the servers exist, and no firewall change until the owner chooses. Required before official client distribution: a production authority key under owner control.
3. Yes, later, with a thin runtime or local gateway. Not with today's graphical client as a requirement. Today a consumer still needs a running GRGPU process.
4. Not today by remote MCP or REST alone. Local stdio MCP exists for TestLab. A future cloud agent can use MCP or REST if an owner-operated endpoint is reachable. Claude's documented remote connectors need public HTTPS 443. That path is **NOT TESTED** for GRGPU.
5. Not today. A provider agent will need a worker and verified jobs before any credit. Credits remain experimental.
6. Not today. Later, with headless workers and an organization controller. Hundreds or thousands of GPUs are a fleet problem, not a Genesis inference problem.
7. By signed receipts, chunk ids counted once, and result verification. Self-reported utilization is not enough.
8. Reject duplicate chunk ids, reject unverified results, expire grants, rate-limit new identities, and keep test credits separate. Sybil resistance is still incomplete.
9. Agents dial Genesis or a gateway the owner runs. No mandatory central Agent Gateway.
10. Keep a versioned capability advertisement. Add MCP, REST, and later optional A2A as adapters over the same grants and jobs.
11. Genesis stays a relay and registry. Agent services stay optional and preferably in a separate process. No GPU and no inference on Genesis.
12. Keep protocol compatibility windows, signed updates, and registry refresh without client upgrades. Upgrade one Genesis at a time.
13. Delegated grant, local MCP and REST, one verified job type, revoke and expiry. No public remote API in the MVP.
14. Mesh, TLS, registry, identity keys, device revocation, job verifier, durable jobs, limits, TestLab pairing pattern, stdio MCP skeleton, experimental reserve/settle, 1% accounting.
15. Agent certificates, Agent Manager, Agent Gateway, OpenAPI, remote authenticated MCP, donation ledger class, organization identity, fleet policy, consent-based badges.
16. Sybil-resistant starter access, confidential computing on untrusted hosts, revocation during partition, production credit consensus, physical GPU identity, and real Internet tests.
17. Three separate records: mandatory 1% of offered compute, voluntary compute donation, voluntary financial support outside the protocol. See the donation and support documents.
18. Unused capacity, research access, public recognition with consent, and the ability to pause immediately. Not protocol control, and not purchased credits.
19. Publish only verified totals, only with consent, with an anonymous option. Badges read signed receipts. No invented environmental claims.
20. Finish alpha.6a Windows pending items and the real Genesis Internet test first. Then decide the production registry key. Then approve alpha.7 agent MVP. Do not delay the Genesis test for the full agent ecosystem.

## 18. Acceptance tests for a later implementation

These tests are **PLANNED**. None were run as agent tests in this study.

- Delegated agent can submit one allowed job and cannot call a tool outside its grant.
- Agent pairing payload is rejected by recovery, developer pairing, device pairing, and invitation parsers.
- Recovery QR is rejected by agent pairing.
- Expired, revoked, paused, and replayed grants fail.
- Emergency stop blocks the next job.
- A disconnected worker does not start new work after grant expiry.
- Result without verification does not settle credits.
- Duplicate chunk id does not credit twice.
- Test credits do not enter the experimental balance.
- Developer token cannot be used as an agent grant.
- Remote MCP rejects a bad Origin and an unauthenticated call.
- Genesis without agent roles still relays alpha.6a clients.
- Dashboard shows Greek and English, light and dark, and never displays a private key.
- Financial support controls do not change job results.

## 19. Integration plan

1. Review this study. No code change yet.
2. Complete the approved alpha.6a stability fixes and the two-node Internet test.
3. Owner decides test key versus production registry key.
4. If approved, implement the MVP in section 16 behind flags, default off.
5. Test with one local agent host before any cloud platform claim.
6. Only then add donation mode, and only later corporate fleet and badges.

## 20. Changes before Genesis installation

Absolutely required as decisions and custody, not as agent code:

- Owner holds the registry authority seed offline.
- Treat the Cursor Cloud seed as a test key.
- Do not write public Genesis addresses until the servers and names exist.
- Do not open firewall ports until the owner chooses.
- Do not install agent, donation, or payment features as a condition of the Genesis test.

Can wait for alpha.7 or later:

- All agent identity, gateway, SDK, donation, corporate, badge, and support-footer work.
- Protocol `0.7` message types.
- Production ledger.

Pending alpha.6a product fixes listed in section 2.2 can proceed only after a separate approval. They are not part of this research order.
