# GRGPU ∞ · Network Explorer

Status: **EXPERIMENTAL** in `0.1.0-alpha.6b`. Protocol `0.6a` plus new directory operations. This is not a stable release.

Public display names are **GENESIS 01 ∞** and **GENESIS 02 ∞**. The dashboard, explorer, public status, and this manual do not show hosting names or connection endpoints. Endpoints stay in advanced settings and authorized diagnostics.

## What the explorer shows

Open **GRGPU ∞ Network Explorer** from the dashboard.

The view is labeled **partial**. It is the directory answered by the Genesis node currently connected. It is not a complete world census.

Where a measurement is missing, the explorer shows Unknown, Unavailable, or Experimental. It does not invent client counts, GPU counts, or computing power.

A public client appears only after that user chooses Public or Friends Only. The default is Private. A private client can still use GRGPU.

A public listing does not authorize use of that computer. Connect, Request Computing Power, and Offer Computing Power send a signed request. The other user must approve sharing. Temporary codes, invitations, and QR remain available.

Search and sort are available on the partial list. Block Node stores a local block.

## Limits

- Installed Genesis nodes that still run alpha.6a ignore the new directory operations. The public directory on the real Internet stays unavailable until those nodes are upgraded. That upgrade is not part of this local build.
- One client connected to two Genesis nodes is stored by device identity, so one Genesis does not count the same device twice. A complete cross-Genesis unique census is still partial.
- A signed presence record does not prove a separate physical computer. Sybil records and invented hardware remain possible. Hardware fields are shown only when the user chooses to publish them.
- Absence of an IP address in the directory does not mean the peer-to-peer network is anonymous.

## Read-only statistics

The local client can read partial explorer data from the connected Genesis over the existing mesh port. No new public port was opened. A website API for third parties remains **PLANNED**.
