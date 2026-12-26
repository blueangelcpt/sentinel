import { DEFAULT_LIMITS, isBreached } from '@/lib/limits'
import type {
  Alert, FleetEvent, FleetSnapshot, HistoryQuery, HistoryResult, Limits, LimitTable, Machine, Os,
  PendingMachine, Quantity, Sensor, ServerSettings, Severity, TelemetryFrame,
} from '@/telemetry/schema'
import type { DemoControls, PairingTicket, ProviderHandlers, TelemetryProvider } from '@/telemetry/provider'
import { buildFleet, generic } from './fleet'
import type { FixtureMachine } from './builder'
import { DAY, H, M } from './signal'

const quantise = (q: Quantity, v: number) => {
  if (q === 'temperature') return Math.round(v * 10) / 10
  if (q === 'percent') return Math.round(v)
  if (q === 'rpm' || q === 'count' || q === 'power') return Math.round(v)
  if (q === 'frequency') return Math.round(v / 1e7) * 1e7
  if (q === 'netrate' || q === 'diskrate') return Math.round(v / 1e4) * 1e4
  return Math.round(v / 1e7) * 1e7
}
const clone = <T>(v: T): T => structuredClone(v)

export class FixtureProvider implements TelemetryProvider {
  readonly kind = 'fixture' as const
  private t0 = Date.now()
  private fleet: FixtureMachine[] = []
  private h: ProviderHandlers | null = null
  private alerts: Alert[] = []
  private events: FleetEvent[] = []
  private pending: PendingMachine[] = []
  private limits: LimitTable = clone(DEFAULT_LIMITS)
  private overrides: Record<string, Limits> = {}
  private connected = true
  private timer = 0
  private pairTimer = 0
  private clearCount = new Map<string, number>()
  private server: ServerSettings = {
    version: '0.9.4', sampleSeconds: 2, smartMinutes: 30, retention: { rawDays: 7, minuteDays: 30, hourDays: 365 },
    notifications: [
      { channel: 'ntfy', enabled: true, target: 'http://192.168.1.10:8080/sentinel', minSeverity: 'critical' },
      { channel: 'email', enabled: false, target: '', minSeverity: 'critical' },
      { channel: 'webhook', enabled: false, target: '', minSeverity: 'warning' },
    ],
  }

  constructor() { this.reset(7) }

  private reset(size: 0 | 1 | 7 | 30) {
    this.t0 = Date.now()
    this.fleet = buildFleet(this.t0, size)
    this.alerts = []; this.events = []; this.pending = []; this.clearCount.clear()
    for (const f of this.fleet) this.prime(f)
    if (size >= 7) this.seedHistory()
    this.evaluate(this.t0, true)
  }

  private prime({ machine: m, signals }: FixtureMachine) {
    const at = m.lastSeenAt ?? this.t0
    for (const s of Object.values(m.sensors)) {
      const f = signals.get(s.key)
      if (!f) continue
      const v = f(at)
      s.value = v === null ? null : quantise(s.quantity, v)
      s.at = at
      let sum = 0, n = 0, lo = Infinity, hi = -Infinity
      for (let i = 0; i <= 96; i++) {
        const x = f(at - (i * DAY) / 96)
        if (x === null) continue
        sum += x; n++; lo = Math.min(lo, x); hi = Math.max(hi, x)
      }
      if (n) { s.min = quantise(s.quantity, lo); s.max = quantise(s.quantity, hi); s.avg = quantise(s.quantity, sum / n) }
    }
  }

  private seedHistory() {
    const t = this.t0
    const ev = (ago: number, machineId: string | null, kind: FleetEvent['kind'], text: string, severity?: FleetEvent['severity']) =>
      this.events.push({ id: `e${this.events.length}`, at: t - ago, machineId, kind, text, ...(severity ? { severity } : {}) })
    ev(26 * M, 'spaceship', 'hardware', 'CPU fan stopped, 1480 to 0 rpm', 'critical')
    ev(17 * M, 'nastergal', 'hardware', 'Drive cage fan 2 slowed, 920 to 440 rpm')
    ev(2.9 * H, 'nastergal', 'connectivity', 'Disk readings resumed after 30 min without data')
    ev(3.4 * H, 'nastergal', 'connectivity', 'Disk readings stopped, smartctl timed out')
    ev(8.6 * H, 'spaceship', 'connectivity', 'Came online')
    ev(21 * H, 'blue', 'alert', 'GPU hotspot back below 95 °C after 6 min', 'resolved')
    ev(1.9 * DAY, 'nastergal', 'hardware', 'Bay 10 reallocated sectors rose from 16 to 24', 'warning')
    ev(2.17 * DAY, 'macbook-pro-intel', 'connectivity', 'Went offline')
    ev(4.3 * DAY, 'blue', 'connectivity', 'Restarted')
    ev(5.1 * DAY, 'nastergal', 'hardware', 'Bay 10 pending sectors rose from 0 to 8', 'warning')
    ev(12.7 * DAY, 'aquaron', 'hardware', 'New graphics adapter: Intel Arc Pro B60')
    ev(12.7 * DAY, 'aquaron', 'connectivity', 'Restarted')
    ev(20 * DAY, null, 'system', 'Sentinel server updated to 0.9.4')

    this.alerts.push(
      { id: 'smart-bay10', machineId: 'nastergal', severity: 'warning', state: 'active', component: 'storage', subject: 'Bay 10, WD40EFRX', problem: 'Reallocated sectors rising', diskId: 'bay10', reading: 24, quantity: 'count', threshold: 0, direction: 'above', firstAt: t - 40 * DAY, lastAt: t, note: 'Rose from 8 to 24 in 18 days. Plan a replacement.' },
      { id: 'old-blue-hot', machineId: 'blue', severity: 'warning', state: 'resolved', component: 'graphics', subject: 'RTX 3070', problem: 'GPU hotspot', sensorKey: 'gpu.0.hotspot', reading: 97, quantity: 'temperature', threshold: 95, limitClass: 'gpu-hotspot', direction: 'above', firstAt: t - 21.1 * H, lastAt: t - 21 * H },
      { id: 'old-aq-disk', machineId: 'aquaron', severity: 'critical', state: 'resolved', component: 'storage', subject: 'System', problem: 'Volume nearly full', sensorKey: 'vol.root.pct', reading: 96, quantity: 'percent', threshold: 95, limitClass: 'volume', direction: 'above', firstAt: t - 9.2 * DAY, lastAt: t - 9 * DAY },
      { id: 'mac-offline', machineId: 'macbook-pro-intel', severity: 'warning', state: 'suppressed', component: 'network', subject: 'Agent', problem: 'Offline', reading: null, quantity: 'count', threshold: null, direction: 'above', firstAt: t - 2.17 * DAY, lastAt: t, note: 'Laptops do not alert when offline.' },
    )
  }

  private limitFor(m: Machine, s: Sensor): Limits | null {
    return this.overrides[`${m.id}/${s.key}`] ?? (s.limitClass ? this.limits[s.limitClass] : null)
  }

  private describe(m: Machine, s: Sensor): Pick<Alert, 'subject' | 'problem' | 'diskId'> {
    const disk = /^disk\.([^.]+)\./.exec(s.key)?.[1]
    if (disk) {
      const d = m.disks.find((x) => x.id === disk)!
      return { subject: `${d.bay === null ? d.label : `Bay ${String(d.bay).padStart(2, '0')}`}, ${d.model}`, problem: 'Disk temperature', diskId: disk }
    }
    const vol = /^vol\.([^.]+)\./.exec(s.key)?.[1]
    if (vol) {
      const v = m.volumes.find((x) => x.id === vol)!
      return { subject: v.kind === 'pool' ? `Pool ${v.label}` : `${v.label}, ${v.mount}`, problem: v.kind === 'pool' ? 'Pool filling up' : 'Volume nearly full' }
    }
    if (s.key === 'fan.cpu') return { subject: 'CPU fan', problem: s.value === 0 ? 'Fan stopped' : 'Fan too slow' }
    if (s.component === 'processor') return { subject: m.cpu.short, problem: s.key === 'cpu.temp' ? 'CPU package temperature' : s.label }
    return { subject: s.label, problem: 'Temperature' }
  }

  /** Raises, escalates and clears threshold alerts, with hysteresis. */
  private evaluate(now: number, initial = false) {
    let changed = false
    for (const { machine: m, signals } of this.fleet) {
      if (m.connectivity !== 'online') continue
      for (const s of Object.values(m.sensors)) {
        // One alert per problem: the package speaks for its cores, the pool for its members.
        if (s.value === null || !s.limitClass || s.key.startsWith('core.')) continue
        const vol = /^vol\.([^.]+)\./.exec(s.key)?.[1]
        if (vol) { const v = m.volumes.find((x) => x.id === vol); if (v?.poolId || v?.note?.startsWith('SnapRAID')) continue }
        const l = this.limitFor(m, s)
        if (!l) continue
        const id = `${m.id}/${s.key}`
        const open = this.alerts.find((a) => a.id === id && a.state !== 'resolved')
        const slack = open ? (s.quantity === 'temperature' ? 1.5 : 1) * (l.direction === 'above' ? -1 : 1) : 0
        const level = (limit: number) => isBreached(s.value!, limit + slack, l.direction)
        const sev: Severity | null = level(l.crit) && (!open || open.severity === 'critical' || isBreached(s.value, l.crit, l.direction)) ? 'critical' : level(l.warn) ? 'warning' : null
        if (sev) {
          this.clearCount.delete(id)
          const threshold = sev === 'critical' ? l.crit : l.warn
          if (!open) {
            let first = now
            if (initial) {
              const f = signals.get(s.key)!
              const max = s.quantity === 'percent' ? 90 * DAY : DAY, step = s.quantity === 'percent' ? H * 6 : 20_000
              while (now - first < max) { const v = f(first - step); if (v === null || !isBreached(v, threshold, l.direction)) break; first -= step }
            }
            const acked = initial && id === 'nastergal/vol.media.pct'
            this.alerts = this.alerts.filter((a) => a.id !== id)
            this.alerts.push({ id, machineId: m.id, severity: sev, state: acked ? 'acknowledged' : 'active', component: s.component, ...this.describe(m, s), sensorKey: s.key, reading: s.value, quantity: s.quantity, threshold, limitClass: s.limitClass, direction: l.direction, firstAt: first, lastAt: now, ...(acked ? { acknowledgedAt: now - 3 * DAY } : {}) })
            if (!initial) this.emit({ at: now, machineId: m.id, kind: 'alert', severity: sev, text: `${this.describe(m, s).problem}: ${this.describe(m, s).subject}` })
            changed = true
          } else {
            open.lastAt = now
            if (open.severity !== sev || open.threshold !== threshold) { open.severity = sev; open.threshold = threshold; changed = true }
          }
        } else if (open) {
          const n = (this.clearCount.get(id) ?? 0) + 1
          this.clearCount.set(id, n)
          if (n >= 3) {
            open.state = 'resolved'; open.lastAt = now; changed = true; this.clearCount.delete(id)
            this.emit({ at: now, machineId: m.id, kind: 'alert', severity: 'resolved', text: `${open.problem} back within limits: ${open.subject}` })
          }
        }
      }
    }
    for (const a of this.alerts) if (a.mutedUntil && a.mutedUntil <= now && a.state === 'suppressed') { a.state = 'active'; delete a.mutedUntil; changed = true }
    if (changed || initial) {
      for (const { machine: m } of this.fleet) {
        const open = this.alerts.filter((a) => a.machineId === m.id && (a.state === 'active' || a.state === 'acknowledged'))
        const health = m.connectivity === 'offline' || m.connectivity === 'sleeping' ? 'unknown'
          : open.some((a) => a.severity === 'critical') ? 'critical' : open.some((a) => a.severity === 'warning') ? 'warning' : 'healthy'
        if (m.health !== health) { m.health = health; this.h?.machine({ id: m.id, health }) }
      }
      this.h?.alerts(clone(this.alerts))
    }
  }

  private emit(e: Omit<FleetEvent, 'id'>) {
    const event = { ...e, id: `e${this.events.length}-${e.at}` }
    this.events.unshift(event)
    this.h?.event(event)
  }

  async load(): Promise<FleetSnapshot> {
    return clone({
      at: Date.now(), machines: this.fleet.map((f) => f.machine), alerts: this.alerts,
      events: [...this.events].sort((a, b) => b.at - a.at), pending: this.pending, limits: this.limits, limitOverrides: this.overrides, server: this.server,
    })
  }

  subscribe(h: ProviderHandlers) {
    this.h = h
    h.link(this.connected ? 'live' : 'lost')
    this.schedule()
    return () => { clearInterval(this.timer); this.h = null }
  }

  private schedule() {
    clearInterval(this.timer)
    this.timer = window.setInterval(() => this.tick(), this.server.sampleSeconds * 1000)
  }

  private tick() {
    if (!this.connected || !this.h) return
    const now = Date.now()
    const frame: TelemetryFrame = { at: now, machines: [] }
    for (const { machine: m, signals } of this.fleet) {
      if (m.connectivity !== 'online' && m.connectivity !== 'maintenance') continue
      const values: Record<string, number | null> = {}
      for (const [k, f] of signals) {
        const s = m.sensors[k]!
        const raw = f(now)
        const v = raw === null ? null : quantise(s.quantity, raw)
        if (v !== s.value) { values[k] = v; s.value = v }
        s.at = now
      }
      m.lastSeenAt = now
      frame.machines.push({ id: m.id, values })
    }
    this.h.frame(frame)
    this.evaluate(now)
  }

  async history(q: HistoryQuery): Promise<HistoryResult> {
    const step = (q.to - q.from) / q.buckets
    const times = Array.from({ length: q.buckets }, (_, i) => Math.round(q.from + (i + 0.5) * step))
    const series: HistoryResult['series'] = {}
    const now = Date.now()
    // Sub-sample each bucket so short spikes survive in min and max.
    const sub = Math.min(12, Math.max(1, Math.round(step / 2000)))
    for (const key of q.keys) {
      const [id, ...rest] = key.split('/')
      const f = this.fleet.find((x) => x.machine.id === id)?.signals.get(rest.join('/'))
      const min: (number | null)[] = [], avg: (number | null)[] = [], max: (number | null)[] = []
      for (let i = 0; i < q.buckets; i++) {
        let lo = Infinity, hi = -Infinity, sum = 0, n = 0
        for (let j = 0; f && j < sub; j++) {
          const t = q.from + (i + (j + 0.5) / sub) * step
          const v = t > now ? null : f(t)
          if (v === null) continue
          lo = Math.min(lo, v); hi = Math.max(hi, v); sum += v; n++
        }
        min.push(n ? lo : null); max.push(n ? hi : null); avg.push(n ? sum / n : null)
      }
      series[key] = { min, avg, max }
    }
    return { times, series }
  }

  async acknowledge(id: string, on: boolean) {
    const a = this.alerts.find((x) => x.id === id)
    if (!a) return
    a.state = on ? 'acknowledged' : 'active'
    if (on) a.acknowledgedAt = Date.now(); else delete a.acknowledgedAt
    this.h?.alerts(clone(this.alerts))
  }
  async mute(id: string, until: number | null) {
    const a = this.alerts.find((x) => x.id === id)
    if (!a) return
    a.state = until ? 'suppressed' : 'active'
    if (until) a.mutedUntil = until; else delete a.mutedUntil
    this.h?.alerts(clone(this.alerts))
    this.evaluate(Date.now(), false)
  }
  async setLimits(cls: Parameters<TelemetryProvider['setLimits']>[0], l: Limits) { this.limits[cls] = { ...l }; this.evaluate(Date.now()) }
  async setLimitOverride(id: string, l: Limits | null) { if (l) this.overrides[id] = { ...l }; else delete this.overrides[id]; this.evaluate(Date.now()) }

  private find(id: string) { return this.fleet.find((f) => f.machine.id === id)?.machine }
  async updateMachine(id: string, patch: Parameters<TelemetryProvider['updateMachine']>[1]) {
    const m = this.find(id); if (!m) return
    Object.assign(m, clone(patch)); this.h?.machine({ id, ...clone(patch) })
  }
  async updateDisk(machineId: string, diskId: string, patch: Parameters<TelemetryProvider['updateDisk']>[2]) {
    const m = this.find(machineId); const d = m?.disks.find((x) => x.id === diskId); if (!m || !d) return
    Object.assign(d, patch); this.h?.machine({ id: machineId, disks: clone(m.disks) })
  }
  async updateServer(patch: Partial<ServerSettings>) { Object.assign(this.server, clone(patch)); if (patch.sampleSeconds) this.schedule() }

  async startPairing(os: Os): Promise<PairingTicket> {
    const code = 'K7QF-29MX', host = '192.168.1.10:8420'
    clearTimeout(this.pairTimer)
    this.pairTimer = window.setTimeout(() => {
      if (this.pending.length || !this.connected) return
      const n = { windows: 'Studio PC', linux: 'Homelab', macos: 'Mac mini' }[os]
      this.pending = [{ id: `p-${Date.now()}`, name: n, os, osVersion: { windows: 'Windows 11 Pro 24H2', linux: 'Debian 12.8', macos: 'macOS 15.1 Sequoia' }[os], ip: '192.168.1.57', fingerprint: '9C:41:E8:07:B2:5D', requestedAt: Date.now() }]
      this.h?.pending(clone(this.pending))
    }, 5000)
    const steps: Record<Os, PairingTicket['steps']> = {
      windows: [{ title: 'Open PowerShell as administrator' }, { title: 'Install the agent', command: `irm http://${host}/install.ps1 | iex` }, { title: 'Pair it with this server', command: `sentinel-agent pair ${host} ${code}`, note: 'Installs a service that starts with Windows.' }],
      linux: [{ title: 'Install the agent', command: `curl -fsSL http://${host}/install.sh | sudo sh` }, { title: 'Optional: board, fan and SMART readings', command: 'sudo apt install lm-sensors smartmontools' }, { title: 'Pair it with this server', command: `sudo sentinel-agent pair ${host} ${code}`, note: 'Runs as a systemd service under its own user.' }],
      macos: [{ title: 'Install the agent', command: `curl -fsSL http://${host}/install.sh | sudo sh` }, { title: 'Allow temperature readings', command: 'sudo sentinel-agent helper install', note: 'macOS asks you to approve the helper in System Settings.' }, { title: 'Pair it with this server', command: `sentinel-agent pair ${host} ${code}` }],
    }
    return { code, expiresAt: Date.now() + 10 * M, steps: steps[os] }
  }
  async decide(id: string, approve: boolean) {
    const p = this.pending.find((x) => x.id === id); if (!p) return
    this.pending = this.pending.filter((x) => x.id !== id)
    this.h?.pending(clone(this.pending))
    if (!approve) return
    const f = generic(Date.now(), 57, p.name, 'workstation', p.os, 'Workstations', 'online')
    this.fleet.push(f); this.prime(f)
    this.h?.machineAdded(clone(f.machine))
    this.emit({ at: Date.now(), machineId: f.machine.id, kind: 'connectivity', text: 'Paired and came online' })
  }
  async revoke(id: string) {
    this.fleet = this.fleet.filter((f) => f.machine.id !== id)
    this.alerts = this.alerts.filter((a) => a.machineId !== id)
    this.h?.machineRemoved(id); this.h?.alerts(clone(this.alerts))
  }

  readonly demo: DemoControls = {
    setFleet: (size) => { this.reset(size) },
    setConnected: (on) => { this.connected = on; this.h?.link(on ? 'live' : 'lost'); if (on) this.tick() },
  }
}
