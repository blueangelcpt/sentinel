import { defineStore } from 'pinia'
import { computed, markRaw, ref, shallowRef, type ShallowRef } from 'vue'
import { DEFAULT_LIMITS } from '@/lib/limits'
import { isLive } from '@/lib/derive'
import { SignInNeeded, type LinkState, type Session, type TelemetryProvider } from '@/telemetry/provider'
import type { Alert, FleetEvent, FleetSnapshot, LimitClass, Limits, LimitTable, Machine, PendingMachine, Sensor, ServerSettings } from '@/telemetry/schema'
import { usePrefs } from './prefs'

const SPARK_POINTS = 60
const SPARK_STEP = 10_000

export const useFleet = defineStore('fleet', () => {
  const prefs = usePrefs()
  let provider: TelemetryProvider | null = null
  let unsubscribe: (() => void) | null = null

  const status = ref<'loading' | 'signin' | 'ready' | 'failed'>('loading')
  const failure = ref('')
  const link = ref<LinkState>('connecting')
  const lastFrameAt = ref<number | null>(null)
  const machines = ref<Machine[]>([])
  const alerts = ref<Alert[]>([])
  const events = ref<FleetEvent[]>([])
  const pending = ref<PendingMachine[]>([])
  const limits = ref<LimitTable>(DEFAULT_LIMITS)
  const overrides = ref<Record<string, Limits>>({})
  const server = ref<ServerSettings | null>(null)
  const isDemo = ref(false)
  const session = ref<Session | null>(null)

  const byId = computed(() => new Map(machines.value.map((m) => [m.id, m])))
  const groups = computed(() => [...new Set(machines.value.map((m) => m.group))].sort())
  const ordered = computed(() => {
    const pos = new Map(prefs.machineOrder.map((id, i) => [id, i]))
    return machines.value.map((m, i) => ({ m, k: pos.get(m.id) ?? 1000 + i })).sort((a, b) => a.k - b.k).map((x) => x.m)
  })
  const inScope = (m: Machine) => {
    const s = prefs.scope
    return s === 'all' || (s.startsWith('group:') ? m.group === s.slice(6) : m.id === s.slice(8))
  }
  /** Machines after the top-bar filter. Falls back to all if the filter names something gone. */
  const visible = computed(() => { const v = ordered.value.filter(inScope); return v.length ? v : ordered.value })

  const open = computed(() => alerts.value.filter((a) => a.state === 'active').sort((a, b) => Number(b.severity === 'critical') - Number(a.severity === 'critical') || b.firstAt - a.firstAt))
  const criticals = computed(() => open.value.filter((a) => a.severity === 'critical'))
  const warnings = computed(() => open.value.filter((a) => a.severity === 'warning'))
  const alertsOf = (id: string) => alerts.value.filter((a) => a.machineId === id && (a.state === 'active' || a.state === 'acknowledged'))
    .sort((a, b) => Number(b.severity === 'critical') - Number(a.severity === 'critical') || Number(a.state !== 'active') - Number(b.state !== 'active') || b.firstAt - a.firstAt)

  const limitFor = (machineId: string, s: Sensor | undefined): Limits | null =>
    s ? overrides.value[`${machineId}/${s.key}`] ?? (s.limitClass ? limits.value[s.limitClass] : null) : null

  // Sparkline buffers live outside deep reactivity: each is one shallowRef.
  const sparks = new Map<string, ShallowRef<(number | null)[]>>()
  let queue: string[] = []
  let sparkSlot = 0
  const spark = (machineId: string, key: string) => {
    const id = `${machineId}/${key}`
    let r = sparks.get(id)
    if (!r) {
      r = shallowRef<(number | null)[]>([])
      sparks.set(id, r)
      if (!queue.length) queueMicrotask(flushSparks)
      queue.push(id)
    }
    return r
  }
  async function flushSparks() {
    const keys = queue; queue = []
    if (!provider) return
    // An unreachable machine shows its last ten minutes, not ten empty ones.
    const anchors = new Map<number, string[]>()
    for (const k of keys) {
      const m = byId.value.get(k.split('/')[0]!)
      const to = m && !isLive(m) ? m.lastSeenAt ?? Date.now() : Date.now()
      anchors.set(to, [...(anchors.get(to) ?? []), k])
    }
    for (const [to, ks] of anchors) {
      try {
        const h = await provider.history({ keys: ks, from: to - SPARK_POINTS * SPARK_STEP, to, buckets: SPARK_POINTS })
        for (const k of ks) sparks.get(k)!.value = h.series[k]?.avg ?? []
      } catch { /* sparkline stays empty; the live value is unaffected */ }
    }
  }
  const pushSparks = () => {
    for (const [id, r] of sparks) {
      const i = id.indexOf('/'), m = byId.value.get(id.slice(0, i))
      if (!m || !isLive(m) || !r.value.length) continue
      r.value = [...r.value.slice(1 - SPARK_POINTS), m.sensors[id.slice(i + 1)]?.value ?? null]
    }
  }

  async function start(p: TelemetryProvider) {
    provider = markRaw(p); isDemo.value = p.kind === 'fixture'
    await reload()
  }
  const apply = (s: FleetSnapshot) => {
    machines.value = s.machines; alerts.value = s.alerts; events.value = s.events; pending.value = s.pending
    limits.value = s.limits; overrides.value = s.limitOverrides; server.value = s.server; lastFrameAt.value = s.at
  }
  async function signOut() {
    unsubscribe?.(); unsubscribe = null
    try { await provider?.auth?.logout() } finally { await reload() }
  }
  async function reload() {
    if (!provider) return
    unsubscribe?.(); sparks.clear()
    status.value = 'loading'
    try {
      if (provider.auth) {
        session.value = await provider.auth.session()
        if (!session.value.user) { status.value = 'signin'; return }
      }
      apply(await provider.load())
      status.value = 'ready'
    } catch (e) {
      if (e instanceof SignInNeeded) { status.value = 'signin'; return }
      status.value = 'failed'; failure.value = e instanceof Error ? e.message : String(e)
      return
    }
    unsubscribe = provider.subscribe({
      snapshot: apply,
      signedOut() { unsubscribe?.(); unsubscribe = null; status.value = 'signin'; session.value = { setup: false, user: '' } },
      frame(f) {
        lastFrameAt.value = f.at
        for (const u of f.machines) {
          const m = byId.value.get(u.id)
          if (!m) continue
          m.lastSeenAt = f.at
          for (const k in u.values) {
            const s = m.sensors[k]
            if (!s) continue
            const v = u.values[k]!
            s.value = v; s.at = f.at
            if (v !== null) { if (s.min === null || v < s.min) s.min = v; if (s.max === null || v > s.max) s.max = v }
          }
        }
        const slot = Math.floor(f.at / SPARK_STEP)
        if (slot !== sparkSlot) { sparkSlot = slot; pushSparks() }
      },
      machine(p) { const m = byId.value.get(p.id); if (m) Object.assign(m, p) },
      machineAdded(m) { if (!byId.value.has(m.id)) machines.value.push(m) },
      machineRemoved(id) { machines.value = machines.value.filter((m) => m.id !== id) },
      alerts(a) { alerts.value = a },
      event(e) { events.value.unshift(e); if (events.value.length > 500) events.value.length = 500 },
      pending(p) { pending.value = p },
      link(s) { link.value = s },
    })
  }

  const p = () => { if (!provider) throw new Error('No data provider'); return provider }
  return {
    status, failure, link, lastFrameAt, machines, alerts, events, pending, limits, overrides, server, isDemo, session, signOut,
    byId, groups, ordered, visible, open, criticals, warnings, alertsOf, limitFor, spark, start, reload, provider: p,
    async setLimits(cls: LimitClass, l: Limits) { await p().setLimits(cls, l); limits.value = { ...limits.value, [cls]: l } },
    async setOverride(id: string, l: Limits | null) {
      await p().setLimitOverride(id, l)
      const next = { ...overrides.value }
      if (l) next[id] = l; else delete next[id]
      overrides.value = next
    },
    async saveServer(patch: Partial<ServerSettings>) { await p().updateServer(patch); server.value = { ...server.value!, ...patch } },
  }
})
