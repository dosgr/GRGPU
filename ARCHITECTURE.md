# GRGPU ∞ · ARCHITECTURE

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
