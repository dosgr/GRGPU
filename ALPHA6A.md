# GRGPU ∞ · v0.1.0-alpha.6a

Development build. Not a public release. Published alpha.5b is unchanged.

## Products

- GRGPU ∞ Client: `grgpu` or `START.bat`. Normal start opens the dashboard. `-headless` keeps it closed.
- GRGPU ∞ Infrastructure Node: `grgpu infra -config infra.json`. It does not need a GPU or the full client workflow.
- GRGPU ∞ TestLab: `grgpu testlab run manifest.json`. Only allowlisted steps run. No remote shell.

## Client fixes

- Windows launcher `START.bat`.
- Recovery warning, then temporary identity, then QR image, then PNG save, then storage confirmation.
- Recovery secret is not returned by identity status or create responses.
- Dialog OK handler no longer calls a missing function.
- New job opens a workload list. Planned jobs are marked and disabled.
- The 1% contribution is mandatory for offered compute while sharing is on. It cannot be disabled from the official UI or API.

## Limits

- Credits remain experimental and have no cash value.
- Same-operator infrastructure nodes are not public Byzantine validators.
- Two nodes do not guarantee uninterrupted ledger service.
- Cursor Cloud cannot reach the owner's Windows PCs or Linux servers from this environment. Use the local TestLab controller until a separately approved pairing is installed.
- Cross-compiled packages are not tested on those operating systems in this run.
- No production server was installed or changed.

## Run

```sh
./grgpu -headless
./grgpu infra -config infra.example.json
./grgpu testlab run testlab-smoke.json
```
