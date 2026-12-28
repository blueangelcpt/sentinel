# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). Versions follow [Semantic Versioning](https://semver.org/). While the version starts with 0, anything may still change.

## [Unreleased]

### Added

- Memory modules on Linux: slot, size, speed and part number. systemd gives the agent a private copy of the firmware table that lists them, so it still needs no root rights.
- README, changelog, license and automated checks on Linux and Windows.
- A brief for finishing the Windows agent, and a script that builds only that agent.
- CPU temperature and power, board temperature and fans on Windows, through a separate read-only helper and the PawnIO driver. Intel processors, the Nuvoton NCT6687D, and the family from NCT6779 to NCT6798; that family has not yet run on Windows.
- `install.ps1` installs or updates the PawnIO driver, from its author's release and checked against a fixed checksum. `-NoPawnIO` leaves it out.
- Load, clocks, temperature and fan of Intel, AMD and other graphics on Windows, as far as their drivers report them.
- CPU clock on Windows, from its own performance counter, without a driver.
- NVIDIA fan speed on Windows, with drivers new enough to report it.
- Browser tab, touch and app icons, and a web app manifest.
- Logos beside the names of processors, graphics adapters, disks and operating systems. The disk table also names the maker when the disk only gives a model.

### Changed

- New look for the console: the Prismatic Fold logo, a midnight colour scheme and the Inter typeface. See `web/docs/brand-guide.md`.

### Fixed

- Some disks showed their connection type, NVMe, as their maker. The maker now comes from the model name.
- On Windows computers whose sensor chip Sentinel cannot read, the status said that the CPU sensors were missing too, and that something had to be installed. The processor and the board now have a line each, and hardware that cannot be read says "Not supported".
- After a server update, a dashboard tab that was already open could not open most pages until it was reloaded. It now reloads by itself.
- The Windows agent kept idle hard disks from going to sleep. It now leaves a hard disk alone while nothing uses it; its temperature is not updated in that time.
- NVIDIA answers on Windows were sometimes lost, so the card could go missing for a moment.
- NVIDIA memory in use on Windows no longer counts what the driver reserves for itself.

## 0.4.1 - 2026-12-26

### Fixed

- The graphics helper no longer keeps an idle Intel Arc card awake when the desktop wakes it for a moment.

## 0.4.0 - 2026-12-26

### Added

- Load of Intel graphics on Linux, and memory use of Intel Arc cards, read by a separate helper without root rights or network access.

## 0.3.0 - 2026-12-26

### Added

- SMART health, power-on hours and hard disk temperature on Windows, without extra software. Not yet run on a Windows PC.
- Intel Arc graphics on Linux: chip and memory temperature, fan, power and clock.
- Graphics built into Intel processors are listed, with the reason they have no temperature.

### Fixed

- A full 16-bit power-on counter (65,535 hours) is shown as unknown.

## 0.2.0 - 2026-12-26

### Added

- SMART health and disk temperatures on Linux through `smartctl`, read by a separate helper without network access. Sleeping disks are not woken.
- Alerts when a drive predicts its own failure, or when its bad-sector or error count rises.
- The SMART interval in Settings now takes effect.
- Installing from a newer package updates an agent and keeps its configuration.

## 0.1.0 - 2026-12-26

### Added

- Server with SQLite storage, first-run setup, sign-in, live stream, history, alerts and events.
- Agents for Linux and Windows. Windows compiled only.
- Automatic joining with a key, approval for computers without it, and pinned certificates.
- Web console connected to the server, with a demo mode.
- Server installer for a systemd user service.

[Unreleased]: https://github.com/blueangelcpt/sentinel/commits/main
