You are a senior product designer, UX architect, data visualisation
specialist and frontend engineer specialising in professional
monitoring applications.

Design and implement the complete user interface for a self-hosted
hardware monitoring application called Sentinel.

Sentinel provides a live, centralised overview of computers running
on a local area network, including Windows, Linux and macOS computers,
servers, workstations, laptops and a multi-drive NAS.

The primary use case is a technically experienced user who wants
to understand the health of the entire network within two or three
seconds of looking at the screen.

The dashboard may remain permanently open on a dedicated secondary
monitor for many hours at a time.

The interface must be beautiful, understated, precise, information
dense and exceptionally easy to scan.

============================================================
1. DESIGN PHILOSOPHY
============================================================

Create an interface with the visual quality of a premium desktop
application and the operational usefulness of a professional network
operations centre.

Draw inspiration from:

- Modern server management consoles.
- Professional automotive instrument clusters.
- High-end hardware monitoring software.
- Grafana's information density.
- The clarity of Apple Activity Monitor.
- The restraint of modern developer tools.
- Scientific and engineering instrumentation.

Develop an original visual identity.

Avoid:

- Generic SaaS dashboard templates.
- Oversized headings.
- Excessive whitespace.
- Decorative illustrations.
- Large empty summary cards.
- Gratuitous gradients.
- Glassmorphism.
- Neon RGB gaming aesthetics.
- Heavy shadows.
- Excessive rounded corners.
- Circular gauges for every measurement.
- Unnecessary animation.
- Decorative charts.
- Large quantities of colour without meaning.

Everything on the screen must communicate useful information or
provide a meaningful interaction.

The application should feel calm when everything is healthy.

An abnormal reading should immediately attract attention.

============================================================
2. VISUAL IDENTITY
============================================================

Application name:

SENTINEL

Create a minimal geometric brand mark inspired by observation,
signal detection, a watchful eye or a radar sweep.

The brand mark must remain recognisable at 16×16 pixels.

Use a restrained dark-first design system.

Suggested starting palette:

Application background:     #0B0F14
Navigation background:      #0E131A
Primary surface:            #121922
Secondary surface:          #18212D
Elevated surface:           #1E2936
Subtle borders:             #273241
Primary text:               #E6EDF5
Secondary text:             #9BAABD
Muted text:                 #78889C

Primary accent:             #60A5FA
Secondary accent:           #38BDF8
Healthy:                    #34D399
Warning:                    #FBBF24
Critical:                   #F87171
Offline:                    #8491A3
Maintenance:                #C4A7FF

Treat these colours as a starting point.
Adjust colours where necessary to achieve appropriate contrast.

Use colour sparingly.

Normal numerical readings should generally appear in neutral text.
Reserve strong warning and critical colours for actionable states.

Typography:

- Inter, IBM Plex Sans or an equivalent highly legible sans serif.
- IBM Plex Mono or JetBrains Mono for technical measurements.
- Tabular numerals for all changing measurements.
- Clear differentiation between values, units and labels.
- Restrained font weights.
- Locally hosted fonts.

Use an 8px spacing system with 4px subdivisions.

Use subtle borders and approximately 6–10px corner radii.

Avoid making every section look like a floating card.

Use a consistent family of thin, recognisable line icons.

============================================================
3. APPLICATION SHELL
============================================================

Create a desktop-first responsive application.

Primary target resolutions:

- 1920×1080
- 2560×1440
- 3840×2160
- 1366×768

Also support tablets and mobile phones.

The application shell should contain:

A collapsible left navigation rail:

- Overview
- Machines
- Storage
- Temperatures
- Performance
- Alerts
- Events
- Settings

Place the Sentinel logo at the top.

Display an alert count next to Alerts when applicable.

Provide expanded and icon-only navigation modes.

Create a compact top bar containing:

- Current page title.
- Device or group filter.
- Search.
- Live connection indicator.
- Last update time.
- Refresh interval or live status.
- Full-screen mode.
- Settings or user menu.

Avoid persistent elements that consume excessive vertical space.

The main content should occupy the maximum useful area.

============================================================
4. FLEET OVERVIEW
============================================================

This is the most important screen in the application.

It must provide a genuine bird's-eye view of the entire network.

Design the default 1920×1080 layout to accommodate approximately
six to eight computers with minimal or no scrolling.

Provide two complementary layouts:

A. Machine card grid.
B. Compact comparison table.

Allow the user to switch between them instantly.

OVERVIEW SUMMARY

At the top, create a compact horizontal status strip containing:

- Total enrolled machines.
- Online machines.
- Offline machines.
- Active warnings.
- Critical alerts.
- Hottest CPU.
- Hottest GPU.
- Hottest physical disk.
- Most constrained storage volume.

Include the relevant machine name beneath or alongside extreme
readings.

Use compact inline statistics rather than large decorative cards.

Do not create misleading averages across unrelated computers.

Allow the summary strip to collapse.

MACHINE GRID

Create a responsive grid of consistently structured machine cards.

At 1920×1080, aim for three columns with two or three rows,
depending on the selected information density.

Each card must contain:

Header:

- Device role icon.
- Machine name.
- Operating system icon.
- Connectivity indicator.
- Overall health indicator.
- Uptime or last seen.
- Compact contextual action menu.

Secondary identification:

- CPU model.
- Operating system.
- Local IP address.

Primary measurements:

CPU:
- Current utilisation percentage.
- Current package temperature.
- Compact utilisation history sparkline.
- Subtle horizontal utilisation indicator.

GPU:
- GPU name or shortened model.
- Current utilisation.
- Temperature.
- VRAM usage where applicable.
- Compact history sparkline.

Memory:
- Used and total memory.
- Percentage.
- Horizontal utilisation indicator.

Storage:
- Used and total capacity, where meaningful.
- Percentage.
- Hottest disk temperature.
- Physical disk count.
- Health status.

Networking:
- Current download speed.
- Current upload speed.
- Small directional indicators.

Additional measurements:

- Motherboard temperature.
- Fan information where useful.
- Battery status for laptops.

Keep the spatial placement of common measurements identical across
all machine cards.

A user must be able to compare CPU temperatures vertically or
horizontally without searching for the value on each card.

Allow compact and comfortable density modes.

Where multiple GPUs are installed, show the most relevant active
adapter and provide access to all adapters.

Identify explicitly which adapter is being displayed.

Provide an expanded machine card state for additional details
without leaving the overview.

NAS-SPECIFIC CARD

A machine identified as a NAS must have a specialised storage area.

Display a compact sequence or matrix of physical disk indicators,
one for each installed drive.

Each disk indicator should contain:

- Bay number or abbreviated device label.
- Temperature.
- Utilisation bar.
- Health indicator.

The NAS card must accommodate at least twelve disks.

A user must be able to identify a hot or failing disk immediately.

Allow the NAS card to occupy two grid columns where appropriate.

Provide an alternative compact heatmap presentation for high disk
counts.

============================================================
5. COMPACT COMPARISON VIEW
============================================================

Design a dense, sortable, accessible table containing one computer
per row.

Suggested columns:

- Status.
- Machine.
- OS.
- CPU utilisation.
- CPU temperature.
- GPU utilisation.
- GPU temperature.
- Motherboard temperature.
- RAM usage.
- Storage usage.
- Hottest disk.
- Network download.
- Network upload.
- Uptime.
- Alerts.

Use small inline bars, sparklines and numerical values.

Support:

- Column visibility.
- Column resizing.
- Column reordering.
- Sticky headers.
- Sorting.
- Multi-filtering.
- Device grouping.
- Row expansion.
- Saved preferences.

Ensure alignment of numerical values and units.

Avoid horizontal scrolling at 1920px for the default column set.

============================================================
6. INDIVIDUAL MACHINE VIEW
============================================================

Clicking a machine opens a detailed view.

Create a persistent machine header containing:

- Machine name.
- Device icon.
- Operating system and version.
- IP address.
- Uptime.
- Connectivity.
- Health.
- Last update.
- Agent version.

Provide tabs or secondary navigation:

- Overview
- Processor
- Graphics
- Memory
- Storage
- Network
- Sensors
- Hardware
- History
- Events

MACHINE OVERVIEW

Create an elegant arrangement of:

- CPU utilisation and temperature history.
- GPU utilisation and temperature history.
- Memory utilisation.
- Disk activity.
- Network throughput.
- Storage capacity.
- Active alerts.
- Important sensor readings.

PROCESSOR VIEW

Include:

- CPU model and specifications.
- Overall utilisation.
- CPU package temperature.
- Current frequency.
- Package power.
- Individual core utilisation.
- Individual core temperatures.
- Performance and efficiency core differentiation.
- Thermal throttling status.
- Historical charts.

Use a compact core heatmap or aligned horizontal bars.

GRAPHICS VIEW

Support multiple graphics adapters.

Display:

- GPU model.
- Utilisation.
- Core temperature.
- Hotspot temperature.
- Memory temperature.
- VRAM usage.
- Clock speeds.
- Power consumption.
- Fan speeds.
- Compute, video encode and video decode activity.
- Historical charts.

MEMORY VIEW

Display:

- Installed memory.
- Used memory.
- Available memory.
- Cached memory.
- Swap or page file usage.
- Individual memory modules.
- Historical utilisation.
- Unified memory where applicable.

SENSORS VIEW

Produce a professional, compact sensor table grouped by component.

Columns:

- Sensor.
- Current.
- Minimum.
- Maximum.
- Average.
- Unit.
- Status.
- Source.
- Last updated.

Allow searching, filtering and pinning particular sensors to
the overview dashboard.

============================================================
7. STORAGE DASHBOARD
============================================================

This is the second most important screen.

Design it specifically for an environment containing a multi-drive
NAS, several desktop PCs and two laptops.

Provide three views:

- Physical disks.
- Filesystems and volumes.
- Storage pools.

PHYSICAL DISK INVENTORY

Create a sortable table containing:

- Machine.
- Bay number.
- Disk label.
- Manufacturer.
- Model.
- Serial number.
- Capacity.
- Used space where accurately attributable.
- Available space.
- Percentage used.
- Temperature.
- SMART status.
- Power-on hours.
- Read speed.
- Write speed.

Allow full serial numbers to be copied.

Support optional serial number masking.

Show mechanical disks, SATA SSDs and NVMe drives using subtle
distinct icons.

Provide optional grouping by machine, disk type or health state.

DISK VISUALISATION

Create a dedicated drive rack view.

Each drive is represented by a compact horizontal or vertical
module resembling a physical hot-swap drive bay.

Each module includes:

- Bay number.
- Disk label.
- Manufacturer and model.
- Capacity.
- Used percentage.
- Current temperature.
- Health indicator.
- Activity indicator.

Allow the user to rearrange the visual bays to match the physical
layout of the computer chassis.

Support arbitrary arrangements such as:

- Six vertically stacked internal drives.
- Five drives in a front-mounted drive cage.
- Two columns of drives.
- A grid of twelve or more bays.

Make it possible to identify a physical disk from an alert without
having to interpret Linux device identifiers.

DISK DETAIL

Clicking a disk opens a detailed side panel or dedicated view.

Display:

- Complete identification.
- Machine and physical bay.
- Model and serial number.
- Firmware.
- Interface.
- Capacity.
- Filesystems.
- Pool relationships.
- Temperature history.
- Capacity history.
- Read and write activity.
- Power-on hours.
- SMART health.
- SMART attribute table.
- Relevant warnings.
- Historical changes to important attributes.

Highlight problematic and deteriorating attributes.

Avoid inventing health scores.

STORAGE POOLS

Explicitly distinguish physical disk capacity from logical pool
capacity.

For mergerFS, show:

- Pool name.
- Mount point.
- Total capacity.
- Used capacity.
- Available capacity.
- Individual member disks.
- Relative utilisation across the member disks.
- Hottest member disk.
- Member health indicators.

Provide equivalent appropriate representations for APFS, RAID,
LVM and other supported storage arrangements.

Never count a storage pool and its member disks twice in a total.

============================================================
8. THERMAL MONITORING
============================================================

Create a dedicated temperature dashboard.

Its purpose is to help identify cooling problems and temperature
imbalances across the entire network.

Include:

- Hottest components.
- Temperature warnings.
- CPU temperature comparison.
- GPU temperature comparison.
- Motherboard temperature comparison.
- All physical disk temperatures.
- Fan speed information.
- Temperature trends.

Create a thermal matrix with machines grouped logically and
components represented by readable cells.

Every cell should include a numerical Celsius value and meaningful
visual status.

Use sensor-specific thresholds for health colouring.

A 70°C CPU and a 70°C mechanical hard disk must not receive the
same visual health classification automatically.

Include a separate relative-temperature mode for comparing similar
components such as hard drives within the same NAS.

Allow sorting disks by temperature, physical bay and machine.

Make temperature outliers obvious.

Provide historical temperature overlays for selected sensors.

============================================================
9. HISTORICAL PERFORMANCE
============================================================

Create an interactive historical charting interface.

Support:

- Last 5 minutes.
- Last 15 minutes.
- Last hour.
- Last 6 hours.
- Last 24 hours.
- Last 7 days.
- Last 30 days.
- Last 90 days.
- Custom time range.

Allow comparison of multiple machines and components.

Provide:

- Synchronised crosshairs.
- Shared time axes.
- Zoom and pan.
- Minimum, maximum and average summaries.
- Threshold reference lines.
- Event markers.
- Missing-data gaps.
- Export to CSV.
- Export chart to PNG.

Use units consistently.

Do not connect missing telemetry with misleading continuous lines.

Do not smooth away short-lived temperature spikes.

Provide sensible axis ranges for percentage-based measurements.

Use restrained chart colours and subtle gridlines.

============================================================
10. ALERTS AND EVENTS
============================================================

Create an alert centre with:

- Active critical alerts.
- Active warnings.
- Acknowledged alerts.
- Resolved alerts.
- Suppressed alerts.
- Device connectivity events.
- Hardware changes.

Each alert must clearly identify:

- Machine.
- Component.
- Problem.
- Current reading.
- Trigger threshold.
- Duration.
- First occurrence.
- Last occurrence.
- Severity.
- Acknowledgement status.

Provide:

- Acknowledge.
- Temporarily mute.
- View affected component.
- View historical chart.
- Edit relevant threshold.
- Filter by machine and severity.

Alert presentation should be concise and actionable.

Example:

Nastergal
Bay 07 · ST8000DM004
Disk temperature 52°C
Configured warning threshold 45°C
Above threshold for 14 minutes

Avoid modal interruptions for routine alerts.

Provide a persistent but unobtrusive critical alert indicator
throughout the application.

============================================================
11. FULL-SCREEN MONITORING MODE
============================================================

Create a dedicated monitoring mode intended for a secondary display
that remains active throughout the day.

Include:

- Automatic hiding of navigation and unnecessary controls.
- Maximum available screen utilisation.
- Configurable machine ordering.
- Configurable information density.
- Live telemetry.
- Optional clock.
- Connection status.
- Persistent warning and critical indicators.
- Optional automatic rotation between monitoring views.

A user should be able to choose between:

- All machines.
- Thermal overview.
- Storage overview.
- Selected machines.
- Custom monitoring layout.

Provide an obvious way to exit full-screen mode.

Avoid movement and visual distraction when data changes.

Use fixed-width numerical areas to prevent layout shifts.

============================================================
12. DEVICE MANAGEMENT AND SETTINGS
============================================================

Design interfaces for:

- Adding and pairing a computer.
- Displaying operating-system-specific installation instructions.
- Approving pending computers.
- Renaming machines.
- Assigning roles and groups.
- Assigning custom icons.
- Editing physical disk labels and bay numbers.
- Configuring temperature thresholds.
- Configuring storage thresholds.
- Configuring sampling intervals.
- Managing notifications.
- Managing data retention.
- Managing dashboard preferences.
- Viewing agent capabilities.
- Diagnosing missing dependencies.
- Revoking agent credentials.

Create a polished first-run experience that guides a user from an
empty installation to monitoring their first computer.

============================================================
13. STATES AND DATA INTEGRITY
============================================================

Design explicit visual states for:

- Online.
- Stale.
- Offline.
- Sleeping.
- Maintenance.
- Pending pairing.
- Healthy.
- Warning.
- Critical.
- Unsupported sensor.
- Missing permissions.
- Missing dependency.
- Collection error.
- Server disconnected.
- Loading.
- Empty state.

Connectivity, hardware health and measurement availability are
separate concepts.

An offline computer must retain its last known readings, visually
muted and clearly timestamped.

Unsupported sensors must display an em dash or descriptive status.

A valid zero value must remain distinguishable from missing data.

When the dashboard loses its connection to the server, display a
persistent connection warning and freeze the last known values
until the connection is restored.

Never suggest that frozen data is live.

============================================================
14. INTERACTION DESIGN
============================================================

Implement:

- Fast transitions between views.
- Hover and keyboard-focus details.
- Keyboard navigation.
- Accessible tooltips.
- Contextual menus.
- Expandable rows.
- Copy-to-clipboard actions.
- Persistent filters and layout preferences.
- Deep linking to machines, disks and individual sensors.
- Responsive, non-blocking updates.

Use subtle transitions of approximately 120–200ms.

Avoid:

- Animated number counting on each telemetry update.
- Pulsating healthy indicators.
- Constantly moving decorative elements.
- Charts redrawing from scratch.
- Layout movement caused by changing values.

Respect reduced-motion preferences.

Provide WCAG 2.2 AA-compatible contrast and interaction patterns.

Never communicate severity through colour alone.

============================================================
15. REALISTIC DESIGN DATA
============================================================

Use the following fictionalised development fixtures to demonstrate
the application.

BLUE
Windows 11 workstation
Intel or AMD desktop CPU
Discrete GPU
32 GB RAM
Two storage devices

Aquaron
Linux AI development workstation
Intel Core i5-7500
Intel Arc Pro B60
32 GB RAM
Multiple storage devices

Nastergal
Linux NAS
ASRock Z97 Extreme6
Ten to eleven mechanical disks
mergerFS storage pool
One disk operating noticeably hotter than the others

Phantom
Linux HTPC and web server
Intel Core i5-4570
NVIDIA GT 730
16 GB RAM
128 GB SSD and 3 TB HDD

Spaceship
Windows 11 streaming workstation
Discrete GPU
Active video encoding
High network upload activity

MacBook Pro Intel
macOS
Intel CPU
Battery powered
Currently offline

MacBook Pro M4
macOS
Apple Silicon M4
Unified memory
Connected to external power

Use realistic, internally consistent measurements.

Include a mixture of healthy, warning, critical, unavailable and
offline states to demonstrate the design system.

Keep all demonstration data isolated from production API data.

============================================================
16. FRONTEND IMPLEMENTATION
============================================================

Implement the design using:

- Vue 3 Composition API.
- TypeScript strict mode.
- Vite.
- Pinia where appropriate.
- Vue Router.
- Semantic HTML.
- Custom SCSS.
- CSS custom properties.
- Apache ECharts or equivalent.

Do not use Tailwind or Bootstrap.

Create reusable components including:

- ApplicationShell
- NavigationRail
- StatusSummary
- MachineCard
- MachineTable
- MetricValue
- TemperatureValue
- UtilisationBar
- Sparkline
- StatusIndicator
- SensorTable
- StorageBar
- DiskBay
- DriveRack
- ThermalMatrix
- HistoryChart
- AlertRow
- DeviceSelector
- TimeRangeSelector
- EmptyState
- ConnectionBanner

Create a strongly typed data adapter layer between the UI and the
server API.

Consume the shared telemetry schema supplied by the backend project.

Where the backend is unfinished, use a replaceable fixture provider
that implements the same interfaces.

Do not hard-code telemetry into Vue components.

Optimise rendering so that incoming telemetry updates only affect
the relevant components.

Ensure charts are properly disposed of when unmounted.

Avoid unnecessary dependencies and oversized JavaScript bundles.

============================================================
17. DELIVERABLES
============================================================

Produce:

- A complete visual design system.
- Design tokens and colour definitions.
- Typography and spacing specifications.
- Responsive layouts.
- Reusable frontend components.
- Working navigation.
- Interactive dashboard views.
- Realistic demonstration mode.
- Full-screen monitoring mode.
- API integration layer.
- Accessibility implementation.
- Production-ready frontend source code.
- Build instructions.
- Component documentation.

Before completion, render and visually inspect the application at
the target desktop resolutions and mobile widths.

Verify that:

- Seven machines can be meaningfully monitored at 1920×1080.
- A NAS containing eleven disks remains readable.
- A critical temperature is immediately noticeable.
- An offline computer is unmistakably offline.
- Missing sensor readings cannot be confused with zero.
- Technical values remain aligned during live updates.
- No unnecessary horizontal scrolling occurs.
- The application looks coherent with one machine or thirty.

The final result should feel like a purpose-built professional
hardware monitoring console that an enthusiast would genuinely
want to keep permanently visible.