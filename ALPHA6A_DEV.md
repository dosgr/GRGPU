# GRGPU ∞ · developer API, pairing, MCP · alpha.6a

The developer API is off unless the node starts with `-developer-api`. It listens only on `127.0.0.1`.

```sh
grgpu -headless -developer-api
grgpu mcp
```

Developer pairing QR uses `grgpu-test-pair-v1`. It is not a Recovery QR. A pairing expires, can be revoked, and can be stopped with Stop tests.

Allowed remote test operations: `ping`, `health`, `capabilities`, `identity-status`, `job-montecarlo`. Shell, file access, and private keys are rejected.

MCP tools: `grgpu_health`, `grgpu_capabilities`, `grgpu_infra_status`, `grgpu_test_run`.

alpha.6b local client operations, still on the loopback dashboard API: `network-explorer`, `presence-settings`, `presence-set`, `connect-public`, `donate-status`, `donate-start`, `donate-pause`, `donate-stop`, `support-config`. `infra-status` returns public names and omits connection endpoints. `infra-advanced` returns endpoints for authorized diagnostics. These operations do not open a new public port and do not grant compute by themselves.

This environment cannot reach the owner's Windows PCs. Automated tests here use local processes.

## Update

```sh
grgpu update verify manifest.json package PUBHEX
grgpu update apply manifest.json package PUBHEX DEST
grgpu update rollback DEST
```

Automatic updates stay off. Apply keeps the previous binary as `grgpu.prev`.
