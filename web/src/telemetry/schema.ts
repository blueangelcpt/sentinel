/**
 * Telemetry contract between the Sentinel server and this console.
 *
 * Mirrors internal/model and internal/server/state.go. Change both together.
 *
 * Three ideas are kept strictly apart:
 *   Connectivity  can the server reach the agent?
 *   Health        is the hardware within its limits?
 *   Availability  can this particular measurement be taken at all?
 */

export type Millis = number

export type Connectivity = 'online' | 'stale' | 'offline' | 'sleeping' | 'maintenance' | 'pending'
export type Health = 'healthy' | 'warning' | 'critical' | 'unknown'
export type Severity = 'warning' | 'critical'
export type Availability = 'ok' | 'unsupported' | 'no-permission' | 'missing-dependency' | 'error'

export type Os = 'windows' | 'linux' | 'macos'
export type Role = 'workstation' | 'server' | 'nas' | 'laptop' | 'htpc' | 'streaming' | 'ai'

export type ComponentKind =
  | 'processor' | 'graphics' | 'memory' | 'storage' | 'network' | 'board' | 'cooling' | 'power'

export type Quantity =
  | 'temperature' // °C
  | 'percent'     // 0–100
  | 'memory'      // bytes, shown in binary units
  | 'capacity'    // bytes, shown in decimal units
  | 'netrate'     // bytes per second
  | 'diskrate'    // bytes per second
  | 'rpm' | 'power' | 'frequency' | 'count'

/** Sensors of one class share limits. A 70 °C CPU and a 70 °C disk do not. */
export type LimitClass =
  | 'cpu' | 'gpu' | 'gpu-hotspot' | 'gpu-memory' | 'board' | 'vrm'
  | 'hdd' | 'ssd' | 'nvme' | 'volume' | 'pool' | 'cpu-fan'

export interface Limits {
  warn: number
  crit: number
  /** 'below' is used for fans, where low is bad. */
  direction: 'above' | 'below'
}
export type LimitTable = Record<LimitClass, Limits>

export interface Sensor {
  /** Stable within a machine, e.g. `cpu.temp`, `disk.bay07.temp`. */
  key: string
  label: string
  component: ComponentKind
  quantity: Quantity
  /** Where the agent reads it: coretemp, NVML, smartctl… */
  source: string
  limitClass?: LimitClass
  availability: Availability
  /** Human explanation when availability is not 'ok'. */
  detail?: string
  /** null means "no measurement". 0 is a real reading of zero. */
  value: number | null
  at: Millis | null
  min: number | null
  max: number | null
  avg: number | null
}

export interface CpuInfo {
  model: string
  short: string
  sockets: number
  threads: number
  /** null = the agent cannot tell. */
  baseGhz: number | null
  boostGhz: number | null
  tdpWatts: number | null
  throttling: 'none' | 'thermal' | 'power' | 'unknown'
  cores: { id: number; kind: 'performance' | 'efficiency' | 'standard' }[]
}

export interface GpuInfo {
  id: string
  index: number
  model: string
  short: string
  kind: 'discrete' | 'integrated'
  vramBytes: number | null
  driver: string
}

export interface MemoryInfo {
  totalBytes: number
  unified: boolean
  type: string
  swapBytes: number
  modules: { slot: string; bytes: number | null; speed: number | null; part: string | null }[]
}

export type DiskKind = 'hdd' | 'ssd' | 'nvme'

export interface SmartAttribute {
  id: number
  name: string
  value: number | null
  worst: number | null
  threshold: number | null
  raw: string
  /** 'deteriorating' = the raw value has moved the wrong way within retention. */
  state: 'ok' | 'deteriorating' | 'failing'
  /** Set for counts of bad sectors and errors, the only ones watched for a rise. */
  count?: number
  history?: { at: Millis; raw: number }[]
}

export interface Disk {
  id: string
  /** Physical bay, editable by the user. null when the machine has no bays. */
  bay: number | null
  label: string
  /** Kernel name; shown only as secondary technical detail. */
  device: string
  kind: DiskKind
  vendor: string
  model: string
  serial: string
  firmware: string
  interface: string
  capacityBytes: number
  /** false when used space cannot be pinned to this disk (parity, spanned volumes). */
  usageAttributable: boolean
  smart: 'passed' | 'attention' | 'failed' | 'unavailable'
  smartDetail?: string
  powerOnHours: number | null
  attributes: SmartAttribute[]
}

export interface Volume {
  id: string
  label: string
  mount: string
  fs: string
  /** A pool is logical: its bytes already live on its members. Never add both. */
  kind: 'filesystem' | 'pool'
  technology?: 'mergerfs' | 'apfs' | 'raid' | 'lvm'
  totalBytes: number
  diskIds: string[]
  /** Set on filesystems that are members of a pool. */
  poolId?: string
  note?: string
}

export interface Capability { name: string; state: Availability; detail: string; fix?: string }

export interface Machine {
  id: string
  name: string
  role: Role
  icon?: Role
  group: string
  os: Os
  osVersion: string
  ip: string
  board: string
  agentVersion: string
  connectivity: Connectivity
  health: Health
  bootedAt: Millis | null
  lastSeenAt: Millis | null
  cpu: CpuInfo
  gpus: GpuInfo[]
  memory: MemoryInfo
  disks: Disk[]
  volumes: Volume[]
  battery: { state: 'charging' | 'discharging' | 'external' | 'full' } | null
  bays: { count: number; columns: number } | null
  /** Physical slot (0-based) → disk id. */
  bayLayout: (string | null)[]
  capabilities: Capability[]
  sensors: Record<string, Sensor>
}

export type AlertState = 'active' | 'acknowledged' | 'resolved' | 'suppressed'

export interface Alert {
  id: string
  machineId: string
  severity: Severity
  state: AlertState
  component: ComponentKind
  /** e.g. "Bay 07, ST8000DM004" */
  subject: string
  /** e.g. "Disk temperature" */
  problem: string
  sensorKey?: string
  diskId?: string
  reading: number | null
  quantity: Quantity
  threshold: number | null
  limitClass?: LimitClass
  direction: 'above' | 'below'
  firstAt: Millis
  lastAt: Millis
  acknowledgedAt?: Millis
  mutedUntil?: Millis
  note?: string
}

export type EventKind = 'connectivity' | 'hardware' | 'alert' | 'system'
export interface FleetEvent {
  id: string
  at: Millis
  machineId: string | null
  kind: EventKind
  severity?: Severity | 'resolved'
  text: string
}

export interface PendingMachine {
  id: string
  name: string
  os: Os
  osVersion: string
  ip: string
  fingerprint: string
  requestedAt: Millis
}

export interface FleetSnapshot {
  at: Millis
  machines: Machine[]
  alerts: Alert[]
  events: FleetEvent[]
  pending: PendingMachine[]
  limits: LimitTable
  /** Per-sensor overrides, keyed `${machineId}/${sensorKey}`. */
  limitOverrides: Record<string, Limits>
  server: ServerSettings
}

export interface ServerSettings {
  version: string
  sampleSeconds: number
  smartMinutes: number
  retention: { rawDays: number; minuteDays: number; hourDays: number }
  notifications: { channel: 'email' | 'ntfy' | 'webhook'; enabled: boolean; target: string; minSeverity: Severity }[]
}

/** One push from the server. Only changed values are sent. */
export interface TelemetryFrame {
  at: Millis
  machines: { id: string; values: Record<string, number | null> }[]
}

export interface HistoryQuery { keys: string[]; from: Millis; to: Millis; buckets: number }
/** null in a bucket = no telemetry. Charts must leave a gap. */
export interface HistoryResult {
  times: Millis[]
  series: Record<string, { min: (number | null)[]; avg: (number | null)[]; max: (number | null)[] }>
}
