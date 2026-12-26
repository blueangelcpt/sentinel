# Testing

```sh
. ./env.sh                                   # phantom only
go vet ./... && GOOS=windows go vet ./cmd/sentinel-agent ./internal/collect
go test ./...
CGO_ENABLED=1 go test -race ./...
SENTINEL_LOAD=1 go test -run TestLoad -v ./internal/server
cd web && node scripts/live.mjs ../build <empty folder>    # real server, agent and browser
```

GitHub runs the Go tests, the web build, and the Windows agent's tests and self-check on every push and pull request (`.github/workflows/ci.yml`). The live check, the load test and the console's own checks are run by hand.

The console's own checks against the demo fleet are in `web/README.md`.

## Load, 2026-12-26 on phantom (i5-4590, database on a mechanical disk)

Ten minutes of reports from 30 simulated machines with 150 sensors each were taken in 12.8 s, 47 times real time. Slowest report 2 ms, slowest save 0.9 s, 16 MB written to 328,500 rows. This fed the server directly, without the network.

The real agent used 0.4 % of one core and 14 MB over ten seconds.
