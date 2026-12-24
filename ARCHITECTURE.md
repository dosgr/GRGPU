# GRGPU ∞ · ARCHITECTURE

[Job engine](DISTRIBUTED.md) · [Station](SERVER.md). Discovery stores encrypted short-lived records. Each requester schedules independently. A relay carries an opaque stream between consenting endpoints. [RustDesk server](https://github.com/rustdesk/rustdesk-server) and [UltraVNC](https://github.com/ultravnc/UltraVNC) informed role separation only. No fork or source import. [libp2p](https://docs.libp2p.io/concepts/hole-punching/) remains the inner transport.
```mermaid
flowchart TD
 A[Requester] -->|Direct| B[Provider]
 A -->|Card| R[Rendezvous]
 B -->|Card| R
 A -->|TLS| S[Relay]
 B -->|TLS| S
 A --> C[Provider 2]
 A --> D[Local CPU]
```


Each agent owns both roles. Go embeds the local UI. mesh.go handles discovery, access.go pairs devices, api.go enforces local sessions, hardware.go monitors limits, work.go schedules, renders and verifies. Optional relays carry ciphertext. The website can disappear without stopping existing peers.

```mermaid
flowchart TD
 A[Requester] --> B[Local tile queue]
 D[mDNS / PEX / private DHT] --> B
 B --> C[Provider A ACL]
 B --> E[Provider B ACL]
 C --> F[CPU or WebGPU]
 E --> G[CPU or WebGPU]
 G --> H[CPU verification]
 F --> H
 H -->|retry| B
 H -->|verified| I[PNG and optional test credits]
```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
