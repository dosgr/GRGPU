# GRGPU ∞ · v0.1.0-alpha.5b

[![Genesis checks](https://github.com/dosgr/GRGPU/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/dosgr/GRGPU/actions/workflows/check.yml) [![Release](https://img.shields.io/badge/pre--release-alpha.5b-087e81)](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.5b) [![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25638791.svg)](https://doi.org/10.5281/zenodo.25638791) [![Software Heritage](https://archive.softwareheritage.org/badge/origin/https://github.com/dosgr/GRGPU/)](https://archive.softwareheritage.org/browse/origin/?origin_url=https://github.com/dosgr/GRGPU) [![AGPL](https://img.shields.io/badge/code-AGPLv3-206483)](LICENSE) [![CC](https://img.shields.io/badge/docs-CC_BY--SA_4.0-34669a)](LICENSE-DOCS)

[English](README.md) · [Ελληνικά](README.el.md) · [GitHub Pages](https://dosgr.github.io/GRGPU/) · [Downloads](https://github.com/dosgr/GRGPU/releases/tag/v0.1.0-alpha.5b) · [Discussions](https://github.com/dosgr/GRGPU/discussions)

[Manual](MANUAL.md) · [Install](INSTALL.md) · [Relay](DIRECT_SHARING.md) · [Troubleshooting](TROUBLESHOOTING.md) · [Security](SECURITY.md) · [Benchmarks](BENCHMARKS.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md)

**CPU · GPU — WebGPU · GPU — WebGL2**

Experimental pre-release for trusted private groups. Unsigned binaries. No complete independent audit. GO-2024-3218 remains a security concern. Physical WebGL2 over Internet, other physical adapters, RDP and long-duration stability remain unverified. Only the built-in Mandelbrot workload is supported.

Client Windows x64 tested by owner. Linux x64 client and Station tested automatically on loopback. Windows ARM64, Linux ARM64 and both macOS clients are compilation-only. All standalone Stations other than Linux x64 are compilation-only. The Windows field setup used the integrated Bundle.

Tested application commit [a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b](https://github.com/dosgr/GRGPU/commit/a9f9391b4b232f5dc5ef58fb638c3b3fd72b4a9b) · Release changes only affect documentation, packaging and GitHub infrastructure.

Request and supply verified Mandelbrot tiles in a private peer group. For the tested Relay route import the same Station card on both PCs, including the host. Online alone is insufficient.

## Owner field test · Two Windows PCs over the Internet · private Station Bundle · Relay E2E

A provided WebGPU at 50% duty on Windows 10 x64, Ryzen 7 1700X (8 cores, 16 threads), 24 GB RAM and NVIDIA GeForce GT 730 4 GB. B requested work on Windows 11 x64 in VirtualBox on a dedicated Linux host, 6 CPU threads, 32 GB RAM, Microsoft Basic Display Adapter, NAT and TCP port forwarding. Peer and resource discovery, WebGPU permission, remote assignment, tile checks, PNG return and reconnection succeeded. WebGPU stayed enabled after completion.

| Mandelbrot | Iterations | Verified | ms | tiles/s | |
|---|---:|---:|---:|---:|---|
| 512 × 512 | 256 | 16/16 · 100% | 2497 | 6.4 | PASS |
| 1024 × 1024 | 1024 | 32/32 · 100% | — | 4.9 | PASS |

No elapsed time was reported for the second job. These are owner results on the named installation. They are separate from Linux Chromium SwiftShader software automation (42 jobs in 67.2 s, forced Relay, both browser backends, device and context recovery).

## Archive and citation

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
