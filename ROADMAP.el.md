# GRGPU ∞ · ROADMAP · v0.1.0-alpha.5b

## Δοκιμή δημιουργού · Δύο υπολογιστές Windows μέσω Internet · ιδιωτικό Station Bundle · Relay E2E

Ο Α παρείχε WebGPU με χρόνο εκτέλεσης 50% σε Windows 10 x64, Ryzen 7 1700X (8 πυρήνες, 16 νήματα), 24 GB RAM και NVIDIA GeForce GT 730 4 GB. Ο Β ζήτησε εργασία σε Windows 11 x64 σε VirtualBox σε dedicated Linux host, 6 νήματα, 32 GB RAM, Microsoft Basic Display Adapter, NAT και προώθηση TCP. Πέρασαν αναγνώριση κόμβου και πόρων, άδεια WebGPU, ανάθεση, έλεγχος τμημάτων, επιστροφή PNG και επανασύνδεση. Το WebGPU παρέμεινε ενεργό.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

Δεν αναφέρθηκε χρόνος για τη δεύτερη εργασία. Οι μετρήσεις του δημιουργού αφορούν τη συγκεκριμένη εγκατάσταση. Χωριστά έγιναν αυτοματοποιημένες δοκιμές λογισμικού Linux Chromium SwiftShader (42 εργασίες σε 67,2 s, υποχρεωτικό Relay, δύο μηχανές browser, ανάκτηση συσκευής και context).

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

[Project](https://github.com/users/dosgr/projects/1)

| Version | Codename | Objective |
|---|---|---|
| v0.1.0-alpha | Genesis P2P | Decentralized Computing Core |
| v0.2.0-alpha | GPU Swarm | Real GPU Computing |
| v0.3.0-alpha | Connect | Global Internet P2P Connectivity |
| v0.4.0-alpha | Everywhere | Cross-platform Expansion |
| v0.5.0-alpha | Community | Community Computing Networks |
| v0.6.0-alpha | Exchange | Experimental Compute Economy |
| v0.7.0-alpha | Intelligence | Distributed AI & Machine Learning |
| v0.8.0-alpha | Science | Scientific & Research Computing |
| v0.9.0-beta | Global Network | Public Experimental Network |
| v1.0.0 | Genesis Stable | First Stable Release |

[ↄ Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md) · [Home](README.el.md)

[Manual](MANUAL.el.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
