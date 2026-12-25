[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

# GRGPU ∞ · INFRASTRUCTURE

Everyday connection uses the ID and the temporary connection code. Infrastructure Center remains available for a private or community Station.

Start private infrastructure from the GUI. Choose bundle, relay or rendezvous, a fixed TCP port or 0 for an automatic port, and an optional public IP, DNS name or `host:port`. GRGPU shows the detected public IP when STUN answers, checks the local listener, and offers one-click copy of the Station link. A same-computer check confirms the listener. Another network remains the reachability check.

The client on the same computer reads `station.card` from the Station folder automatically. A new connection code carries that card, so the other computer does not paste it. Saving a card in Infrastructure Center adds it and keeps cards already stored, up to four. Remove all clears the list.

Router port mapping stays off until you tick the box. GRGPU does not change the firewall or the router silently. Community Stations stay private and opt-in. There is no mandatory central server.

![Panel](docs/infra.png)

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
