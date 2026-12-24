# GRGPU ∞ · BENCHMARKS

Δοκιμή ανάπτυξης Linux x64. Ανεξάρτητες διεργασίες στο ίδιο μηχάνημα. Η διεπαφή χρησιμοποίησε SwiftShader. Πέρασαν πέντε δοκιμές Go μαζί με ιδιωτικό Circuit Relay v2. Η απαρίθμηση διεπαφών δικτύου ήταν περιορισμένη. Τα δύο builds έδωσαν ίδια εκτελέσιμα στο ίδιο μηχάνημα. Δείγμα αναμονής στον ίδιο πυρήνα πριν την τελική υπογραφή της διεπαφής, χωρίς browser, CPU ανά πυρήνα, RSS σε δεκαδικά MB. Μεμονωμένες μετρήσεις υπό ταυτόχρονο φόρτο. Καμία μέτρηση φυσικής GPU. [Αναφορά](docs/report.json)

```text
PASS: ID restriction, timeout, withdrawal, replay
PASS: independent private networks, invite, restart, connected with sharing off
PASS HTTP token/origin/host, no grant, wrong engine, expiry, block, active revoke, active stop
binary {"bytes": 26513568, "host": "Linux-6.18.64-x86_64-with-glibc2.41"}
transport "/tls/1.0.0"
bidirectional [{"image": "ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0", "tiles": 16, "providers": 1, "retry": 0, "ms": 551, "wall_ms": 572}, {"image": "ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0", "tiles": 16, "providers": 1, "retry": 0, "ms": 476, "wall_ms": 487}]
swarm {"image": "d98a821692c908ddc14b4ed0496a440f7275f102f6b430a77f662fd80aabb7bf", "tiles": 32, "providers": 2, "retry": 0, "ms": 645, "wall_ms": 682}
failover {"image": "e72f865f3df235e4f6d404820f3af245b63eed5bf8bf772c7ec7fc7d8da4f727", "tiles": 32, "providers": 2, "retry": 1, "ms": 2750, "wall_ms": 2776}
rejoined {"image": "7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d", "tiles": 8, "providers": 2, "retry": 0, "ms": 115, "wall_ms": 153}
discovery {"Hits": 5, "DHT": 6, "PEX": 14}
traffic_A {"TotalIn": 3201806, "TotalOut": 457523, "RateIn": 476251.78356629057, "RateOut": 38410.133448179164}
credits_A [21, 80]
PASS "real TCP loopback, CPU"
Test Center and five exports PASS
GUI PASS
GL test: WebGL2 · ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (Subzero) (0x0000C0DE)), SwiftShader driver) · 8192 px · 33.20 ms · PASS
adapter test: google swiftshader fallback · 8192 px · 9.00 ms · PASS
browser compute {'image': '038af6b9a9f1ebde48f0efcfb7262e95ecc62cddd9830a7fa878b5c3792ebb0e', 'tiles': 8, 'providers': 1, 'retry': 0, 'ms': 2720, 'wall_ms': 2730}
startup_to_first_authenticated_status_ms 48
hardware {"CPU": "INTEL(R) XEON(R) PLATINUM 8573C", "GPU": "", "OS": "linux/amd64", "Threads": 9, "RAM": 9967, "VRAM": 0, "Temp": 0, "Power": 0}
disconnected {"seconds": 20.05, "cpu_percent_one_core": 0.15, "mean_RSS_MB": 25.47, "max_RSS_MB": 25.47, "libp2p_bytes": 0}
connected_one_peer_provider_idle {"seconds": 40.06, "cpu_percent_one_core": 0.275, "mean_RSS_MB": 28.49, "max_RSS_MB": 28.52, "libp2p_bytes": 2952}
0abd7c96adf969cc417a86cb4bab8fc4e42aacd039633ed187198b6062f87b78  dist/darwin-amd64/grgpu
d1a81056580f0685bcf3a72742679fe972e4604f3279e549374eb50210330e14  dist/darwin-arm64/grgpu
4673474ce2c4ac4d752d463f33f1b64f6bfc9903fbc4bfe6bd35adf3a386302d  dist/linux-amd64/grgpu
8c86eb16cadd1ebc3aaf1a578c877b0621b3a020a27b1cb214a66e99b3f66c5a  dist/linux-arm64/grgpu
d2da38c97cef0bc188958c87a75b5f3dd459a66068092d96d10619c5368f1ecb  dist/windows-amd64/grgpu.exe
e24863d43dd2509e8627b3cff5614439c47b9652863f54098afa960dc685980e  dist/windows-arm64/grgpu.exe

```

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
