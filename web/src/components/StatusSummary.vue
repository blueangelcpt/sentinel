<script setup lang="ts">
import { computed } from 'vue'
import { ChevronDown, ChevronUp, PinOff } from '@lucide/vue'
import type { Machine, Sensor } from '@/telemetry/schema'
import { activeGpu, diskConcern, fullestVolume, hottestDisk, isLive } from '@/lib/derive'
import { bayName } from '@/lib/format'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import MetricValue from './MetricValue.vue'
import SeverityGlyph from './SeverityGlyph.vue'

const fleet = useFleet(), prefs = usePrefs()
const live = computed(() => fleet.visible.filter(isLive))
const ids = computed(() => new Set(fleet.visible.map((m) => m.id)))
const n = (sev: 'warning' | 'critical') => fleet.open.filter((a) => a.severity === sev && ids.value.has(a.machineId)).length
const online = computed(() => fleet.visible.filter((m) => m.connectivity === 'online').length)
const offline = computed(() => fleet.visible.filter((m) => m.connectivity === 'offline').length)
const other = computed(() => fleet.visible.length - online.value - offline.value)
interface Extreme { m: Machine; key: string; note: string }
function hottest(pick: (m: Machine) => { s: Sensor | undefined; note?: string; rank?: number } | null): Extreme | null {
  let best: (Extreme & { v: number }) | null = null
  for (const m of live.value) { const p = pick(m); const v = p?.rank ?? p?.s?.value; if (p?.s && v != null && (!best || v > best.v)) best = { m, key: p.s.key, note: p.note ?? '', v } }
  return best
}
const extremes = computed(() => [
  { label: 'Hottest CPU', x: hottest((m) => ({ s: m.sensors['cpu.temp'] })) },
  { label: 'Hottest GPU', x: hottest((m) => { const g = activeGpu(m); return g ? { s: m.sensors[`${g.id}.temp`] } : null }) },
  { label: 'Hottest disk', x: hottest((m) => { const h = hottestDisk(m); return h ? { s: h.sensor, rank: diskConcern(h.disk.kind, h.sensor.value!), note: h.disk.bay ? bayName(h.disk.bay) : h.disk.label } : null }) },
  { label: 'Fullest volume', x: hottest((m) => { const f = fullestVolume(m); return f ? { s: m.sensors[`vol.${f.volume.id}.pct`], note: f.volume.label } : null }) },
])
const pins = computed(() => prefs.pinned.flatMap((id) => { const i = id.indexOf('/'), m = fleet.byId.get(id.slice(0, i)), key = id.slice(i + 1); return m?.sensors[key] ? [{ id, m, key }] : [] }))
</script>
<template>
  <section class="ss" aria-label="Fleet summary">
    <template v-if="prefs.summaryOpen">
      <dl class="cells">
        <div><dt>Machines</dt><dd class="mono big">{{ fleet.visible.length }}</dd></div>
        <div><dt>Online</dt><dd class="mono big">{{ online }}</dd></div>
        <div :class="{ dim: !offline }"><dt>Offline</dt><dd class="mono big">{{ offline }}</dd></div>
        <div v-if="other"><dt>Asleep or stale</dt><dd class="mono big">{{ other }}</dd></div>
        <div :class="n('warning') ? 'warning' : 'dim'"><dt>Warnings</dt><dd class="mono big"><SeverityGlyph :severity="n('warning') ? 'warning' : null" />{{ n('warning') }}</dd></div>
        <div :class="n('critical') ? 'critical' : 'dim'"><dt>Critical</dt><dd class="mono big"><SeverityGlyph :severity="n('critical') ? 'critical' : null" />{{ n('critical') }}</dd></div>
        <div v-for="e in extremes" :key="e.label" class="ext">
          <dt>{{ e.label }}</dt><dd v-if="e.x"><MetricValue class="big" :machine="e.x.m" :k="e.x.key" /><RouterLink class="who clip" :to="{ name: 'machine', params: { machine: e.x.m.id } }">{{ e.x.m.name }}<span v-if="e.x.note" class="muted">, {{ e.x.note }}</span></RouterLink></dd><dd v-else class="muted">No reading</dd>
        </div>
      </dl>
      <dl v-if="pins.length" class="cells pins" aria-label="Pinned sensors">
        <div v-for="p in pins" :key="p.id" class="ext"><dt class="clip">{{ p.m.sensors[p.key]!.label }}</dt><dd><MetricValue :machine="p.m" :k="p.key" /><span class="who clip">{{ p.m.name }}</span><button type="button" class="btn quiet icon un" :aria-label="`Unpin ${p.m.sensors[p.key]!.label}`" @click="prefs.togglePin(p.id)"><PinOff :size="12" /></button></dd></div>
      </dl>
    </template>
    <p v-else class="line"><b class="mono">{{ online }}</b> of <b class="mono">{{ fleet.visible.length }}</b> online<span v-if="n('critical')" class="critical">, {{ n('critical') }} critical</span><span v-if="n('warning')" class="warning">, {{ n('warning') }} warnings</span></p>
    <button type="button" class="btn quiet icon tog" :aria-expanded="prefs.summaryOpen" aria-label="Fleet summary" v-tip="prefs.summaryOpen ? 'Collapse summary' : 'Expand summary'" @click="prefs.summaryOpen = !prefs.summaryOpen"><component :is="prefs.summaryOpen ? ChevronUp : ChevronDown" :size="15" /></button>
  </section>
</template>
<style scoped lang="scss">
.ss { position: relative; border-bottom: 1px solid var(--line); padding: 0 40px 0 16px; background: var(--nav); }
.cells { display: flex; > * { padding: 7px 18px 7px 0; margin-right: 18px; border-right: 1px solid var(--line); white-space: nowrap; min-width: 0; &:last-child { border: 0; margin: 0; padding-right: 0; } } }
dt { font-size: var(--fs-s); color: var(--text-3); } dd { display: flex; align-items: center; gap: 6px; }
.big { font-size: var(--fs-l); font-weight: 500; } .dim .big { color: var(--text-3); }
.ext { flex: 1 1 0; dd { gap: 10px; } } a.who:hover { text-decoration: underline; } .who { font-size: var(--fs-s); color: var(--text-2); }
.pins { border-top: 1px solid var(--line); .ext { flex: 0 1 auto; } } .un { height: 20px; width: 20px; }
.line { padding: 5px 0; color: var(--text-2); b { color: var(--text); font-weight: 500; } } .tog { position: absolute; right: 8px; top: 2px; }
@media (max-width: 1250px) { .cells { display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); > * { grid-column: span 2; border: 0; margin: 0; } .ext { grid-column: span 3; } } .pins { display: flex; flex-wrap: wrap; } }
@media (max-width: 700px) { .cells { grid-template-columns: repeat(10, minmax(0, 1fr)); > * { padding: 5px 8px 5px 0; } .ext { grid-column: span 5; } } .ss { padding: 0 12px; } .tog { right: 2px; } .cells > :nth-child(5) { padding-right: 28px; } .cells dt { overflow: hidden; text-overflow: ellipsis; } }
</style>
