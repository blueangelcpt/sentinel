You are a principal software engineer, systems programmer and
software architect.

Design and implement a complete, production-quality, self-hosted,
cross-platform hardware monitoring application called Sentinel.

The application provides a centralised, real-time overview of the
health, hardware, utilisation, temperatures and storage capacity of
all enrolled computers on a local area network.

The primary server must run on a Windows 11 desktop computer.

Deliver a fully functional application, including the monitoring
agents, central server, database, API, live dashboard integration,
installation packages, configuration, documentation and automated
tests.

Do not stop after producing an architectural proposal, scaffold,
prototype or demonstration using simulated data.

============================================================
1. ENVIRONMENT
============================================================

The initial deployment consists of the following types of machines:

- Windows 11 desktop computers.
- Linux desktop computers.
- Linux servers.
- A Linux NAS with potentially eleven or more physical hard disks.
- A Linux HTPC and web server.
- An Intel-based MacBook Pro.
- An Apple Silicon M4 MacBook Pro.

Hardware includes Intel, AMD and Apple processors, integrated
graphics, discrete AMD Radeon, NVIDIA and Intel Arc GPUs, mechanical
hard disks, SATA SSDs and NVMe SSDs.

One Linux machine contains an Intel Arc Pro B60 GPU.

The NAS may use mergerFS to combine multiple independently
formatted physical disks into a single logical storage pool.

The application must remain hardware-independent and extensible.

There must be no hard-coded dependency on the initial computers,
their names, IP addresses or hardware configurations.

Design for approximately 5–30 computers initially, with the ability
to accommodate at least 100 enrolled devices without architectural
changes.

============================================================
2. ARCHITECTURE AND TECHNOLOGY
============================================================

Use a modular monorepo containing:

- Central monitoring server.
- Cross-platform monitoring agent.
- Platform-specific hardware collectors.
- Shared telemetry schemas and contracts.
- Browser-based dashboard.
- Deployment and packaging scripts.
- Automated tests.
- Documentation.

Preferred technology stack:

Server:
- Go.
- Standard library HTTP server or a lightweight, maintained router.
- SQLite with WAL mode.
- Explicit database migrations.
- Embedded static frontend assets.

Monitoring agents:
- Go.
- Platform-native APIs wherever practical.
- Small platform-specific native helpers where Go cannot directly
  access the required hardware information.
- Separate collectors behind well-defined interfaces.

Frontend:
- Vue 3.
- TypeScript with strict mode.
- Vite.
- Pinia where shared state is appropriate.
- Vue Router.
- Apache ECharts or an equivalent performant charting library.
- Semantic HTML5.
- Custom SCSS and CSS custom properties.
- No Bootstrap or Tailwind.

Use Server-Sent Events for live dashboard updates unless a
demonstrable requirement makes WebSockets preferable.

Use a versioned, authenticated HTTPS API for communication between
monitoring agents and the central server.

The central server must run as a Windows Service and be capable of
starting automatically before user login.

The server should require no separately installed database server,
web server, container runtime or development environment.

The compiled frontend must be embedded within the server executable
for production distribution.

The server and agent must operate independently of the internet.

============================================================
3. DEVICE REGISTRATION AND DISCOVERY
============================================================

Each computer runs a lightweight background monitoring agent.

Agents establish outbound connections to the central server.

The installation process must support:

- Explicit server hostname or IP address.
- Optional local discovery using mDNS/DNS-SD.
- A short-lived, single-use pairing token.
- Approval or rejection of pending devices.
- Automatic reconnect after network interruption.
- Persistent device identities.
- DHCP address changes.
- Device renaming.
- Device credential revocation.
- Agent version reporting.
- Agent upgrade compatibility checks.

The server itself must also be monitorable through a locally
installed agent.

Generate a stable application-specific device identity on first
installation. Do not use an IP address as the primary identity.

Allow a user-defined display name, group, role, icon, description
and optional location for each computer.

Example roles:

- Workstation
- Development
- Server
- NAS
- Media centre
- Streaming
- Laptop
- Other

The application monitors enrolled computers. Clearly distinguish
enrolled devices from optional discovery results.

============================================================
4. HARDWARE INVENTORY
============================================================

Collect and maintain a hardware inventory for each device.

General:

- Display name.
- Hostname.
- Operating system.
- OS edition and version.
- Kernel version where applicable.
- CPU architecture.
- Manufacturer.
- Computer model.
- System serial number where available.
- Motherboard manufacturer and model.
- BIOS or firmware version.
- Local IPv4 and IPv6 addresses.
- Network interfaces.
- System uptime.
- Last boot timestamp.
- Agent version.
- Last successful report.
- Agent capabilities.

CPU:

- Manufacturer.
- Model.
- Physical cores.
- Logical processors.
- Performance and efficiency core counts where applicable.
- Base frequency where available.
- Current frequency.
- Maximum supported frequency where available.
- Socket or package identification.

Memory:

- Total installed physical memory.
- Memory type and frequency where available.
- Individual memory modules and capacities where accessible.
- Manufacturer and part numbers where accessible.
- Unified memory indication for Apple Silicon.

GPU:

- All installed graphics adapters.
- Manufacturer.
- Model.
- Integrated or discrete classification.
- Dedicated graphics memory.
- Shared graphics memory where applicable.
- Driver version.
- Stable adapter identifier.

Storage:

- All physical storage devices.
- Manufacturer.
- Model.
- Serial number.
- Firmware version.
- Device identifier.
- Bus and connection type.
- Rotational or solid-state classification.
- Rotational speed where available.
- Nominal capacity in bytes.
- Sector size.
- Removable or fixed classification.
- Associated partitions, volumes and mount points.

Record hardware inventory changes and retain a history of added,
removed and replaced hardware.

============================================================
5. LIVE TELEMETRY
============================================================

CPU:

- Overall utilisation percentage.
- Per-core utilisation.
- Per-core frequency where available.
- Package temperature.
- Per-core temperatures.
- Hottest core.
- Package power consumption where available.
- Thermal throttling indicators where available.

Motherboard and cooling:

- Motherboard or system temperature.
- Chipset temperature.
- VRM temperature where available.
- Available voltage sensors.
- CPU fan speed.
- Chassis fan speeds.
- Pump speed where available.
- Other correctly identified sensors.

GPU:

- Utilisation percentage per adapter.
- GPU core temperature.
- Hotspot or junction temperature.
- Memory junction temperature.
- VRAM used and total.
- Core frequency.
- Memory frequency.
- Power consumption.
- Fan speeds.
- Video encode and decode utilisation where available.
- Compute engine utilisation where available.

Memory:

- Total.
- Used.
- Available.
- Cached.
- Memory utilisation percentage.
- Swap or page file usage.
- Memory pressure where applicable.

Storage:

- Temperature per physical disk.
- Read throughput.
- Write throughput.
- Disk activity.
- IOPS where available.
- Filesystem capacity.
- Used space.
- Free space.
- Available space.
- Used percentage.
- SMART or NVMe health status.

Networking:

- Adapter name.
- Link status.
- Negotiated link speed.
- Current incoming throughput.
- Current outgoing throughput.
- Total bytes transferred.
- Interface errors where available.

Laptop-specific:

- Battery percentage.
- Charging status.
- Battery health where available.
- Cycle count where available.
- External power status.

Use Celsius for temperatures by default.

Store original capacity and throughput values as bytes using
64-bit integers. Perform presentation formatting in the frontend.

Support both decimal and binary storage units.

============================================================
6. PLATFORM-SPECIFIC IMPLEMENTATION
============================================================

Implement a common collector interface with platform-specific
implementations.

Every collector must declare its capabilities, required permissions,
sampling interval, availability and current operating status.

WINDOWS 11

Evaluate and implement appropriate combinations of:

- Windows performance counters.
- Windows CIM and WMI.
- Windows storage management APIs.
- Native system APIs.
- LibreHardwareMonitorLib through an isolated .NET helper.
- NVIDIA NVML.
- AMD ADLX.
- Intel graphics telemetry APIs.
- smartmontools where appropriate.

Use native Windows APIs for routine OS statistics where possible.

Investigate driver compatibility, Windows security features,
licensing and required privileges before selecting low-level
hardware access methods.

Never require users to disable Windows security protections to
obtain sensor readings.

LINUX

Evaluate and implement appropriate combinations of:

- /proc/stat
- /proc/meminfo
- /proc/diskstats
- /proc/net/dev
- /sys/class/hwmon
- /sys/class/thermal
- /sys/class/drm
- lm-sensors
- lsblk with JSON output
- findmnt with JSON output
- statvfs
- smartctl with JSON output
- nvme-cli
- NVIDIA NVML
- AMDGPU sysfs interfaces
- Intel GPU tooling and supported Intel telemetry interfaces.

Explicitly investigate support for Intel Arc Pro B60 hardware
using the relevant Intel Linux graphics drivers.

Support systems with multiple GPUs and headless servers.

Do not assume that an hwmon device number remains stable across
reboots.

MACOS

Support Intel x86_64 and Apple Silicon arm64 independently.

Evaluate and implement:

- Mach host statistics.
- sysctl.
- IOKit.
- Disk Arbitration.
- diskutil with machine-readable output.
- system_profiler for infrequent inventory collection.
- Supported SMC access mechanisms for Intel Macs.
- Apple Silicon temperature and utilisation collectors.
- macmon or equivalent maintained implementations.
- powermetrics where appropriate and explicitly authorised.
- Battery and power management APIs.

Keep private API dependencies isolated and optional.

Account for unified memory, heterogeneous CPU cores and APFS
storage containers.

Do not assume that Intel Mac temperature collection methods work
on Apple Silicon Macs.

ALL PLATFORMS

When a sensor cannot be read, report an explicit status:

- Available.
- Unsupported.
- Permission required.
- Dependency missing.
- Temporarily unavailable.
- Stale.
- Collection error.
- Device sleeping.

Never substitute zero for an unavailable reading.

Never derive a supposed temperature from CPU utilisation or
present an estimated value as a physical sensor measurement.

Retain sensor names, sensor type, source, units, timestamp,
quality and identification information.

============================================================
7. STORAGE MONITORING
============================================================

Storage monitoring is a first-class feature of this application.

A NAS may contain more than eleven physical drives.

Model storage as a relationship between:

- Physical devices.
- Partitions.
- Logical block devices.
- Filesystems.
- Volumes.
- Mount points.
- Storage pools.

Support or gracefully represent:

- Windows drive letters.
- NTFS.
- ReFS.
- Linux ext4 and XFS.
- Btrfs.
- LVM.
- Software RAID.
- mergerFS.
- ZFS where installed.
- macOS APFS containers and volumes.
- External USB storage.
- NVMe devices.
- Network-mounted storage.

Do not assume a one-to-one relationship between a physical disk and
a logical filesystem.

Avoid double counting free or used capacity when filesystems are
mounted multiple times, pooled, mirrored or shared.

For mergerFS, display the total pool utilisation and the individual
underlying disk utilisation separately.

For APFS, account for shared container capacity.

Where physical disk usage cannot be attributed accurately, display
the associated volume or pool usage and clearly identify its scope.

Do not invent per-disk used-space figures.

For each physical disk, collect SMART information where supported:

- Overall health assessment.
- Current temperature.
- Power-on hours.
- Power cycle count.
- Reallocated sectors.
- Current pending sectors.
- Offline uncorrectable sectors.
- Interface CRC errors.
- Reported uncorrectable errors.
- Start/stop count.
- Load/unload cycle count.
- SSD percentage used.
- SSD remaining endurance where reliably available.
- NVMe critical warnings.
- NVMe media errors.
- NVMe available spare.
- Total bytes written where available.

Preserve raw SMART data for diagnostic inspection.

Interpret vendor-specific attributes cautiously.

Track changes in important counters over time.

Do not present a fabricated universal drive health percentage.

Prevent unnecessary wake-ups of sleeping mechanical drives.

Use supported non-waking SMART queries and cache previous readings.
Provide conservative defaults when a drive or USB bridge cannot
reliably report its power state.

Support user-assigned disk labels and physical bay numbers.

For example:

- Bay 01 – Movies
- Bay 02 – Television
- Bay 03 – Music
- Bay 04 – Backups

Ensure that disk identities remain stable when Linux device names
or Windows disk numbers change.

============================================================
8. SAMPLING AND PERFORMANCE
============================================================

Use configurable sampling intervals.

Suggested defaults:

- CPU utilisation: 2 seconds.
- GPU utilisation: 2 seconds.
- Memory utilisation: 2 seconds.
- Network throughput: 2 seconds.
- Disk throughput: 2 seconds.
- CPU and GPU temperatures: 5 seconds.
- Motherboard and fan sensors: 5 seconds.
- Filesystem capacity: 60 seconds.
- Active disk temperatures: 60 seconds.
- SMART attributes: 30 minutes.
- Hardware inventory: startup and every 6 hours.
- Hardware changes: event-driven where practical.
- Heartbeat: 5 seconds.

Use adaptive sampling where appropriate.

Batch telemetry updates to reduce network and database overhead.

Expensive collectors must not block lightweight collectors.

Use timeouts, cancellation, bounded queues, backoff and resilience
against failed or hanging native utilities.

Avoid launching expensive command-line processes every two seconds.

Aim for:

- Average agent overhead below 1% of total system CPU under normal
  conditions.
- Low, bounded memory usage.
- Minimal network traffic.
- Negligible interference with disk standby and laptop battery life.

Benchmark and document actual results, including native helpers.

============================================================
9. CENTRAL SERVER AND DATA STORAGE
============================================================

Implement:

- Device registry.
- Device authentication.
- Telemetry ingestion.
- Capability registry.
- Latest-state cache.
- Historical telemetry storage.
- Hardware inventory.
- Storage topology.
- Alert evaluation.
- Event logging.
- Dashboard API.
- Live event streaming.
- Configuration management.
- Database maintenance.
- Backup and restore.

Maintain the latest telemetry in memory for fast dashboard access.

Do not write every individual sensor sample as a separate database
transaction.

Implement configurable historical aggregation and retention.

Suggested retention policy:

- Live samples in memory: 15 minutes.
- 10-second historical aggregates: 24 hours.
- 1-minute aggregates: 30 days.
- 15-minute aggregates: 12 months.
- Daily aggregates: indefinitely, configurable.
- SMART and hardware history: retained independently.

Store minimum, maximum, average and sample count for numerical
aggregates so that brief temperature spikes remain visible.

Use UTC internally and localise timestamps in the frontend.

Handle duplicate submissions, out-of-order samples, clock drift,
agent restarts and missed reports.

Run automatic database maintenance and expose database storage
consumption in the administration interface.

Provide a documented API contract using OpenAPI and versioned
telemetry schemas.

============================================================
10. DEVICE STATES
============================================================

Implement explicit, configurable device states.

Suggested defaults:

- Online: report received within 15 seconds.
- Stale: no report for 15–60 seconds.
- Offline: no report for more than 60 seconds.
- Sleeping: explicit supported sleep notification.
- Maintenance: manually suppressed monitoring.
- Pending: awaiting pairing approval.
- Disabled: administratively disabled.

Keep connectivity state separate from hardware health.

A computer may be online and critical at the same time.

Do not assume that a missing laptop heartbeat means that it is
asleep.

Retain the last known readings with timestamps when a machine becomes
unreachable.

Exclude stale readings from current fleet statistics and alerts
where appropriate.

============================================================
11. ALERTING AND HEALTH EVALUATION
============================================================

Implement configurable health policies at global, device, component
and individual sensor level.

Support:

- CPU temperature.
- GPU temperature.
- GPU hotspot temperature.
- Motherboard temperature.
- HDD temperature.
- SSD and NVMe temperature.
- Storage utilisation.
- Remaining free space.
- SMART failures.
- Increasing reallocated sector counts.
- Pending and uncorrectable sectors.
- NVMe critical warnings.
- Fan failures.
- Unexpected device disconnection.
- Missing sensors.
- Sustained high utilisation.
- Hardware changes.

Support:

- Informational.
- Warning.
- Critical.
- Acknowledged.
- Resolved.
- Suppressed.

Separate severity from acknowledgement and lifecycle state.

Use configurable sustained-duration rules, hysteresis and recovery
periods to avoid alert flapping.

Use manufacturer-reported thermal limits where reliable.

Provide editable starting policies for different hardware classes.
Clearly identify generic thresholds as configurable defaults.

Do not apply one universal temperature threshold to mechanical
disks, NVMe drives, CPUs and GPUs.

Include an event timeline and alert history.

Provide optional browser notifications, Windows notifications,
email and generic authenticated webhooks.

External notification services must be disabled by default.

The monitoring agent must be read-only.

Do not implement fan control, remote shutdown, remote shell,
arbitrary command execution or hardware modification.

============================================================
12. DASHBOARD FUNCTIONALITY
============================================================

Implement the frontend according to the accompanying UI design
specification.

Required views:

1. Fleet overview.
2. Compact machine comparison.
3. Individual machine details.
4. Physical disk inventory.
5. Storage pools and filesystems.
6. Thermal monitoring.
7. Historical performance.
8. Alerts and events.
9. Device management.
10. Settings and diagnostics.
11. Full-screen monitoring mode.

Support:

- Live updates without page refresh.
- Device search.
- Sorting.
- Filtering.
- Grouping.
- Custom device ordering.
- Configurable dashboard layouts.
- Collapsible groups.
- Show/hide offline computers.
- Temperature and capacity unit preferences.
- Persisted user preferences.
- Historical time-range selection.
- CSV and JSON exports.
- Responsive desktop, tablet and mobile views.

Use a consistent measurement contract throughout the application.

Every measurement must have:

- Stable identifier.
- Component identifier.
- Human-readable label.
- Numerical value or null.
- Unit.
- Collection timestamp.
- Availability status.
- Source.
- Health severity where applicable.

Represent connectivity, measurement availability and hardware
health independently.

============================================================
13. SECURITY
============================================================

Treat the LAN as an untrusted network.

Implement:

- TLS for agent communications.
- Secure device pairing.
- Unique device credentials.
- Credential rotation and revocation.
- Server identity validation.
- Authenticated dashboard access.
- Secure session management.
- CSRF protection where applicable.
- Restricted CORS.
- Request validation.
- Rate limiting.
- Maximum payload sizes.
- Safe handling of hardware-provided strings.
- Parameterised database queries.
- Secure local credential storage.
- Audit logging for administrative changes.

Bind the dashboard to localhost by default.

Allow authenticated LAN dashboard access through explicit
configuration.

Allow agent ingestion on explicitly configured LAN interfaces.

Use least-privilege service accounts wherever practical.

Isolate elevated hardware access inside narrowly scoped helpers.

Never construct shell commands from untrusted device names, sensor
values or remote input.

Never expose privileged hardware interfaces directly over the LAN.

Do not transmit telemetry to external services.

============================================================
14. INSTALLATION AND DISTRIBUTION
============================================================

Provide:

Windows:
- Server installer.
- Agent installer.
- Combined local server and agent installation option.
- Windows Service registration.
- Optional system tray launcher.
- Start, stop and restart controls.
- Explicit firewall configuration.
- Clean uninstall procedure.

Linux:
- Packages for Debian/Ubuntu where practical.
- Portable binary distribution.
- systemd service.
- Documented hardware access permissions.
- Dependency detection.

macOS:
- Intel and Apple Silicon builds.
- launchd service configuration.
- Installation and removal instructions.
- Documented permissions and optional dependencies.
- Signing and notarisation instructions where applicable.

Provide a first-run setup wizard that:

1. Creates the administrator account.
2. Configures the monitoring server.
3. Registers the local Windows machine.
4. Generates the required certificates.
5. Displays installation instructions for additional computers.
6. Provides temporary pairing codes.
7. Confirms connectivity and available monitoring capabilities.

The deployed application must not require Docker.

============================================================
15. ENGINEERING STANDARDS
============================================================

Use:

- Clear separation of responsibilities.
- Small, cohesive packages.
- Explicit interfaces for collectors.
- Dependency injection where useful.
- Structured logging.
- Consistent error handling.
- Context cancellation.
- Graceful shutdown.
- Bounded concurrency.
- Versioned configuration.
- Automated migrations.
- Strict TypeScript.
- Tabs for indentation where supported.
- Semantic HTML.
- Accessible user interface components.
- Reusable SCSS and design tokens.

Avoid unnecessary abstractions, microservices and distributed
infrastructure.

Maintain an architecture decision record for significant technical
decisions.

Evaluate all third-party dependency licences and distribution
requirements.

============================================================
16. TESTING AND ACCEPTANCE
============================================================

Provide automated tests covering:

- Collector parsing.
- Sensor availability.
- Unit conversion.
- Capacity calculations.
- Storage topology.
- mergerFS pool accounting.
- APFS shared capacity.
- Multiple partitions per drive.
- Multiple GPUs.
- Counter resets.
- Sleeping disks.
- Agent disconnection.
- Device reconnection.
- Duplicate telemetry.
- Authentication and revocation.
- Alert evaluation and hysteresis.
- Historical aggregation.
- Retention and database maintenance.
- Frontend rendering.
- API integration.

Create deterministic fixtures representing all supported operating
systems and the hardware configurations described above.

Provide an optional demonstration mode, clearly identified as such,
for UI development and testing.

Production mode must never silently substitute simulated data.

Run a sustained ingestion benchmark with at least 30 simulated
devices and realistic sensor counts.

Provide a platform verification matrix distinguishing:

- Implemented.
- Unit tested.
- Integration tested.
- Verified on physical hardware.
- Awaiting physical hardware verification.
- Unsupported.

Do not claim cross-platform hardware compatibility solely because
the application compiles.

============================================================
17. IMPLEMENTATION PROCESS
============================================================

Begin by inspecting the existing repository and development
environment.

Create the following documents:

- README.md
- ARCHITECTURE.md
- IMPLEMENTATION_PLAN.md
- TELEMETRY_SCHEMA.md
- API specification
- HARDWARE_SUPPORT.md
- SECURITY.md
- INSTALLATION.md
- TESTING.md

Then implement the application in working vertical increments:

Phase 1:
Server, database, authentication, local Windows agent and live
telemetry.

Phase 2:
Working fleet dashboard and individual machine details.

Phase 3:
Linux monitoring, storage topology, SMART and NAS support.

Phase 4:
Intel and Apple Silicon macOS collectors.

Phase 5:
Historical telemetry, alerting and notifications.

Phase 6:
Complete UI integration, packaging, installation, optimisation
and testing.

Continue through all phases without waiting for approval between
ordinary implementation steps.

Document genuine blockers and continue implementing independent
components.

The final deliverable must include source code, build scripts,
working application binaries for platforms available to the build
environment, installation instructions, test results and an honest
list of any remaining hardware verification requirements.

The application must be usable as a real monitoring system.