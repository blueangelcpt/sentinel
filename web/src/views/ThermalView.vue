<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Machine, Sensor } from '@/telemetry/schema'
import { fansOf, isLive } from '@/lib/derive'
import { preset } from '@/lib/ranges'
import { severityOf } from '@/lib/limits'
import { useFleet } from '@/stores/fleet'
import EmptyState from '@/components/EmptyState.vue'
import HistoryChart from '@/components/HistoryChart.vue'
import MetricValue from '@/components/MetricValue.vue'
import TemperatureValue from '@/components/TemperatureValue.vue'
import ThermalMatrix from '@/components/ThermalMatrix.vue'
import TimeRangeSelector from '@/components/TimeRangeSelector.vue'
const fleet = useFleet()
const mode = ref<'limits' | 'relative'>('limits'), diskSort = ref<'bay' | 'temp'>('bay'), range = ref(preset('1h'))
interface Hot { m: Machine; s: Sensor; room: number }
/** Ranked by degrees left before the warning limit: the honest order for unlike parts. */
const hot = computed<Hot[]>(() => fleet.visible.filter(isLive).flatMap((m) => Object.values(m.sensors).filter((s) => s.quantity === 'temperature' && s.value !== null && !s.key.startsWith('core.')).flatMap((s) => { const l = fleet.limitFor(m.id, s); return l ? [{ m, s, room: l.warn - s.value! }] : [] })).sort((a, b) => a.room - b.room).slice(0, 8))
const chosen = ref<string[] | null>(null)
const selected = computed(() => chosen.value ?? hot.value.slice(0, 2).map((h) => `${h.m.id}/${h.s.key}`))
// Freeze the opening pick, so the chart does not swap series when ranking shifts.
chosen.value = selected.value
const toggle = (id: string) => { const l = chosen.value ?? []; chosen.value = l.includes(id) ? l.filter((x) => x !== id) : [...l, id].slice(-6) }
const traces = computed(() => (chosen.value ?? []).flatMap((id) => { const i = id.indexOf('/'), m = fleet.byId.get(id.slice(0, i)), s = m?.sensors[id.slice(i + 1)]; return m && s ? [{ id, label: `${m.name}, ${s.label.replace(' temperature', '')}` }] : [] }))
const oneLimit = computed(() => { if (traces.value.length !== 1) return null; const id = traces.value[0]!.id, i = id.indexOf('/'), m = fleet.byId.get(id.slice(0, i)); return m ? fleet.limitFor(m.id, m.sensors[id.slice(i + 1)]) : null })
const over = computed(() => hot.value.filter((h) => severityOf(h.s.value, fleet.limitFor(h.m.id, h.s))).length)
</script>
<template>
  <div class="page">
    <section class="panel"><header><h2>Every temperature</h2>
        <div class="seg" role="group" aria-label="Shading"><button type="button" :aria-pressed="mode === 'limits'" @click="mode = 'limits'">Against limits</button><button type="button" :aria-pressed="mode === 'relative'" @click="mode = 'relative'">Against similar parts</button></div>
        <label class="bar"><span class="sub">Sort disks by</span><select v-model="diskSort" class="field"><option value="bay">Bay</option><option value="temp">Temperature</option></select></label></header>
      <ThermalMatrix :machines="fleet.visible" :mode="mode" :disk-sort="diskSort" :selected="chosen ?? []" @toggle="toggle" />
      <p class="key sub"><template v-if="mode === 'limits'">Shade shows how close each part is to its own warning limit. <span class="k w">Warning</span><span class="k c">Critical</span></template><template v-else>Degrees above or below the median of similar parts. Disks compare with disks of the same type in the same machine. <span class="k o">Outlier</span></template> Select cells to add them to the chart.</p></section>
    <div class="grid">
      <section class="panel ch"><div class="bar top"><h2>Trends</h2><TimeRangeSelector v-model="range" class="push" /></div>
        <HistoryChart v-if="traces.length" title="Temperature" quantity="temperature" :traces="traces" :limits="oneLimit" :range="range" :height="250" events tools @zoom="(a, b) => (range = { id: 'custom', from: a, to: b, live: false })" /><EmptyState v-else title="Select cells above to overlay their history" /></section>
      <section class="panel"><header><h2>Least headroom</h2><span class="muted">{{ over ? `${over} over limit` : 'All within limits' }}</span></header><ol class="hot" tabindex="0" aria-label="Least headroom"><li v-for="h in hot" :key="h.m.id + h.s.key"><RouterLink :to="{ name: 'machine', params: { machine: h.m.id, tab: 'sensors' }, query: { sensor: h.s.key } }" class="clip"><strong>{{ h.m.name }}</strong> <span class="sub">{{ h.s.label.replace(' temperature', '') }}</span></RouterLink><span class="mono sub rm">{{ h.room > 0 ? `${h.room.toFixed(0)}° left` : `${(-h.room).toFixed(0)}° over` }}</span><TemperatureValue :machine="h.m" :k="h.s.key" /></li></ol></section>
      <section class="panel"><header><h2>Fans</h2></header><ul class="hot" tabindex="0" aria-label="Fans"><template v-for="m in fleet.visible.filter(isLive)" :key="m.id"><li v-for="f in fansOf(m)" :key="f.key"><span class="clip"><strong>{{ m.name }}</strong> <span class="sub">{{ f.label }}</span></span><span /><MetricValue :machine="m" :k="f.key" /></li></template></ul></section>
    </div>
  </div>
</template>
<style scoped lang="scss">
.grid { display: grid; grid-template-columns: minmax(0, 1fr) 340px 300px; gap: 12px; align-items: start; } .ch { padding: 6px 12px 10px; .top { min-height: 34px; } h2 { font-size: var(--fs-m); } }
.key { padding: 4px 12px 10px; font-size: var(--fs-s); } .k { display: inline-block; margin: 0 6px 0 4px; padding: 0 7px; border-radius: 3px; } .w { background: var(--warn); color: #1c1503; } .c { background: var(--crit-solid); color: #fff; } .o { box-shadow: inset 0 0 0 2px #ffb38a; }
.hot { max-height: 330px; overflow: auto; padding: 4px 6px 4px 12px; li { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; gap: 10px; align-items: center; min-height: 32px; } strong { font-weight: 500; } a:hover { text-decoration: underline; } .rm { font-size: var(--fs-s); } }
@media (max-width: 1500px) { .grid { grid-template-columns: 1fr 1fr; } .ch { grid-column: 1 / -1; } } @media (max-width: 700px) { .grid { grid-template-columns: minmax(0, 1fr); } .panel > header { flex-wrap: wrap; } }
</style>
