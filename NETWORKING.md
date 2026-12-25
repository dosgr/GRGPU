[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

# GRGPU ∞ · NETWORKING

Alpha 4 connects with an ID and a temporary code. The code carries the pairing secret and, when present, the Station card. Direct and LAN paths are tried before Relay. A short code works only when both computers can already reach the same Station. The Copy button places labels with the code; paste the code itself into Connect. The owner completed bidirectional remote CPU jobs over the Internet through Relay. See [Known Limitations](KNOWN_LIMITATIONS.md).

Alpha 1 collapses malformed link, clock, address, connection and pairing failures into one error. Its ephemeral TCP pairing host explicitly disables libp2p relay. Zero DHT and PEX peers cannot bootstrap a different private group. These are confirmed implementation limits. No packet trace or controlled WAN reproduction establishes which condition affected the two Windows devices. Alpha 2 validates the checksum, recipient hint, time and addresses locally before dialing, then uses configured Station fallback.

[Quick start](QUICK_START.md) · [Protocol](PROTOCOL.md)

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
