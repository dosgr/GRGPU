# GRGPU ∞ · v0.1.0-alpha.6

Experimental development build. Not a public release. Published alpha.5b is unchanged.

## Completed in this build

- Version set to `0.1.0-alpha.6`.
- Existing Mandelbrot, Station relay and sharing controls remain.
- Identity create, Recovery QR image, storage confirmation and recovery.
- Device certificate pairing and revocation.
- Credit quantum arithmetic with 8 decimal places.
- Experimental ledger rules for reserve, settlement `1250 → 870`, double-spend rejection, and rejection of test credits.
- Signed compute receipts bound to a device certificate.
- Job engine for Mandelbrot, image resize, conversion, experimental compression, batch images, audio conversion, experimental audio analysis, integer matrices and Monte Carlo.
- Local chunk scheduling with one reassignment attempt. A verified chunk is counted once.
- Genesis node command, TLS 1.3 mesh, config, health check, systemd unit and optional Docker file.
- Three-relay cooperation, concurrent jobs and relay failover tested on local loopback.
- Dashboard cards, optional 1% contribution, and an offline bilingual Help Center.
- Local Job API notes in `SDK.md`.

## Experimental

- Credits, GDCL replication, multi-device shared balance, Superuser test credits, and the optional 1% development contribution.
- Image compression and audio analysis.
- Cross-relay routing. Direct connection remains preferred by the existing client path.
- Same-operator Genesis replicas. They are not public Byzantine validators.

## Known limitations

- Credits have no monetary value and are not publicly finalized.
- Free sharing does not change the experimental balance.
- Recovery QR loss is permanent. Administrators and Superusers cannot restore it.
- The Recovery QR restores the identity key. Credits return only if verified replicas are found.
- Video, rendering, distributed AI and LLM execution are not implemented.
- NPU is not implemented.
- Camera scanning of the Recovery QR is not implemented. The QR can be stored as an image or as text.
- Genesis pins are optional. Without a pin, the first encrypted connection records the relay key.
- The 131072-byte legacy protocol is unchanged. New jobs use the local API and the mesh path.
- GO-2024-3218 remains open. DHT values stay disabled.
- Windows, macOS and ARM64 binaries in this workspace are cross-compiled and were not run here.

## Run

```sh
go test -mod=vendor -trimpath .
./grgpu -dir ./data -open
./grgpu genesis -config genesis.example.json
```
