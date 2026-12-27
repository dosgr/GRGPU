# GRGPU ∞ · alpha.6 test report

Date: 2026-12-25. Environment: Linux x64 cloud workspace. This is not the owner's Windows field machine.

## Automated

| Check | Result | Class |
|---|---|---|
| `go test -mod=vendor -trimpath .` | PASS | Software test on Linux x64 |
| `go vet -mod=vendor .` | PASS | Static check |
| Credit quantum arithmetic and settlement `1250 → 870` | PASS | Unit test |
| Recovery payload round trip and bad checksum rejection | PASS | Unit test |
| Image, audio, matrix and Monte Carlo verification and tamper rejection | PASS | Unit test |
| Double reservation of 1000 + 1000 from 1250 | PASS, second reservation rejected | Unit test |
| Test credit rejected by experimental ledger | PASS | Unit test |
| Revoked device receipt rejected | PASS | Unit test |
| Developer grant accepted and revocation rejected | PASS | Unit test |
| Chunk failure reassigned and verified chunk counted once | PASS | Unit test |
| Plaintext client rejected by TLS mesh | PASS | Local software test |
| Three local TLS relays, user A on relay 1, user B on relay 3, verified Monte Carlo result | PASS | Simulated local network, loopback |
| Two concurrent mesh jobs and reconnect after relay 1 stopped | PASS | Simulated local network, loopback |

## Local application checks

| Check | Result | Class |
|---|---|---|
| Local API identity create, confirm, Monte Carlo, image resize and Mandelbrot 128×64 | PASS | Local Linux process |
| Browser dashboard, Recovery QR image, verified job, contribution toggle, bilingual Help, 360px layout | PASS | Local browser on Linux |

## Not claimed

- Physical GPU execution was not tested in this environment.
- Windows x64 and the other release targets were cross-compiled only in this run.
- No Internet relay test between the owner's PC and the Windows VM was repeated in this run.
- Genesis nodes were not installed on production servers.
- Software tests, loopback mesh tests and cross-compiled binaries are not physical hardware results.

## Owner checks still required

Follow `ALPHA6_USER_TESTS.md`. Use the Windows x64 portable build, create an identity, save the Recovery QR, recover it on a clean data directory, run one Mandelbrot job and one image or Monte Carlo job, and repeat the existing Internet relay path. Record direct and relay separately.
