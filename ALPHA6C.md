# GRGPU ∞ 0.1.0-alpha.6c
## P2P Reliability & Verified Execution Update
Private lab candidate. Keep 6b installed in its own folder. Verify the outer checksum and unpack into a fresh directory. These unsigned builds include Core with the embedded dashboard and infra mode, plus the optional standalone Station. See ALPHA6C.el.md for the two-PC acceptance procedure. Other release reports and startup scripts in this tree are historical.

Close previous clients first. Use START-LAB.bat on Windows or ./START-LAB.sh on Linux. Each machine creates its own separate GRGPU-alpha6c-Lab profile with a fresh test identity. Launching the executable directly without -dir can open your previous profile. Do not copy identity files between machines. The lab launchers allow normal networking including configured public services. For loopback-only use on Linux run the following in the extracted package.

    ./grgpu -local-only -dir "$(mktemp -d)" -open

On Windows use PowerShell in the extracted package.

    .\grgpu.exe -local-only -dir "$env:LOCALAPPDATA\GRGPU-alpha6c-Loopback" -open

Quit from the dashboard before switching back to the untouched 6b profile. Credits are experimental and profile-specific. No production migration is authorized. Do not deploy the example infra configuration over an existing installation.

## Build and regression
Use Linux x86-64, Go 1.27.5, Python 3.10+ and the vendored modules. The race detector requires a C toolchain. Execute from the source root. The release script cross-compiles both platforms.

    CGO_ENABLED=0 go test -mod=vendor -trimpath -count=1 -timeout 185s ./...
    CGO_ENABLED=1 go test -mod=vendor -race -count=1 -timeout 180s ./...
    sh BUILD-6c.sh
    B=dist/linux-amd64/grgpu
    for t in permissions mesh join restart6c; do python3 tests/$t.py "$B" || exit 1; done
    for t in station meet; do python3 tests/$t.py "$B" "$B-station" || exit 1; done
    python3 tests/reliability.py "$B"
    python3 tests/reliability.py "$B" --same
    python3 tests/reliability.py "$B" --infra /absolute/path/to/6b-linux-grgpu

Run reliability tests sequentially. They start disposable local infrastructure on 17741–17743 and 18741–18743. For browser tests install Python Playwright, set CHROME to the absolute Chrome headless shell path, and use an isolated disposable environment because the test browser disables sandboxing. The GPU suite uses software graphics.

    python3 tests/dashboard6c.py "$B" "$CHROME"
    python3 tests/gpu.py "$B" "$CHROME"

## API migration
Use an authorized group peer returned by /api/providers for /api/job-remote. Keep the same requestId (32 lowercase hex digits) and identical body for a retry. Omitting it starts a fresh job. Check progress and history before resubmission. Use explicit recovery for interrupted work. For Mandelbrot the remote result is now a PNG. Its digest covers the encoded file. The requester independently recomputes units to verify results. This consumes CPU. A relay outage can delay settlement. Retain the profile and reconnect to the same group. The implementation cannot guarantee exactly-once computation across loss of persistent data or cache eviction.
