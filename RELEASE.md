# GRGPU ∞ · v0.1.0-alpha.5b — GPU Fix, WebGL2 Backend & Stability Update

[English manual](https://github.com/dosgr/GRGPU/blob/v0.1.0-alpha.5b/MANUAL.md) · [Ελληνικός οδηγός](https://github.com/dosgr/GRGPU/blob/v0.1.0-alpha.5b/MANUAL.el.md) · [SHA256SUMS](https://github.com/dosgr/GRGPU/releases/download/v0.1.0-alpha.5b/SHA256SUMS.txt)

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.

## Owner field test · Two Windows PCs over the Internet · private Station Bundle · Relay E2E

A provided WebGPU at 50% duty on Windows 10 x64, Ryzen 7 1700X (8 cores, 16 threads), 24 GB RAM and NVIDIA GeForce GT 730 4 GB. B requested work on Windows 11 x64 in VirtualBox on a dedicated Linux host, 6 CPU threads, 32 GB RAM, Microsoft Basic Display Adapter, NAT and TCP port forwarding. Peer and resource discovery, WebGPU permission, remote assignment, tile checks, PNG return and reconnection succeeded. WebGPU stayed enabled after completion.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

No elapsed time was reported for the second job. These are owner results on the named installation. They are separate from Linux Chromium SwiftShader software automation (42 jobs in 67.2 s, forced Relay, both browser backends, device and context recovery).

---

**CPU · GPU — WebGPU · GPU — WebGL2**

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

Δοκιμασμένο commit εφαρμογής [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Οι αλλαγές δημοσίευσης αφορούν μόνο τεκμηρίωση, πακέτα και υποδομή GitHub.

## Δοκιμή δημιουργού · Δύο υπολογιστές Windows μέσω Internet · ιδιωτικό Station Bundle · Relay E2E

Ο Α παρείχε WebGPU με χρόνο εκτέλεσης 50% σε Windows 10 x64, Ryzen 7 1700X (8 πυρήνες, 16 νήματα), 24 GB RAM και NVIDIA GeForce GT 730 4 GB. Ο Β ζήτησε εργασία σε Windows 11 x64 σε VirtualBox σε dedicated Linux host, 6 νήματα, 32 GB RAM, Microsoft Basic Display Adapter, NAT και προώθηση TCP. Πέρασαν αναγνώριση κόμβου και πόρων, άδεια WebGPU, ανάθεση, έλεγχος τμημάτων, επιστροφή PNG και επανασύνδεση. Το WebGPU παρέμεινε ενεργό.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

Δεν αναφέρθηκε χρόνος για τη δεύτερη εργασία. Οι μετρήσεις του δημιουργού αφορούν τη συγκεκριμένη εγκατάσταση. Χωριστά έγιναν αυτοματοποιημένες δοκιμές λογισμικού Linux Chromium SwiftShader (42 εργασίες σε 67,2 s, υποχρεωτικό Relay, δύο μηχανές browser, ανάκτηση συσκευής και context).

**GRGPU ∞ — Global Resources GPU**

**The BitTorrent of Computing Power.**

Original concept, design and development by Lykourgos Kekempanos (Λυκ) | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Created with the assistance of GPT.

Created in Greece. Open to the world.

Ιδέα & δημιουργία: Λυκούργος Κεκεμπάνος | [Lyk.Gr](https://lyk.gr/) · [dOs.Gr](https://dos.gr/)

Με τη συνδρομή της τεχνητής νοημοσύνης GPT.

Δημιουργήθηκε στην Ελλάδα. Ανοιχτό σε όλο τον κόσμο.

(ↄ) [Copyleft](https://en.wikipedia.org/wiki/Copyleft) 2026–2027 — [AGPL v3](https://www.gnu.org/licenses/agpl-3.0.html) / Λυκ · [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)

[🔗 GitHub GRGPU](https://github.com/dosgr/GRGPU)

🇬🇷 **Born in Greece. Powered by the World.** 🌍

**Computing Power Without Borders.**

**Your GPU. Your Power. Your Freedom.**

**Your hardware. Your rules. Your network.**

**Share with a friend. Share with a community. Share with the world.**

**Install. Connect. Share. Compute. Earn.**

**The People's Supercomputer.**

**99% Yours. 1% Ours. 100% Open Source.**

∞

**One Job. Many Devices. One Result.**
