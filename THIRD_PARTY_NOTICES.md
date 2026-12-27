# GRGPU ∞ · 6d · Addendum / Προσθήκη

github.com/skip2/go-qrcode · Tom Harwood · [MIT](vendor/github.com/skip2/go-qrcode/LICENSE) · golang.org/x/sys/windows/svc · [x/sys](vendor/golang.org/x/sys/LICENSE)

# GRGPU ∞ · THIRD PARTY NOTICES

No forks. Vendored unmodified modules. Direct dependencies integrated as packages, without upstream patches

- https://github.com/libp2p/go-libp2p v0.55.0, MIT, copyright Juan Batiz-Benet and contributors. Peer identity, authenticated secure channels, TCP, Yamux, mDNS, private groups, relay and hole punching. Includes upstream transports as transitive build dependencies although TCP is selected at runtime.
- https://github.com/libp2p/go-libp2p-kad-dht v0.43.1, MIT, Protocol Labs and contributors. Custom network prefix and routing discovery. No IPFS public bootstrap.
- https://github.com/multiformats/go-multiaddr v0.16.1, see original LICENSE. Peer addresses.
- https://github.com/shirou/gopsutil v4.26.11, BSD family, see original LICENSE. CPU, system memory and sensors. Vendor-specific readings are best effort.
- https://github.com/pion/stun v3.1.5, MIT. STUN Binding requests that learn a mapped IPv4 address. No TURN allocation.
- https://github.com/huin/goupnp v1.3.1, BSD-2-Clause. Optional UPnP port mapping after consent.
- https://github.com/jackpal/go-nat-pmp v1.1.0, Apache-2.0. Optional NAT-PMP port mapping after consent.
- Go standard library and runtime, Go authors. LICENSE and PATENTS reproduced in the notice file. All exact third-party attributions are preserved in source and the notice bundle.

Reviewed as architecture references, no source imported

- https://github.com/libp2p/rust-libp2p (MIT). Priority candidate for a second implementation. The Go sibling was selected for six CGO-free cross-builds in the available environment. No claim of tested Rust interoperability.
- https://github.com/eth-easl/OpenTela (Apache-2.0). Considered head-node routing and CRDT model. Replicating global service state and worker liveness was unnecessary for this small private overlay.
- https://github.com/golemfactory/yagna (GPL-3.0). Studied provider/requester separation. No payment stack, GLM or runtime SDK embedded.
- https://github.com/golemfactory/clay (GPL-3.0, archived), https://github.com/Thrasher66099/GPUl (design), https://github.com/bigscience-workshop/petals and https://github.com/learning-at-home/hivemind (MIT) were not packaged. No third-party model weights, training sets, site assets or qBittorrent code included.
- https://www.bittorrent.org/beps/bep_0005.html and https://www.bittorrent.org/beps/bep_0011.html informed the discovery/peer exchange approach. This is a separate libp2p application, not a BitTorrent client.



qrcode-generator 2.0.4 · Kazuhiko Arase · MIT · ui/qr.js. Go 1.27.5 · 120 modules · MIT, BSD, ISC, Apache-2.0, MPL-2.0. MPL files distributed unchanged with corresponding sources. See [inventory](SBOM.cdx.json) and [full notices](THIRD-PARTY-NOTICES.txt). License families are indicative. Original license files govern. RustDesk provided UX inspiration only.

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.md)
