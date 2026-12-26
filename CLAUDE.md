# Sentinel

Self-hosted hardware monitoring for a home LAN. Go server and agents, Vue 3 web interface.

## Read first

1. `docs/briefs/02-application.md`: the full application brief (server, agents, security, packaging, tests).
2. `docs/briefs/01-interface.md`: the interface brief. The interface it describes is built, in `web/`.
3. The owner's additions below. They override the briefs where they conflict.

## The owner's additions

- The server, its database and everything else on the back-end run on Linux (phantom). The three Windows 11 machines only run the agent, which sends telemetry. Decided 2026-12-26; replaces the earlier plan to host the server on BLUE.
- The server scans the network and lists every attached device. From that list it shows which machines run the Sentinel agent, and reports on those.
- A computer with the agent installed must appear on the dashboard by itself when it comes online. No adding or approving by hand. This overrides the brief's approval step as the default.
- Once seen, a computer stays, and shows how long it has been offline.

## Where things stand

Phase 1 works on phantom with real readings. See `docs/STATUS.md` for what is built, what was verified and on which hardware, and what is next. The Windows agent has run only its self-check, on a virtual machine in CI, never on a real PC.

- Branding is the Prismatic Fold. Follow `web/docs/brand-guide.md`; artwork is in `web/src/assets/brand` and `web/public`.
- `cmd/`, `internal/`: Go server and agents. `internal/model` and `web/src/telemetry/schema.ts` mirror each other; change both together.
- `web/`: the console. The build copies it into the server binary.
- Working on a Windows PC? Follow `docs/handoff/WINDOWS-AGENT.md`; `packaging/build-agent.ps1` builds only the agent.
- `./build.sh` builds everything into `build/`. `docs/TESTING.md` lists the checks.
- On phantom, `. ./env.sh` first: Go lives on the storage drive, and temporary files must not go to `/tmp` or the nearly full system disk.

## Built as proposed, not yet confirmed by the owner

- **Automatic enrolment without trusting everything on the LAN.** The server hands out agent installers that already carry an enrolment key and the server's certificate fingerprint. Any agent with the key enrols itself; one without it waits for approval. (A setting to accept any agent on the local network is not built.) This keeps the zero-touch behaviour and the brief's "treat the LAN as untrusted" rule.
- **Finding the server.** Agents connect outbound only. They try each address in their package and accept a server only if its certificate fingerprint matches. (mDNS or a UDP query for a changed address is not built.)
- **Scanning (not built).** Limit it to the machine's own private subnets. Combine the ARP table, a light probe, mDNS and reverse DNS. Match results to enrolled machines by the MAC addresses their agents report, not by IP.
- **Windows CPU, board and fan sensors (not built).** An isolated, read-only .NET helper using LibreHardwareMonitorLib.

## Findings to carry forward

- Microsoft Defender flags the WinRing0 driver that older LibreHardwareMonitor builds use (CVE-2020-14979). Do not ship it or ask for a Defender exclusion. A PawnIO-based LibreHardwareMonitor exists; check its current release, licence and driver requirements before choosing it.
- Intel Arc Pro B60 on Linux: the xe driver's kernel documentation lists package temperature as `temp2_input` and VRAM temperature as `temp3_input` from kernel 6.15, and fan speed from 6.14. Find the hwmon directory through the PCI device, since hwmon numbers change between boots.
- Intel load counters: an open `xe` performance counter holds the card out of C6 (about 5 W on the B60; 33.4 W idle with 0.4.1, 33 W without the helper). Check idle power after any change to the graphics helper.
- smartmontools is GPL. Prefer detecting an installed copy over bundling it, or meet its source terms.

## Rules

- Never show simulated data in production, never replace a missing reading with zero, never estimate a sensor.
- Agents are read-only: no remote commands, shutdown, shell or fan control.
- Do not claim hardware support that has not been run on that hardware. Record it in the verification matrix.
- The repository is public: no keys, serial numbers, MAC addresses or other personal details in it. Add notable changes to `CHANGELOG.md`.
- Ask before installing a service, driver or firewall rule on any machine, and before the first network scan.
- Follow the phases in section 17 of the application brief. Confirm the Windows agent on a real Windows 11 machine before starting other platforms.
