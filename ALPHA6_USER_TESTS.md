# GRGPU ∞ · alpha.6 owner tests

These checks are for the owner. They are not results from this workspace.

## Windows x64 portable

1. Start `grgpu.exe -open`.
2. Create an identity and store the Recovery QR.
3. Confirm storage. The identity must not finish without that confirmation.
4. Start one Mandelbrot job from the existing job dialog and confirm the old path still works.
5. Run the alpha.6 Monte Carlo job and confirm the digest is shown as verified.
6. Open Help and switch English / Greek.
7. Leave the 1% contribution off, then enable it and confirm the dashboard changes.
8. On a clean data directory, recover the same identity from the Recovery QR. The root public key must match. Credits stay unconfirmed unless replicas are present.

## Two computers and Genesis relays

1. Install two or three Linux Genesis nodes with `GENESIS_NODE.md`. Do not treat them as public validators.
2. Point both clients at the Genesis addresses.
3. Put user A on relay 1 and user B on relay 3.
4. Prefer a direct connection when it succeeds. Use the relay path when direct connection fails.
5. Run one remote verified job.
6. Stop relay 1 and confirm user A reconnects through another relay.
7. Record whether the test was LAN or Internet. Do not record a loopback result as an Internet result.

## What not to claim

A software test, a cross-compiled binary, or a loopback mesh test is not a physical hardware result.
