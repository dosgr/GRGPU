# GRGPU ∞ · v0.1.0-alpha.5b

[![Genesis checks](https://github.com/dosgr/GRGPU/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/dosgr/GRGPU/actions/workflows/check.yml) [![Release](https://img.shields.io/badge/pre--release-alpha.5b-087e81)](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.5b) [![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25638791.svg)](https://doi.org/10.5281/zenodo.25638791) [![Software Heritage](https://archive.softwareheritage.org/badge/origin/https://github.com/dosgr/GRGPU/)](https://archive.softwareheritage.org/browse/origin/?origin_url=https://github.com/dosgr/GRGPU) [![AGPL](https://img.shields.io/badge/code-AGPLv3-206483)](LICENSE) [![CC](https://img.shields.io/badge/docs-CC_BY--SA_4.0-34669a)](LICENSE-DOCS)

[English](README.md) · [Ελληνικά](README.el.md) · [GitHub Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.5b) · [Discussions](https://github.com/dosgr/GRGPU/discussions)

[Οδηγός](MANUAL.el.md) · [Εγκατάσταση](INSTALL.el.md) · [Relay](DIRECT_SHARING.el.md) · [Αντιμετώπιση](TROUBLESHOOTING.el.md) · [Ασφάλεια](SECURITY.el.md) · [Μετρήσεις](BENCHMARKS.el.md) · [Στόχοι](ROADMAP.el.md) · [Συμμετοχή](CONTRIBUTING.el.md)

**CPU · GPU — WebGPU · GPU — WebGL2**

Πειραματική προέκδοση για έμπιστες ιδιωτικές ομάδες. Ανυπόγραφα εκτελέσιμα. Χωρίς πλήρη ανεξάρτητο έλεγχο. Παραμένει η προειδοποίηση GO-2024-3218. Εκκρεμούν WebGL2 σε φυσική GPU μέσω Internet, άλλοι προσαρμογείς, RDP και μακροχρόνια σταθερότητα. Υποστηρίζεται μόνο ο ενσωματωμένος υπολογισμός Mandelbrot.

Client Windows x64 δοκιμασμένος από τον δημιουργό. Client και Station Linux x64 ελεγμένα αυτόματα σε loopback. Windows ARM64, Linux ARM64 και δύο macOS clients μόνο μεταγλώττιση. Αυτόνομα Station εκτός Linux x64 μόνο μεταγλώττιση. Η εγκατάσταση Windows χρησιμοποίησε το ενσωματωμένο Bundle.

Δοκιμασμένο commit εφαρμογής [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Οι αλλαγές δημοσίευσης αφορούν μόνο τεκμηρίωση, πακέτα και υποδομή GitHub.

Ζήτησε και πρόσφερε επαληθευμένα τμήματα Mandelbrot σε ιδιωτική ομάδα. Για τη δοκιμασμένη διαδρομή Relay εισήγαγε την ίδια κάρτα Station και στα δύο PC, μαζί με τον host. Η ένδειξη Online δεν αρκεί.

## Δοκιμή δημιουργού · Δύο υπολογιστές Windows μέσω Internet · ιδιωτικό Station Bundle · Relay E2E

Ο Α παρείχε WebGPU με χρόνο εκτέλεσης 50% σε Windows 10 x64, Ryzen 7 1700X (8 πυρήνες, 16 νήματα), 24 GB RAM και NVIDIA GeForce GT 730 4 GB. Ο Β ζήτησε εργασία σε Windows 11 x64 σε VirtualBox σε dedicated Linux host, 6 νήματα, 32 GB RAM, Microsoft Basic Display Adapter, NAT και προώθηση TCP. Πέρασαν αναγνώριση κόμβου και πόρων, άδεια WebGPU, ανάθεση, έλεγχος τμημάτων, επιστροφή PNG και επανασύνδεση. Το WebGPU παρέμεινε ενεργό.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

Δεν αναφέρθηκε χρόνος για τη δεύτερη εργασία. Οι μετρήσεις του δημιουργού αφορούν τη συγκεκριμένη εγκατάσταση. Χωριστά έγιναν αυτοματοποιημένες δοκιμές λογισμικού Linux Chromium SwiftShader (42 εργασίες σε 67,2 s, υποχρεωτικό Relay, δύο μηχανές browser, ανάκτηση συσκευής και context).

## Archive and citation · Αρχείο και αναφορά

**English**

The Concept DOI [10.5281/zenodo.25638791](https://doi.org/10.5281/zenodo.25638791) identifies GRGPU ∞ across versions. The Version DOI for v0.1.0-alpha.5b is [10.5281/zenodo.25638792](https://doi.org/10.5281/zenodo.25638792). The Zenodo record is [https://zenodo.org/records/25638792](https://zenodo.org/records/25638792). Cite the software with [CITATION.cff](CITATION.cff).

The publication commit `7a279308dac5b0d0fad0de3833087004799e83fa` is archived by Software Heritage as `swh:1:rev:7a279308dac5b0d0fad0de3833087004799e83fa;origin=https://github.com/dosgr/GRGPU`.

**Ελληνικά**

Το Concept DOI [10.5281/zenodo.25638791](https://doi.org/10.5281/zenodo.25638791) αναγνωρίζει το GRGPU ∞ σε όλες τις εκδόσεις. Το Version DOI της v0.1.0-alpha.5b είναι το [10.5281/zenodo.25638792](https://doi.org/10.5281/zenodo.25638792). Η εγγραφή Zenodo είναι η [https://zenodo.org/records/25638792](https://zenodo.org/records/25638792). Η αναφορά γίνεται με το [CITATION.cff](CITATION.cff).

Το commit δημοσίευσης `7a279308dac5b0d0fad0de3833087004799e83fa` αρχειοθετείται στο Software Heritage ως `swh:1:rev:7a279308dac5b0d0fad0de3833087004799e83fa;origin=https://github.com/dosgr/GRGPU`.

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
