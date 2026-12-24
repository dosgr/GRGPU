# GRGPU ∞ · BENCHMARKS

Alpha 2 · Linux amd64 Xeon Platinum 8573C, 9 ορατά νήματα, 9967 MiB. Ανεξάρτητες διεργασίες στον ίδιο υπολογιστή με TCP loopback. Ίδια εικόνα Mandelbrot 1024² × 512 σε 32 τμήματα. Χρόνος από υποβολή έως παραλαβή PNG μαζί με αναμονή, μεταφορά, επανυπολογισμό CPU, συνένωση και περιοδικό έλεγχο. Επιτάχυνση ως λόγος διαμέσων. Τρία δείγματα δεν τεκμηριώνουν σημαντική διαφορά μεταξύ 4 και 8. Τοπικός και οκτώ πάροχοι μαζί έδωσαν 280 ms σε μία μέτρηση. Δεν προκύπτει πρόβλεψη WAN.

| CPU | ms × 3 | Median / Διάμεσος | × |
|---|---|---:|---:|
| Local / Τοπικά | [830, 900, 867] | 867 | 1.0 |
| 1 | [972, 1012, 1002] | 1002 | 0.865 |
| 2 | [547, 533, 518] | 533 | 1.627 |
| 4 | [340, 319, 311] | 319 | 2.718 |
| 8 | [308, 326, 355] | 326 | 2.66 |

Δύο ταυτόχρονες εργασίες μέσω υποχρεωτικού Relay έδωσαν ταυτόσημα αποτελέσματα. Μετά την απώλεια του πρώτου συνδέθηκε εφεδρικό και πέρασε νέα εργασία. Χωριστή διακοπή παρόχου έφερε μία επανάληψη. Ανάκτηση με επανέλεγχο 4 τμημάτων και 28 νέα. Όριο Station 1024 KiB/s, 1.040.628 byte σε 1,05 s. Client 26,62 MB ασυμπίεστος. Δείγμα πριν από την τελική προσθήκη περιορισμού διαδρομής δοκιμής, χωρίς browser, 48 ms έως απόκριση, 26,33 MB RSS και 0,1% πυρήνα για 20 s χωρίς σύνδεση, 28,87 MB και 0,2% για 40 s με έναν κόμβο και 3064 byte libp2p. Η στρογγυλοποίηση στα 8 s για Station δεν αποδεικνύει μηδενική ενέργεια. Χωρίς μετρήσεις ισχύος, θερμοκρασίας, φυσικής GPU, δεύτερου PC, πραγματικού NAT ή παρατεταμένης φόρτισης. Το SwiftShader είναι λογισμικό. [Χωριστή τοπική αναφορά](docs/report.json). Ταυτίστηκαν τα [21 εκτελέσιμα](BINARY-SHA256.txt) σε δύο τοπικά builds. Πέρασαν vet και unit tests. Δες την [εξαίρεση ασφαλείας](SECURITY.el.md).

```text
Route relay relay
relay_bidirectional [{"image": "7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d", "tiles": 8, "providers": 1, "retry": 0, "ms": 114, "wall_ms": 126}, {"image": "7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d", "tiles": 8, "providers": 1, "retry": 0, "ms": 101, "wall_ms": 147}]
Primary loss confirmed
backup bundle {"image": "7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d", "tiles": 8, "providers": 1, "retry": 0, "ms": 78, "wall_ms": 85}
direct preferred PASS
integrated PASS
RSS_MB [8.47, 9.77]
PASS: ID restriction, timeout, withdrawal, replay
PASS: independent private networks, invite, restart, connected with sharing off
PASS HTTP token/origin/host, no grant, wrong engine, expiry, block, active revoke, active stop
binary {"bytes": 26615968, "host": "Linux-6.18.64-x86_64-with-glibc2.41"}
transport "/tls/1.0.0"
bidirectional [{"image": "ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0", "tiles": 16, "providers": 1, "retry": 0, "ms": 195, "wall_ms": 208}, {"image": "ba16d274e9d63be4b0ccacc71bee7ee60667b713e8c527f771d2ebc2d89c22d0", "tiles": 16, "providers": 1, "retry": 0, "ms": 183, "wall_ms": 212}]
swarm {"image": "d98a821692c908ddc14b4ed0496a440f7275f102f6b430a77f662fd80aabb7bf", "tiles": 32, "providers": 2, "retry": 0, "ms": 575, "wall_ms": 593}
failover {"image": "e72f865f3df235e4f6d404820f3af245b63eed5bf8bf772c7ec7fc7d8da4f727", "tiles": 32, "providers": 2, "retry": 1, "ms": 1828, "wall_ms": 1857}
rejoined {"image": "7c525e657c72470eabf76cdab38d6a1d40f9c3317dd94b52f81799245869a17d", "tiles": 8, "providers": 2, "retry": 0, "ms": 33, "wall_ms": 44}
discovery {"Hits": 5, "DHT": 6, "PEX": 14}
traffic_A {"TotalIn": 3201761, "TotalOut": 457054, "RateIn": 225337.4241195877, "RateOut": 34262.64136744942}
credits_A [20, 80]
PASS "real TCP loopback, CPU"
CPU {"remote": 0, "wall_ms": [830, 900, 867], "median_ms": 867, "speedup": 1.0, "last_tiles": [32]}
CPU {"remote": 1, "wall_ms": [972, 1012, 1002], "median_ms": 1002, "speedup": 0.865, "last_tiles": [32]}
CPU {"remote": 2, "wall_ms": [547, 533, 518], "median_ms": 533, "speedup": 1.627, "last_tiles": [11, 21]}
CPU {"remote": 4, "wall_ms": [340, 319, 311], "median_ms": 319, "speedup": 2.718, "last_tiles": [5, 8, 8, 11]}
CPU {"remote": 8, "wall_ms": [308, 326, 355], "median_ms": 326, "speedup": 2.66, "last_tiles": [2, 2, 3, 4, 4, 5, 6, 6]}
hybrid {"ms": 280, "tiles": [2, 2, 3, 3, 3, 4, 4, 5, 6], "local": 3}
checkpoint {"reverified": 4, "new": 28, "digest": "d98a821692c908ddc14b4ed0496a440f7275f102f6b430a77f662fd80aabb7bf"}
relay {"start_ms": 7, "idle_seconds": 8, "RSS_MB": 7.12, "one_core_percent": 0.0}
rendezvous {"start_ms": 8, "idle_seconds": 8, "RSS_MB": 7.22, "one_core_percent": 0.0}
bundle {"start_ms": 7, "idle_seconds": 8, "RSS_MB": 7.12, "one_core_percent": 0.0}
Test Center and five exports PASS
GUI PASS
GL test: WebGL2 · ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (Subzero) (0x0000C0DE)), SwiftShader driver) · 8192 px · 17.50 ms · PASS
adapter test: google swiftshader fallback · 8192 px · 7.30 ms · PASS
browser compute {'image': '038af6b9a9f1ebde48f0efcfb7262e95ecc62cddd9830a7fa878b5c3792ebb0e', 'tiles': 8, 'providers': 1, 'retry': 0, 'ms': 1929, 'wall_ms': 1971}
Station GUI · all roles, pause, resume, stop, quit PASS

```


[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)
