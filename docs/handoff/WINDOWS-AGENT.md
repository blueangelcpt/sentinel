# Brief: finish the Sentinel agent for Windows 11

You are working on one of the owner's Windows 11 PCs. The agent already exists, but **has never run on a real Windows PC**. Only `check` has run, as administrator, on GitHub's Windows Server virtual machine, where CPU load, memory, network, volumes and NVMe health gave readings. See the `windows-agent` job in the CI log. Prove it on this machine, fix what is wrong, then add the sensors it lacks. Do not start again from scratch.

Read `CLAUDE.md` first, then this file. `docs/STATUS.md` says what was verified and where. `docs/briefs/` holds the original briefs; where they say the server runs on Windows, they are out of date.

## What exists

```
this PC: sentinel-agent.exe ──TLS 1.3, outbound only──▶ server on phantom (Linux), port 8421
                                                        dashboard: https on port 8420
```

The server, database and dashboard are installed and running on phantom. Its address is in the `sentinel-agent.json` of the package the owner downloads. Three Linux computers already report to it.

| File | What it holds |
| --- | --- |
| `cmd/sentinel-agent/serve_windows.go` | Windows service `SentinelAgent`, log file |
| `internal/agent/agent.go` | Enrolment, reporting, `check`. Shared with Linux |
| `internal/collect/platform_windows.go` | Every Windows collector |
| `internal/collect/winparse.go`, `smbios.go` | Decoders for the bytes Windows returns, testable anywhere |
| `internal/collect/collect.go`, `smart.go` | Sensor registry, disk health rules. Shared |
| `internal/model/model.go` | Wire format. Mirrored in `web/src/telemetry/schema.ts` |
| `internal/server/scripts/install.ps1`, `uninstall.ps1` | Go into the package the dashboard offers |
| `internal/server/packages.go` | Builds that package |
| `internal/server/state.go`, `sanitise` | What the server accepts: sensor key pattern, components, quantities |

| Reading | How | State on Windows |
| --- | --- | --- |
| CPU load, per core | `NtQuerySystemInformation` | not run on a PC |
| Memory, modules | `GlobalMemoryStatusEx`, SMBIOS | not run on a PC |
| Network | `GetIfTable2`, physical adapters only | not run on a PC |
| Disk throughput, volumes | disk IOCTLs, opened with no access rights | not run on a PC |
| SSD and NVMe temperature | `StorageDeviceTemperatureProperty` | not run on a PC |
| SMART, hard disk temperature | `IOCTL_STORAGE_PREDICT_FAILURE`; NVMe health log page | not run on a PC |
| NVIDIA graphics | `nvml.dll` | not run on a PC |
| AMD and Intel graphics | listed by name only | no readings |
| CPU temperature, clock and power; board temperature; fans | needs a hardware driver | not built, shown as "missing dependency" |

## Rules from the owner

- **The back-end stays on Linux.** Never install or run the server, its database or the dashboard on a Windows PC. (Go tests that start a temporary server inside the test process are fine.)
- **Ask before** installing a service, driver or firewall rule, before anything that needs administrator rights, and before scanning the network. Ask before installing tools such as Go or .NET too.
- **Read-only.** No fan control, remote commands, shutdown or shell. Never open a disk for writing.
- Never show simulated data, never turn a missing reading into zero, never estimate a sensor. A reading that cannot be had says why.
- Do not ship WinRing0 (Defender flags it, CVE-2020-14979). Never ask for a Defender exclusion, or for Secure Boot, Memory Integrity or the driver blocklist to be switched off.
- Do not claim hardware support that was not run on that hardware.
- The agent package carries a secret joining key, in `sentinel-agent.json`. Do not print it, commit it, or put it in your report.
- **This repository is public.** No joining keys, serial numbers, MAC addresses or personal file names in code, tests, commits, issues or pull requests.

## Set up

1. Needs Go 1.27.5 or later and Git. Check `go version` and `git --version` first.
2. In a clone of the repository, work on a branch: `git switch -c windows-agent`.

   Only if you were given a zip instead of a clone, make a local baseline in the unpacked `sentinel` folder:

   ```powershell
   git init -b main
   git config core.autocrlf false
   git add -A
   git commit -m "Handoff baseline"
   git tag handoff-baseline
   ```

3. Build and look, without administrator rights and without contacting the server:

   ```powershell
   powershell -ExecutionPolicy Bypass -File packaging\build-agent.ps1
   .\build\agents\windows-amd64\sentinel-agent.exe check
   go vet ./cmd/sentinel-agent ./internal/agent ./internal/collect
   go test ./internal/collect
   ```

## Part 1: prove what exists

Run `check` as an ordinary user and compare every line with Windows itself. Fix the collector when they disagree.

| Compare | With |
| --- | --- |
| CPU model, cores, P and E cores, load | Task Manager; `Get-CimInstance Win32_Processor` |
| Memory total, used, modules, speed | Task Manager; `Get-CimInstance Win32_PhysicalMemory` |
| Network rate, while copying a file | Task Manager. VPN, Hyper-V and WSL adapters must not be counted |
| Disks, type, size, serial | `Get-PhysicalDisk` |
| Volumes and which disk they are on | `Get-Partition`, `Get-Volume` |
| Disk temperature, wear, power-on hours | `Get-PhysicalDisk \| Get-StorageReliabilityCounter` (administrator) |
| NVIDIA readings | `nvidia-smi` |

Then, with the owner's go-ahead, install it as a service:

1. The owner downloads the Windows package from the dashboard: Settings, Add a computer, Windows. You do not need their password. The package supplies `sentinel-agent.json`.
2. Swap in your build of `sentinel-agent.exe` and your scripts, then run `install.ps1` as administrator.
3. The log is `C:\ProgramData\Sentinel Agent\agent.log`. It should say "enrolled with" and the server's address, and the PC should appear on the dashboard without approval.

If it cannot connect, try `Test-NetConnection <server address> -Port 8421`. The agent only makes outbound connections, so it needs no firewall rule here.

Places I would look first. These are guesses from reading the code, not known faults:

- **LocalService sees less than your user.** SMART, NVMe health, temperatures and NVML may work in `check` and fail in the service. Compare the two. If a query needs more rights, tell the owner the smallest change that works; do not simply move the service to LocalSystem.
- `IOCTL_STORAGE_PREDICT_FAILURE` and the NVMe query are sent on a handle opened with zero access. Check that real drivers accept this, including Intel RST/VMD and AMD RAID. USB disks may say "unavailable"; that is acceptable.
- `GetDevicePowerState` on such a handle. A sleeping hard disk must stay asleep: watch one across several minutes of polling.
- `install.ps1` passes `password= '""'` to `sc.exe`. Quoting differs between Windows PowerShell 5.1 and PowerShell 7. Test both.
- Running `install.ps1` a second time must update the agent and keep its identity. `uninstall.ps1` deletes the identity, so a later install shows up as a second computer.
- The CPU code reads processor group 0 only, which means at most 64 threads.
- Restart the PC, and let it sleep and wake. The service must come back and rates must not spike.
- Sentinel should use well under 1 % of a core. On Linux it uses 0.4 % and 14 MB.

## Part 2: CPU, board and fan sensors

Research first, then **stop and give the owner a choice** before building or installing anything that includes a driver.

Starting point: a separate read-only .NET helper using LibreHardwareMonitorLib with PawnIO instead of WinRing0. Check the current releases, licences, signing, whether it works with Memory Integrity on, who may talk to the driver, and what happens on an update. Say what each option can read on *this* board.

Requirements for whatever is chosen:

- The agent that talks to the network stays unprivileged. Only the helper gets extra rights, and it has no network access. On Linux the same split exists: see `ServeSmart` in `internal/collect/smart_linux.go`, where the helper writes a file that the agent reads. The file, pipe or folder must not be writable by ordinary users.
- The agent works fully without the helper, and says "missing dependency" for those sensors.
- Values that cannot be right are dropped. On Linux, unconnected board inputs read 127.5 or -128 °C. See `plausible` in `collect.go`.
- A fan header is listed once its fan has been seen turning. After that, 0 rpm is a real reading.
- Use the existing keys: `cpu.temp`, `core.N.temp`, `cpu.clock` (Hz), `cpu.power` (W), `board.temp`, `fan.<name>` (rpm). The dashboard already knows them. Set `Source` to what really supplied the value.
- Extra files must be added to `packs` in `packages.go`, and to both scripts.

## Part 3: AMD or Intel graphics

Only if this PC has one. Prefer the library the graphics driver already installs (ADLX or ADL for AMD, Level Zero Sysman or IGCL for Intel). Metric names are in `gpuMetrics` in `collect.go`.

## The server is fixed

You cannot rebuild it from here. Keep the wire format as it is. If a change to `internal/model`, `internal/server` or `web` is unavoidable, keep old agents working, include it in the patch and say so at the top of your report. Until phantom is updated, the running server will ignore or refuse it.

## Done means

- Part 1 compared line by line on this PC, with differences fixed or explained.
- The service installed, updated, restarted with the PC, and uninstalled cleanly at least once.
- A unit test in `internal/collect` for each decoder you fix, using real bytes from this PC with serial numbers replaced.
- `go vet` and `go test ./internal/collect` pass, also with `GOOS=linux` for `go vet`.
- Part 2 at least researched and put to the owner. If approved, built and compared with another tool.
- `docs/STATUS.md` updated: this PC's CPU, board, graphics and disks under "Ran on real hardware", and only for what really ran.

## Send back

From a clone: commit to the `windows-agent` branch and, with the owner's OK, push it and open a pull request with the report as its description. The report says what was checked, what was wrong, what is still unverified, and any decision left for the owner.

From the zip: make a patch.

```powershell
git add -A
git commit -m "Windows agent verified on real hardware"
git diff --binary --output=windows-agent.patch handoff-baseline HEAD
```

Do not use `>` for the patch: Windows PowerShell would save it as UTF-16. Write the report to `windows-agent-report.md` next to it. Make sure neither file contains the joining key.

Afterwards the Sentinel session on phantom takes in the change, rebuilds and updates the server, so the other two PCs get the finished agent from the dashboard.
