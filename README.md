# Sentinel

[![CI](https://github.com/blueangelcpt/sentinel/actions/workflows/ci.yml/badge.svg)](https://github.com/blueangelcpt/sentinel/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)

Self-hosted hardware monitoring for the computers on a home network. One Linux server keeps the history and serves a live dashboard. Each computer runs a small, read-only agent that sends its temperatures, loads, fans, memory, network and disk health.

![Overview screen with seven computers](docs/images/overview.png)

*Screenshots show the built-in demo fleet, not real computers.*

> **Status: early.** The server and the Linux agent work on three real computers so far, the Windows agent **on one Windows 11 PC**. See [what was verified, and on what](docs/STATUS.md).

## What it does

- **Live readings** every 2 seconds, pushed to the browser.
- **Computers add themselves.** Install the agent from a package made by your server, and the computer appears on the dashboard within seconds. Strangers on the network have to be approved.
- **History** for a year, in three resolutions that keep the peaks.
- **Alerts** for temperatures, full disks, failing drives, and bad-sector counts that start to rise.
- **Honest gaps.** A sensor that cannot be read says why. It is never shown as zero, estimated or repeated.
- **Private.** No cloud, no account, no telemetry. Even the fonts come from your own server.
- **Small.** In a ten-second measurement the Linux agent used 0.4 % of one core and 14 MB.

## What it can read

| | Linux | Windows 11 (tested on one PC) |
| --- | --- | --- |
| CPU load, per core | yes | yes |
| CPU temperature | yes | Intel, with the PawnIO driver |
| CPU clock | yes | yes |
| Memory, network, volumes, disk throughput | yes | yes |
| SMART health and disk temperature | yes, with `smartctl` | yes, nothing to install |
| Board temperature and fans | yes, where the kernel supports the chip | some Nuvoton chips, with PawnIO |
| NVIDIA graphics | yes | yes |
| Intel Arc graphics | load, memory, temperatures, fan, power, clock | load, and what the driver reports; not yet tried |
| Intel graphics inside a processor | load | load, and what the driver reports; not yet tried |
| AMD graphics | not built | load, and what the driver reports; not yet tried |
| mergerFS pools | yes | |

macOS has no agent yet.

## Screens

| Disks across all computers | One processor |
| --- | --- |
| ![Storage screen](docs/images/storage.png) | ![Processor screen](docs/images/processor.png) |

## Install

You need a Linux computer with systemd for the server. To build: Go 1.27.5 and Node 22, or later.

```sh
git clone https://github.com/blueangelcpt/sentinel.git
cd sentinel
./build.sh
packaging/install-server.sh ~/sentinel-server 192.168.1.10
```

Use your server's own network address, and give it a fixed one in your router. The script prints a setup code. Then:

1. Open `https://192.168.1.10:8420`, accept the server's own certificate once, and create the administrator with the code.
2. Choose **Settings, Add a computer**, and download the package for that system.
3. Unpack it there and run the installer: `sudo sh sentinel-agent/install.sh` on Linux, `install.ps1` as administrator on Windows.

Firewall rules, disk health, board sensors, updates and removal are in [Installing](docs/INSTALLATION.md).

### Just looking?

The console runs on demo data without a server:

```sh
cd web && npm ci && npm run dev
```

## How it works

```
agent (each computer) ──TLS 1.3, outbound only──▶ server (Linux) ──▶ browser
                                                   │
                                                   └─ SQLite
```

Agents open no ports and accept no commands. They trust only the one server certificate named in their package. The server is a single program with the dashboard inside it. More in [Architecture](docs/ARCHITECTURE.md) and [Security](docs/SECURITY.md).

An agent package contains your joining key. Do not share it.

## Documentation

| | |
| --- | --- |
| [Installing](docs/INSTALLATION.md) | Server, agents, sensors, settings |
| [Status](docs/STATUS.md) | What works, what was tested on which hardware, what is missing |
| [Architecture](docs/ARCHITECTURE.md) | Parts and design decisions |
| [Security](docs/SECURITY.md) | Trust model, limits, reporting a problem |
| [Testing](docs/TESTING.md) | Every check and how to run it |
| [API](web/docs/api.md) | Endpoints and stream messages |
| [Web console](web/README.md) | Developing the interface |
| [Changelog](CHANGELOG.md) | What changed in each version |

## Developing

| Folder | |
| --- | --- |
| `cmd/`, `internal/` | Go server and agents |
| `web/` | Vue 3 and TypeScript console |
| `packaging/` | Server installer, Windows build script |
| `docs/` | Documentation and the original design briefs |

```sh
go vet ./... && go test ./...
GOOS=windows go vet ./cmd/sentinel-agent ./internal/collect
```

`CLAUDE.md` holds the project's rules for people and coding agents alike. Two matter most: agents stay read-only, and no hardware is claimed as supported until it has run on that hardware.

## License

[GNU General Public License v3.0](LICENSE)

The logos in `web/src/assets/vendors` are trademarks of their owners. They only show which maker a part comes from, and are not covered by this license.
