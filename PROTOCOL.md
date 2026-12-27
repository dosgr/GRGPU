# GRGPU ∞ · v0.1.0-alpha.6d

[Current architecture / Τρέχουσα αρχιτεκτονική](docs/alpha6d/Technical.md) · [Guide / Οδηγίες](docs/alpha6d/Guide.md) · [Windows](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md)

## Historical reference / Ιστορικά στοιχεία

## v0.1.0-alpha.5b · GPU Fix, WebGL2 Backend & Stability Update

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.



Remote WebGL2 now supports verified tiles. Explicit render requests and results use Info.Engine. Existing both grants cover CPU and WebGPU only. Use webgl2 or all for WebGL2. Use the same version on both ends. See the manual for current behavior. Earlier notes below are historical.

# GRGPU ∞ · PROTOCOL

Station v1 is a separate private gateway. Signed grgpu://station/ cards carry Address, Pin, Token, Role, optional Candidates, Expires, Signature. Address remains the first dial target. Candidates are additional host:port values covered by the same signature. Authenticate the card out of band. Pin TLS 1.3 to its Ed25519 key. Send one JSON object up to 8192 bytes containing Token, Op, Room, Slot, Value. ping checks service, list exchanges encrypted rendezvous records, wait and dial pair matching slots. Reply OK and optional Values precede raw stream forwarding. Use [wire implementation](infra/infra.go) and [inner bridge](bridge.go) for exact encoding. Station never grants compute permission. See [dispatch](DISTRIBUTED.md).

## Pairing and authorization

grgpu://invite/ followed by unpadded base64url JSON {Check, Created, Target, Issuer, Version, Secret, Addresses, optional Stations, optional Cards, Expires}. Issuer is the creator peer ID. Stations holds up to four relay pins. Cards holds the matching private Station cards, including the Station token, so the recipient can use the relay without a separate card exchange. Secret is a temporary 32-byte PSK in hex. Expires is Unix seconds. A short code is an 8-character lookup key stored encrypted on a Station that offers discovery. The short code works only for a client that can already open that Station. The recipient uses its persistent Ed25519 identity on the temporary libp2p host. On /grgpu/pair/1 the issuer checks the optional target ID and deadline, atomically consumes the active ticket, then streams one JSON {Group, Addresses} with the durable group secret through the secured channel. Join restarts with supply disabled. Only one outstanding ticket per issuer. Do not log either payload.

permission.json example for local grant input

    {"ID":"FULL_PEER_ID","Engine":"cpu","Seconds":900}

Options cpu, webgpu, both. Zero seconds means permanent. Local revoke and block take ID. Provider checks grant, mode and budget on every tile. Use separate data directories from earlier builds. The caps field Authorized is required for scheduling.

## Network contract


Private libp2p swarm PSK of 32 random bytes, encoded as 64 lowercase hex characters at rest and within the encrypted pairing reply. The group label is the first 12 hex characters of SHA-256 of those 32 bytes. Each peer generates its own Ed25519 key. IPv4 TCP, libp2p default secure transports (TLS 1.3 or Noise) and Yamux, optionally Circuit Relay v2. The negotiated protocol identifier /tls/1.0.0 refers to libp2p's protocol, not TLS 1.0. No fixed Internet hostname. Use an out-of-band invitation, saved addresses or mDNS service _grgpu._udp. A native Circuit v2 relay must belong to the same group.

Run Kademlia in server mode with ProtocolPrefix /grgpu, empty built-in bootstrap list, value records disabled. The libp2p routing discovery namespace grgpu/GROUPLABEL/render-v1 names discoverable agents including those not currently sharing. Resolve capabilities before using any purported provider. PEX returns up to 24 hints. Initiated connections from the application are throttled to six concurrent attempts and approximately 48 peers. This is not a global network resource guarantee. The DHT library maintains its own routing connections. DHT hits and PEX reports count records seen, including repeats.

One JSON request per /grgpu/genesis/0.1.0 stream, followed by CloseWrite, one JSON reply and EOF. UTF-8 Go field names, base64 for byte slices, 131072 bytes maximum for either direction. Decoder rejects unknown fields, oversized frames and trailing objects. Null and zero values of unused fields are permitted. Never interpret any field as executable text, shell input, source code, file path, remote URL or shader. A conforming sender emits unique field names and decimal integers. The transport authenticates the connection. There are no portable signed receipts.

- caps returns Info with Authorized, ID, Mode, Engine, Transport, HW, Busy, Addresses and Duty plus Peers. The receiver derives transport from the live connection and checks ID against the authenticated peer. HW includes CPU, GPU, OS, Threads, RAM, VRAM, Temp and Power. Units are MiB, °C and W. Missing readings are encoded as zero or empty string.
- render accepts Work with fields Type, Size, Iterations, Credits, Job, Y, Attempt. Size 128–1024 in multiples of 32. Iterations 32–1024. Job is 16 random bytes as lowercase hex. Y starts at 0, stride 32, strictly below Size. Attempt 1–100. The only allowed Type is mandelbrot-i32-v1.
- result echoes Work plus MS, Pixels and Credit. Pixels is base64 for 32 × Size bytes in row-major order. Error is a non-empty diagnostic on rejection. No raw image parser on the provider.
- receipt echoes the approved Work from the same authenticated requester after verification when both parties accept credits. The provider records a single test credit per requester, job and Y previously rendered with credits enabled. A lost receipt may leave unequal counters. Local tracking is capped at 50,000 keys. No redeemable value, no payment or escrow. The 99/1 Exchange remains outside this protocol.

Example request

    {"Kind":"render","Work":{"Type":"mandelbrot-i32-v1","Size":256,"Iterations":256,"Credits":false,"Job":"0123456789abcdef0123456789abcdef","Y":96,"Attempt":1}}

For column i and absolute row j compute cx = floor(i × 12288 / Size) − 8192, cy = floor(j × 12288 / Size) − 6144. Start x = y = k = 0. While k < Iterations and x²+y² ≤ 67108864 replace (x,y) simultaneously with (trunc((x²−y²)/4096)+cx, trunc(2xy/4096)+cy), increment k. Output (k mod 251)+1. No platform-dependent floating-point operations. Verification covers bytes before PNG compression. For 512×512 and 256 iterations the Go 1.27.5 grayscale PNG SHA-256 in the release test is ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0.

## Coordination and failure

Every requester keeps its own queue. One manifest per requester, eight in-flight shard workers, at most one per chosen remote peer. A provider permits a single active tile. No nested remote scheduling. There is no global scheduler, serialized auction, persistent distributed lease or global exactly-once execution. An attempt expires locally, up to 15 seconds of reserved provider time and a 22-second transport deadline. A shard retries on another eligible peer where possible, within a 35-second scheduling window and 100 attempts. A job has a 10-minute context deadline. A pause suspends new assignments without retracting in-flight requests. Already submitted GPU instructions cannot be preempted by this client. An interrupted request may finish on the remote side before expiration. Disconnected requesters do not migrate jobs. After restart explicitly resume a saved checkpoint or submit again.

The requester accepts only the expected job, attempt, row, parameters, length and every recomputed byte. Duplicate delivery cannot advance the local job twice via the same stream. A CPU check proves the mathematical output, not ownership of a GPU, energy expenditure, elapsed time or exclusivity. The only external commands used by the agent are local hardware queries, browser launch and local demo child processes. They are never provided by peers. The provider runs a bounded built-in function in the agent process, not a VM or OS sandbox. The only GPU kernel is static bundled WGSL. No external GPU driver or binary is downloaded.

## Local API and CLI

Run grgpu -dir data -open to start. For commands use the same -dir before the subcommand. The private file data/session contains Port and Token. HTTP POST to http://127.0.0.1:PORT/api/COMMAND with X-Genesis set to Token. API is local only. Do not share session links. Use a fixed -web port for the same PWA origin across restarts. A new process needs fresh authentication. The cached shell alone cannot join a swarm. For independent mobile frontends use a separately authenticated bridge in a future version, never expose this local HTTP port.

    grgpu -dir data status
    grgpu -dir data invite
    grgpu -dir data join - < private-invitation.json
    grgpu -dir data connect /ip4/192.168.1.25/tcp/4567/p2p/PEER_ID
    grgpu -dir data grant - < permission.json
    grgpu -dir data start - < policy.json
    grgpu -dir data submit - < manifest.json
    grgpu -dir data pause
    grgpu -dir data resume
    grgpu -dir data stop
    grgpu -dir data pause-job
    grgpu -dir data resume-job
    grgpu -dir data cancel
    grgpu -dir data quit

Redirection examples are for POSIX shell and Windows cmd.exe. The examples directory contains valid JSON. The CLI outputs JSON for status and submit. Output data/ID.png and data/ID.json are local. Use grgpu -dir data link to retrieve the private URL if browser auto-launch fails. After a group switch an agent automatically launched with -open reopens its GUI. Closing the window alone does not revoke consent.

## NAT and relay configuration

For stable compute addresses use a fixed -listen /ip4/0.0.0.0/tcp/4567 and an actually reachable address. Default listen port is ephemeral. Optional -map-port enables libp2p's router port mapping, subject to owner permission. Default hole punching is enabled for TCP, subject to platform, network and address conditions. No QUIC in this private profile. For an independently operated, publicly reachable peer use -relay-service and a dedicated -dir. Only enable it with permission to carry traffic. It assumes public reachability. Other members can use -relay /ip4/IP/tcp/PORT/p2p/RELAY_ID. This forces private reachability mode for AutoRelay. Reservations and advertisements can take minutes. For explicit relaying use /ip4/IP/tcp/PORT/p2p/RELAY_ID/p2p-circuit/p2p/DEST_ID after reservation. The libp2p default circuit limit is 128 KiB per direction and two minutes, so large jobs should upgrade to a direct path or may require another circuit. Relay success across Internet or CGNAT is not guaranteed. -mdns=false and -pex=false disable the respective discovery mechanisms. -local-only is for isolated loopback tests.

Network, API, local policy, fixed kernel and UI are separated across mesh.go, api.go, hardware.go, work.go and ui/. ARM64 builds use identical wire data. Mobile runtimes, app store distribution, NPU and autonomous browser peers remain future profiles.

Original documentation CC BY-SA 4.0.


[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
