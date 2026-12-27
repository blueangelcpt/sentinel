# Status

Phase 1, 2026-12-26.

## Works

Server, database, first-run setup and sign-in, automatic enrolment, approval and removal, live readings, offline computers with their last readings, history, threshold alerts with hysteresis, events, agent packages.

## Verification

| | Compiles | Unit tests | Ran on real hardware |
| --- | --- | --- | --- |
| Server on Linux | yes | yes | phantom |
| Linux agent: CPU, memory, network, disks, volumes, Intel temperatures, nct6779 board, NVIDIA GT 730 | yes | parsers | phantom |
| Linux agent: NVMe, i5-7400, i7-4790K | yes | parsers | aquaron, nastergal |
| Linux agent: mergerFS pool | yes | mergerFS list | nastergal |
| Linux agent: AMD CPUs, LVM, software RAID, batteries, hybrid Intel cores, arm64 | yes | core lists | no |
| Windows agent: CPU load, memory, network, disks, volumes | yes | byte layouts | `check` only, on a GitHub virtual machine (Windows Server 2025), run as administrator |
| The same on Windows 11, with P and E cores and memory modules | yes | byte layouts | `check` only, as an ordinary user: BLUE (i5-14400F, MSI PRO B760M-E DDR4) |
| Windows agent: NVIDIA through NVML, with fan speed | yes | stack growth, structure versions | `check` only: BLUE (RTX 3070 Ti, driver 616.92). As a service: BLUE and an RTX 3060 Ti (driver 621.40), whose fans stood still at idle. Fan speed not compared with another tool |
| Windows agent: CPU clock from the performance counter | yes | needs two samples | BLUE, also as a service: 3,928 MHz against 3,924 in Windows |
| Windows sensor helper through PawnIO 2.2: Intel CPU and core temperatures, package power; NCT6687D board temperature and fans | yes | simulated chip and registers, refused writes | BLUE, with Memory Integrity on and FanControl running. An HP laptop (i5-1135G7): processor only, its sensor chip (type 5570) is not supported. A PC with an i7-9700K on an ASUS TUF B360M-PLUS GAMING: processor only, its BIOS locks the sensor chip. Values not yet compared with another tool |
| Windows sensor helper: Nuvoton NCT6779 to NCT6798 | yes | simulated chip, refused writes | **no** |
| Windows: graphics statistics (Intel, AMD, Intel Arc) | yes | engine arithmetic | BLUE's NVIDIA card only: same clocks, temperature and load as NVIDIA's tool and Windows. Intel Iris Xe in an HP laptop (i5-1135G7): load and video decode only, not compared with another tool; its driver gives Windows no clock, temperature or power. **No** AMD graphics yet |
| Windows: idle hard disks can go to sleep | yes | yes | BLUE: with the agent running, an unused disk slept 22 minutes after its last use, as with the agent stopped, and stayed asleep for over 3 minutes until a program used it. Starting the agent wakes sleeping disks once |
| `install.ps1`: PawnIO | yes | no | Download, checksum and version check on BLUE. The driver installation itself: **no** |
| Windows agent: install script, update that keeps the identity, services, joining the server | yes | no | BLUE and the HP laptop; first install only: the ASUS PC |
| Windows agent: battery | yes | no | The HP laptop, full and on mains only |
| Windows agent: sleep | yes | no | The HP laptop: reported again by itself each time it woke. Once, the first network rate after waking was impossibly high (3.4 GB/s); not fixed yet |
| Windows agent: uninstall, restart | yes | no | **no** |
| SMART and disk temperatures on Linux, through smartctl 7.4 and 7.5 | yes | sample output | phantom, aquaron (USB and NVMe), nastergal: 13 disks; bad-sector and error counts match smartd's logs |
| SMART: sleeping, failing or unsupported disks | yes | sample output | no |
| SMART and mechanical disk temperatures on Windows, without smartctl | yes | byte layouts | NVMe on the same virtual machine. BLUE, without administrator rights: NVMe (Crucial P310) and two SATA hard disks (ST3000VX000, ST2000DM008); values not compared with another tool |
| Linux agent: memory modules, from a copy of the firmware table that systemd provides | yes | made-up table | phantom, aquaron, nastergal: sizes agree with the memory Linux sees; speeds and part numbers not compared with another tool |
| Intel graphics on Linux: Arc through xe (temperatures, fan, power, clock), integrated (listed, no sensor) | yes | names | aquaron (Arc Pro B60), nastergal (HD 4600) |
| Load of Intel graphics on Linux | yes | layouts | aquaron (compute, under a language model), nastergal (idle desktop only). Video engines under load: no |
| Memory use of Intel Arc on Linux | yes | layouts | aquaron: rose and fell with a language model, in line with its own figure |
| Board temperature and fans through nct6775 | yes | no | phantom (NCT6779), nastergal (NCT6791), aquaron (NCT6795) |
| Linux install script | n/a | syntax only | phantom (systemd 255), aquaron (259), nastergal (261) |
| macOS | reports in, no readings | no | no |

## Known gaps

- Some older NVIDIA cards, such as the GT 730, do not report load. Their driver answers "N/A".
- Drives the desktop mounts under `/run/media/<user>` or `/media/<user>` are private to that user, so the agent cannot read their space. Seen on aquaron. Mounting them elsewhere through `/etc/fstab` avoids it.

- Windows: "memory cached" read about 1.4 GB on BLUE where the standby and modified lists together were 1.7 GB. Not explained yet.

## Not built yet

- Windows: temperature and power of AMD processors, and board chips other than the NCT6687D and the NCT6779 to NCT6798. The helper names the chip it found.
- CPU power on Linux needs root, which the agent does not have.
- AMD graphics on Linux.
- Network scan and the screen for it.
- Finding a server whose address changed.
- Notifications. The server refuses to switch them on.
- Alerts for fans, missing sensors and computers going offline (going offline is an event).
- The rest of the interface list: binary units, JSON export, show/hide offline, database size, backup, audit screen, extra availability states.
