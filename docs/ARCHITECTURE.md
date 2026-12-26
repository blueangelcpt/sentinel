# Architecture

```
agent (each computer) ──TLS 1.3, outbound only──▶ server (Linux) ──SSE and JSON──▶ browser
```

- **Agent** (`internal/agent`, `internal/collect`). Collectors run on separate timers and write to a registry, so a slow one cannot hold up a fast one. A reading that is not refreshed expires to "no measurement".
- **Server** (`internal/server`). One process. Live state is in memory behind one lock; SQLite holds everything that must survive.
- **Console** (`web`). Built by Vite and embedded in the server binary.
- **Disk health helper** (`sentinel-agent smart`, Linux). Runs `smartctl` as root once a minute and writes the results to `/run/sentinel-smart/smart.json` for the agent. Sleeping disks are left asleep. Old, steady bad-sector counts mark a disk "needs attention"; an alert comes only when a count rises or the drive predicts failure.
- **Graphics helper** (`sentinel-agent gpu`, Linux). Reads the load and memory use of Intel graphics every 3 seconds and writes them to `/run/sentinel-gpu/gpu.json`. The kernel gives load only to programs with `CAP_PERFMON`. Open `xe` counters keep the card awake, so the helper opens them only when the card's sleep counter shows it was awake, and closes them when it is idle. Load is that of the busiest engine.

- **Sensor helper** (`sentinel-agent sensors`, Windows). Runs as SYSTEM, because the PawnIO driver answers nobody less, and hands readings to the agent over a named pipe that only SYSTEM, administrators and LocalService may open. It accepts no input and refuses every write to the board chip except the ones that choose what to read.
- **Idle hard disks on Windows.** Questions about health or size reach the disk and restart Windows' sleep timer. The agent therefore compares the read and write counters Windows keeps, and asks a hard disk nothing while they stand still.

## Decisions

| Decision | Why |
| --- | --- |
| Go with a pure-Go SQLite driver | One static file per system, cross-compiled without a C toolchain |
| Server on Linux, Windows sends only | The owner's decision, 2026-12-26 |
| Server-Sent Events | The console only listens; requests go over ordinary HTTP. Each stream opens with a full snapshot, so nothing is missed after a reconnect |
| Enrolment key inside the package | Computers join without approval, yet a stranger on the network cannot |
| Pinned certificate | Works without a certificate authority or internet, and the server may change address |
| Server time for every reading | Agent clocks may be wrong |
| Three history resolutions: 10 s, 1 min, 15 min | Each keeps minimum, maximum, sum and count, so spikes survive. Saved every 30 s in one transaction |
| `nvidia-smi` kept running on Linux | One process, not one every few seconds. A cgo-free way to the same numbers |
| `smartctl` for SATA temperatures, not the `drivetemp` module | No kernel module to load, and it also covers USB drives |
| Unlabelled board temperatures ignored | Unconnected chip inputs float at values like 127.5 °C |
