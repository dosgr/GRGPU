[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

# GRGPU ∞ · NAT TRAVERSAL

The private client profile uses TCP IPv4. After the Station listener starts, GRGPU sends a STUN Binding request through the already vendored `pion/stun` library and records the mapped IPv4 address. STUN does not open a port and does not replace a relay.

Station cards keep `Address` as the first choice and add a signed `Candidates` list, tried in this order: the address you type, the STUN-mapped address with the listen port, a UPnP or NAT-PMP mapping only after you opt in, each local non-loopback IPv4 address, then loopback. In VirtualBox NAT the guest address `10.0.2.0/24` stays in the list for local checks, and the public or forwarded address is preferred when it is known. If the forwarded port differs from the listen port, enter `host:port` in Advertise.

Connection codes still use a temporary libp2p host. They add the STUN-mapped address for that TCP port, keep identity checks, try LAN and public candidates before private ones, then fall back to Station relays. The code carries the private Station card when the issuer has one, so the other computer can use that relay without a separate card exchange. The code also carries the issuer ID.

UPnP and NAT-PMP stay off until the Infrastructure Center checkbox, the Station checkbox, `-map-port`, or the local `map-port` action is enabled. A failed mapping leaves the other candidates in place.

Diagnostics report Direct, Behind NAT, CGNAT, VirtualBox NAT or Loopback, and whether that class is confirmed or estimated. Confirmed means a local interface or the STUN mapping directly shows it. Estimated means STUN did not answer and the class is inferred from local addresses. The Station also dials its listener and the advertised address from the same host. A successful local dial does not prove that another network can connect. A second computer remains the reachability check.

If Station is running on this computer, the client reads its card automatically. A new connection code carries that private card. The other computer imports it, tries direct candidates, then uses the first Relay that answers ping. On the same computer the client prefers loopback when the card names a local address. A lost Station path reconnects with backoff. CGNAT usually still needs a reachable Station relay.

This flow aims for the same practical sequence as common remote-desktop tools: try a direct path, then a user-chosen relay, without a mandatory GRGPU coordinator. libp2p Circuit Relay v2, AutoNAT and DCUtR remain separate from Station. Station fallback carries private pairing and group traffic through an outbound path and does not upgrade that path with DCUtR.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
