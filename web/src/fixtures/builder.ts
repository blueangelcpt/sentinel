import type {
  Availability, Capability, ComponentKind, CpuInfo, Disk, DiskKind, GpuInfo, LimitClass, Machine,
  MemoryInfo, Quantity, SmartAttribute, Volume,
} from '@/telemetry/schema'
import { constant, seedOf, type Signal } from './signal'

export const GB = 1e9, TB = 1e12, MiB = 1024 ** 2, GiB = 1024 ** 3

export interface FixtureMachine { machine: Machine; signals: Map<string, Signal> }

export interface Gap { state: Exclude<Availability, 'ok'>; detail: string }
export const gap = (state: Gap['state'], detail: string): Gap => ({ state, detail })
const isGap = (s: Signal | Gap | number): s is Gap => typeof s === 'object'

type MachineSeed = Omit<Machine, 'sensors' | 'disks' | 'volumes' | 'health' | 'bayLayout' | 'gpus' | 'capabilities'> & {
  capabilities?: Capability[]
}

export class Builder {
  readonly signals = new Map<string, Signal>()
  readonly machine: Machine
  constructor(seed: MachineSeed) {
    this.machine = { capabilities: [], ...seed, health: 'healthy', sensors: {}, disks: [], volumes: [], bayLayout: [], gpus: [] }
  }

  add(key: string, label: string, component: ComponentKind, quantity: Quantity, source: string,
    signal: Signal | Gap | number, limitClass?: LimitClass) {
    const g = isGap(signal) ? signal : null
    this.machine.sensors[key] = {
      key, label, component, quantity, source,
      ...(limitClass ? { limitClass } : {}),
      availability: g ? g.state : 'ok',
      ...(g ? { detail: g.detail } : {}),
      value: null, at: null, min: null, max: null, avg: null,
    }
    if (!isGap(signal)) this.signals.set(key, typeof signal === 'number' ? constant(signal) : signal)
    return this
  }

  cores(source: string, util: (i: number) => Signal, tempOf: ((i: number) => Signal) | Gap) {
    for (const c of this.machine.cpu.cores) {
      const n = c.kind === 'efficiency' ? `E-core ${c.id}` : c.kind === 'performance' ? `P-core ${c.id}` : `Core ${c.id}`
      this.add(`core.${c.id}.util`, `${n} load`, 'processor', 'percent', 'os', util(c.id))
      this.add(`core.${c.id}.temp`, `${n} temperature`, 'processor', 'temperature', source,
        typeof tempOf === 'function' ? tempOf(c.id) : tempOf, 'cpu')
    }
    return this
  }

  gpu(info: Omit<GpuInfo, 'index' | 'id'>, source: string, s: Partial<Record<
    'util' | 'temp' | 'hotspot' | 'memtemp' | 'vram' | 'clock' | 'memclock' | 'power' | 'fan' | 'compute' | 'enc' | 'dec', Signal | Gap | number>>) {
    const index = this.machine.gpus.length
    const id = `gpu.${index}`
    this.machine.gpus.push({ ...info, index, id })
    const none = gap('unsupported', `${info.short} does not report this`)
    const p = (k: keyof typeof s, label: string, q: Quantity, lc?: LimitClass) =>
      this.add(`${id}.${k}`, `${info.short} ${label}`, 'graphics', q, source, s[k] ?? none, lc)
    p('util', 'load', 'percent'); p('temp', 'core temperature', 'temperature', 'gpu')
    p('hotspot', 'hotspot', 'temperature', 'gpu-hotspot'); p('memtemp', 'memory temperature', 'temperature', 'gpu-memory')
    p('vram', 'VRAM used', 'memory'); p('clock', 'core clock', 'frequency'); p('memclock', 'memory clock', 'frequency')
    p('power', 'power', 'power'); p('fan', 'fan', 'rpm')
    p('compute', 'compute', 'percent'); p('enc', 'video encode', 'percent'); p('dec', 'video decode', 'percent')
    return this
  }

  disk(d: Pick<Disk, 'id' | 'bay' | 'label' | 'device' | 'vendor' | 'model' | 'serial' | 'firmware' | 'capacityBytes'> & {
    kind: DiskKind; hours: number | null; smart?: Disk['smart']; smartDetail?: string; attributes?: SmartAttribute[]; attributable?: boolean
  }, s: { temp: Signal | Gap; read: Signal; write: Signal; used?: Signal }) {
    const { hours, attributable, smart, attributes, ...rest } = d
    const src = d.kind === 'nvme' ? 'nvme smart-log' : 'smartctl'
    this.machine.disks.push({
      ...rest,
      interface: d.kind === 'nvme' ? 'PCIe 3.0 ×4, NVMe 1.3' : 'SATA 6 Gb/s',
      usageAttributable: attributable ?? true,
      smart: smart ?? 'passed',
      powerOnHours: hours,
      attributes: attributes ?? defaultAttributes(d.kind, hours ?? 0, d.serial),
    })
    const k = `disk.${d.id}`
    const name = d.bay === null ? d.label : `Bay ${String(d.bay).padStart(2, '0')}`
    this.add(`${k}.temp`, `${name} temperature`, 'storage', 'temperature', src, s.temp, d.kind)
    this.add(`${k}.read`, `${name} read`, 'storage', 'diskrate', 'os', s.read)
    this.add(`${k}.write`, `${name} write`, 'storage', 'diskrate', 'os', s.write)
    if (s.used) this.add(`${k}.used`, `${name} used`, 'storage', 'capacity', 'os', s.used)
    return this
  }

  volume(v: Volume, used: (t: number) => number) {
    this.machine.volumes.push(v)
    const cls: LimitClass = v.kind === 'pool' ? 'pool' : 'volume'
    this.add(`vol.${v.id}.used`, `${v.label} used`, 'storage', 'capacity', 'os', used)
    this.add(`vol.${v.id}.pct`, `${v.label} fill`, 'storage', 'percent', 'os', (t) => (used(t) / v.totalBytes) * 100, cls)
    return this
  }

  bays(count: number, columns: number) {
    this.machine.bays = { count, columns }
    this.machine.bayLayout = Array.from({ length: count }, (_, i) => this.machine.disks.find((d) => d.bay === i + 1)?.id ?? null)
    return this
  }

  done(): FixtureMachine { return { machine: this.machine, signals: this.signals } }
}

export const attr = (id: number, name: string, value: number | null, worst: number | null, threshold: number | null,
  raw: string | number, state: SmartAttribute['state'] = 'ok', history?: SmartAttribute['history']): SmartAttribute =>
  ({ id, name, value, worst, threshold, raw: String(raw), state, ...(history ? { history } : {}) })

export function defaultAttributes(kind: DiskKind, hours: number, serial: string): SmartAttribute[] {
  const n = Math.abs(seedOf(serial))
  if (kind === 'nvme') return [
    attr(1, 'Critical warning', null, null, null, 0), attr(3, 'Available spare', 100, null, 10, '100 %'),
    attr(5, 'Percentage used', null, null, null, `${n % 9 + 2} %`), attr(6, 'Data units written', null, null, null, `${(n % 60) + 18} TB`),
    attr(12, 'Unsafe shutdowns', null, null, null, n % 40), attr(14, 'Media and data integrity errors', null, null, null, 0),
  ]
  if (kind === 'ssd') return [
    attr(5, 'Reallocated sectors', 100, 100, 10, 0), attr(9, 'Power-on hours', 95, 95, 0, hours),
    attr(12, 'Power cycles', 99, 99, 0, n % 900 + 60), attr(177, 'Wear levelling count', 90 - (n % 12), 90 - (n % 12), 0, n % 120 + 40),
    attr(181, 'Program failures', 100, 100, 10, 0), attr(187, 'Uncorrectable errors', 100, 100, 0, 0),
    attr(199, 'CRC errors', 100, 100, 0, 0), attr(241, 'Total LBAs written', 99, 99, 0, `${(n % 40) + 9} TB`),
  ]
  return [
    attr(1, 'Raw read error rate', 118, 99, 6, 0), attr(3, 'Spin-up time', 93, 92, 0, 0),
    attr(4, 'Start/stop count', 99, 99, 20, n % 700 + 80), attr(5, 'Reallocated sectors', 100, 100, 10, 0),
    attr(7, 'Seek error rate', 87, 60, 45, 0), attr(9, 'Power-on hours', 100 - Math.round(hours / 900), 100 - Math.round(hours / 900), 0, hours),
    attr(10, 'Spin retry count', 100, 100, 97, 0), attr(12, 'Power cycles', 99, 99, 20, n % 200 + 40),
    attr(187, 'Reported uncorrectable', 100, 100, 0, 0), attr(188, 'Command timeouts', 100, 100, 0, 0),
    attr(197, 'Pending sectors', 100, 100, 0, 0), attr(198, 'Offline uncorrectable', 100, 100, 0, 0),
    attr(199, 'CRC errors', 200, 200, 0, 0),
  ]
}

export const cores = (n: number, kind: CpuInfo['cores'][number]['kind'] = 'standard', from = 0) =>
  Array.from({ length: n }, (_, i) => ({ id: from + i, kind }))

export const ram = (total: number, type: string, modules: number, part: string, speed: number, slots = 4, swap = 8): MemoryInfo => ({
  totalBytes: total * GiB, unified: false, type, swapBytes: swap * GiB,
  modules: Array.from({ length: slots }, (_, i) => {
    const filled = modules === slots || (modules === 2 && slots === 4 ? i % 2 === 1 : i < modules)
    return { slot: `DIMM ${'AB'[Math.floor(i / (slots / 2))]}${(i % (slots / 2)) + 1}`,
      bytes: filled ? (total / modules) * GiB : null, speed: filled ? speed : null, part: filled ? part : null }
  }),
})
