# Components

All in `src/components/`. Each reads live values from a `Machine` object plus a sensor key, so a frame re-renders only the values that changed.

## Shell

| Component | Purpose |
| --- | --- |
| `BrandMark` | `mark` or `horizontal` artwork |
| `BrandIcon` | Logo of a processor, graphics, disk or system maker, always beside its name. `lib/brands.ts` finds the brand; the slot is shown when there is no logo |
| `ApplicationShell` | Navigation, top bar, connection banner, content slot, shortcuts `[` and `m` |
| `NavigationRail` | Expanded, icon-only, and bottom bar on phones. Shows the alert count |
| `TopBar` | Title, machine filter, search, critical count, link state, display options |
| `SearchPalette` | `/` or Ctrl K. Finds machines, disks by serial or bay, and sensors |
| `DeviceSelector` | Filters every screen to a group or a machine |
| `ConnectionBanner` | Appears when the server link is lost |

## Readings

| Component | Key props | Notes |
| --- | --- | --- |
| `MetricValue` | `machine`, `k`, `ch` | One sensor. `ch` reserves width. Shows a reason when there is no value |
| `TemperatureValue` | `machine`, `k`, `scale` | Adds the headroom scale |
| `UtilisationBar` | `pct`, `severity`, `mark` | `null` draws a broken track |
| `StorageBar` | `machine`, `volume` | Fill, used, free |
| `Sparkline` | `points`, `max` | Fixed 0 to 100 scale, gaps preserved |
| `StatusIndicator` | `connectivity` or `health` | Shape and text for every state |
| `SeverityGlyph` | `severity` | Triangle or octagon |

## Machines and disks

| Component | Purpose |
| --- | --- |
| `StatusSummary` | Fleet counts, extremes and pinned sensors |
| `MachineCard` | `density`, `wide`. NAS machines gain a disk matrix |
| `MachineTable` | Comparison table on `DataTable` |
| `DataTable` | Sort, resize, reorder, hide, group, expand. Layout saved per `id`. Cells are slots named after column keys |
| `DiskTable` | Physical disk inventory |
| `DiskBay` | `mini`, `heat` or `full` |
| `DriveRack` | Bays as they sit in the case. `editable` allows drag or select-two swapping |
| `PoolPanel` | Pool capacity beside physical capacity, with members |
| `CoreGrid` | Per-core load and temperature |
| `SensorTable` | Every sensor, with pinning |

## Analysis and alerts

| Component | Purpose |
| --- | --- |
| `HistoryChart` | One unit per chart. Charts sharing `group` share a crosshair. Emits `zoom`. Exports CSV and PNG |
| `TimeRangeSelector` | Presets, custom range, pan and zoom |
| `ThermalMatrix` | `limits` or `relative` shading |
| `FleetTrends` | Fills spare height on tall displays |
| `AlertRow` | `line` or `full` |
| `EventList`, `EmptyState`, `CapabilityList`, `PairingFlow`, `MenuButton` | As named |

## Two rules worth knowing

- **Hottest disk means most concerning.** Disks past the default warning limit for their type rank above cooler-running types, so a 52 °C mechanical disk outranks a 55 °C NVMe drive.
- **Capacity is counted once.** `topVolumes()` in `src/lib/derive.ts` leaves out pool members and parity. Use it for every total.
