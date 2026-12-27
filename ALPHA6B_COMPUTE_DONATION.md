# GRGPU ∞ · Compute donation

Status in `0.1.0-alpha.6b`: voluntary donation controls are **EXPERIMENTAL**. The mandatory 1% rule remains implemented and cannot be turned off in the official client.

## Mandatory 1%

The 1% applies only to compute the user offers while sharing is on. It is not 1% of the whole computer. It is not a fee. It stops when sharing stops. Duplicate chunks are not credited twice. The user is told this before sharing starts.

## Voluntary donation

The support footer can start, pause, and stop a voluntary donation. Start requires explicit consent. The user can stop at any time. The global Stop control also stops the donation.

Donation accounting is separate from credits and from the mandatory 1% ledger. No resource is used while donation is stopped.

Implemented now: consent, duration, duty limit, start, pause, stop, emergency stop through the normal stop path, and a local unit counter for verified work recorded while donation is running.

Still **PLANNED**: scheduled donation, idle-only donation, temperature-aware donation beyond the existing sharing temperature limit, donation receipts, and public contributor badges.
