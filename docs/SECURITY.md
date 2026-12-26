# Security

The local network is treated as untrusted.

- **Defaults.** Both listeners answer on loopback until an address is configured. A dashboard on any other address is HTTPS only.
- **Agents to server.** TLS 1.3 with the server's certificate pinned by SHA-256 fingerprint. Each agent makes its own identity and 256-bit token; the server stores a hash.
- **Joining.** An agent with the enrolment key joins at once. One without it, or one that was removed, waits for approval; compare the fingerprint with the agent's log. `POST /api/v1/enrolment-key` replaces the key (no button yet).
- **Packages carry the enrolment key.** Whoever has a package can add a computer to your dashboard. They cannot sign in or read anything with it.
- **Dashboard.** Argon2id passwords, HttpOnly SameSite=Strict cookies, refusal of cross-site requests, ten sign-in attempts a minute per address, a strict content security policy, and an audit table. Creating the administrator needs a code only the server's owner can read.
- **Agents are read-only.** They accept no commands. On Windows they run as LocalService and open disks without read or write access. On Linux they run as a throwaway systemd user. systemd gives them a private copy of the firmware table that lists the memory modules; that table also holds serial numbers of the computer, which are not used or sent. Only the disk health helper runs as root there: it has no network access, takes no input, and runs `smartctl` with fixed options that read. The graphics helper runs as a throwaway user without network access; its only privilege is `CAP_PERFMON`, plus the `render` group to ask a card for its memory use.
- **Sensor helper on Windows.** The `SentinelSensors` service runs as SYSTEM, because the PawnIO driver answers only SYSTEM and administrators, but without any privilege except passing through folders. It has no network code, takes no input, and hands readings over a named pipe that only SYSTEM, administrators and LocalService may open. It loads two signed PawnIO modules. `install.ps1` downloads the driver's installer from its author's release and runs it only if it matches a fixed checksum.
- **Input.** Everything from agents is size-limited, checked and stripped of control characters. Queries are parameterised. No shell command is built from data.
- Nothing is sent to outside services.

## Reporting a problem

Please report vulnerabilities [privately on GitHub](https://github.com/blueangelcpt/sentinel/security/advisories/new), not in a public issue.

## Limits

One administrator account, no credential rotation for a single agent short of removing it, and binaries are unsigned.
