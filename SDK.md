# GRGPU ∞ · Job API · alpha.6

The local API is versioned with the application. It accepts only allowlisted job types. A peer cannot submit a program, shader or shell command.

## Local endpoints

All calls are `POST` to `/api/<name>` on the loopback UI port, with header `X-Genesis` set to the session token.

- `job-submit` runs an allowlisted job locally, verifies it, and returns a result. Free sharing does not change credits.
- `job-remote` sends an allowlisted job to a peer reached through the Genesis mesh.
- `job-status` returns recent local alpha.6 jobs.
- `meter` returns classified measurements. Credits come only from `Verified` work.

## Job request

```json
{"type":"montecarlo-v1","samples":2000,"seed":7,"chunk":0,"chunks":1}
```

Supported types: `mandelbrot-i32-v1`, `image-resize-v1`, `image-convert-v1`, `image-compress-v1`, `batch-image-v1`, `audio-convert-v1`, `audio-analyze-v1`, `matrix-i32-v1`, `montecarlo-v1`.

Video, rendering, distributed AI and LLM execution are reserved names only. They are not executable in alpha.6.

## CLI

```sh
grgpu identity create
grgpu identity recover '<recovery-qr-content>'
grgpu genesis -config genesis.json
grgpu developer init
```
