# GRGPU ∞ · v0.1.0-alpha.6d

[Current architecture / Τρέχουσα αρχιτεκτονική](docs/alpha6d/Technical.md) · [Guide / Οδηγίες](docs/alpha6d/Guide.md) · [Windows](docs/alpha6d/GRGPU-alpha6d-Field-Verification.md) · [Lab / Εργαστήριο](docs/alpha6d/Lab.md)

## Historical reference / Ιστορικά στοιχεία

# GRGPU ∞ · BENCHMARKS · v0.1.0-alpha.5b

## Δοκιμή δημιουργού · Δύο υπολογιστές Windows μέσω Internet · ιδιωτικό Station Bundle · Relay E2E

Ο Α παρείχε WebGPU με χρόνο εκτέλεσης 50% σε Windows 10 x64, Ryzen 7 1700X (8 πυρήνες, 16 νήματα), 24 GB RAM και NVIDIA GeForce GT 730 4 GB. Ο Β ζήτησε εργασία σε Windows 11 x64 σε VirtualBox σε dedicated Linux host, 6 νήματα, 32 GB RAM, Microsoft Basic Display Adapter, NAT και προώθηση TCP. Πέρασαν αναγνώριση κόμβου και πόρων, άδεια WebGPU, ανάθεση, έλεγχος τμημάτων, επιστροφή PNG και επανασύνδεση. Το WebGPU παρέμεινε ενεργό.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

Δεν αναφέρθηκε χρόνος για τη δεύτερη εργασία. Οι μετρήσεις του δημιουργού αφορούν τη συγκεκριμένη εγκατάσταση. Χωριστά έγιναν αυτοματοποιημένες δοκιμές λογισμικού Linux Chromium SwiftShader (42 εργασίες σε 67,2 s, υποχρεωτικό Relay, δύο μηχανές browser, ανάκτηση συσκευής και context).

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

[Manual](MANUAL.el.md) · [Λυκ · GPT · CC BY-SA 4.0](AUTHORS.md)
