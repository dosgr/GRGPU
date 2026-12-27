# GRGPU ∞ · Scientific note

[Ελληνικά](SCIENTIFIC.el.md)

This note is a project document. It is not a peer-reviewed paper and it has not been submitted to JOSS or any journal.

## Abstract

GRGPU ∞ is an open-source decentralized network for sharing CPU and GPU computing power. The official slogan is GRGPU ∞ — The Torrent of Computing Power. Version `v0.1.0-alpha.6d` implements trusted private peer groups and verified exchange of the current experimental workload. Mandelbrot tiles are that verification workload. Broader workloads remain future work. This version is archived at [10.5281/zenodo.25673944](https://doi.org/10.5281/zenodo.25673944). The Concept DOI is [10.5281/zenodo.25638791](https://doi.org/10.5281/zenodo.25638791).

## Implemented and previously verified

The official field report records two Windows computers exchanging work through GENESIS 01 ∞ with test credits off: CPU 256 × 256, 128 iterations, 8/8 in 808 ms; WebGPU 512 × 512, 256 iterations, 16/16 in 2.753 s; 24/24 verified chunks; no SHA256 mismatch; no duplicate completion. Those measurements come from the published alpha.6d evidence. This note does not replace them with a new run.

The official laboratory report records separate Linux measurements, including pairing failures across different Genesis processes.

## Limits

Cross-Genesis pairing can fail before work begins. Production failover, physical GPU acceleration, paid computation and a public network census are not established. GO-2024-3218 remains under review.

## Reproducibility

Use the official release assets and SHA256SUMS. The Software Heritage revision is `swh:1:rev:e295f53daf54ef123a0ad7f16c854ae93fbc4ccf`. The archived release is `swh:1:rel:b10960e4d2827008445a1a37ab3ceb71690624ee`. The snapshot that contains that release is `swh:1:snp:90f8c099b94cc9ec9720f9f2b43d1a8964763140`. A later snapshot of `main`, taken on 27 December 2026, is `swh:1:snp:7485eb9d61accb941b93d56d3a3ef290791615c9`. That later snapshot still points the tag `v0.1.0-alpha.6d` at the same release.

## Citation

See [CITATION.cff](CITATION.cff). Cite the Concept DOI for the project and the version DOI for alpha.6d.

## Future publication

A later JOSS or workshop submission would need a stable feature set, a paper written and approved by the author, and no claim that alpha.6d is a finished scientific instrument.
