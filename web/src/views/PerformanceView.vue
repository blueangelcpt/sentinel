<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus, X } from '@lucide/vue'
import type { Quantity, Sensor } from '@/telemetry/schema'
import { COMPONENT } from '@/lib/icons'
import { preset, type Range } from '@/lib/ranges'
import { useFleet } from '@/stores/fleet'
import EmptyState from '@/components/EmptyState.vue'
import HistoryChart from '@/components/HistoryChart.vue'
import TimeRangeSelector from '@/components/TimeRangeSelector.vue'
const fleet = useFleet(), route = useRoute(), router = useRouter()
const split = (id: string) => { const i = id.indexOf('/'), m = fleet.byId.get(id.slice(0, i)), s = m?.sensors[id.slice(i + 1)]; return m && s ? { m, s } : null }
/** The comparison lives in the address, so it can be bookmarked or sent. */
const ids = computed(() => { const q = [route.query.s].flat().filter((x): x is string => !!x); return (q.length ? q : fleet.visible.filter((m) => m.connectivity === 'online').slice(0, 3).flatMap((m) => [`${m.id}/cpu.util`, `${m.id}/cpu.temp`])).filter(split) })
const range = ref<Range>(preset(String(route.query.range ?? '1h')))
const put = (s: string[]) => void router.replace({ query: { ...route.query, s: s.length ? s : undefined } })
watch(() => range.value.id, (id) => { if (id !== 'custom') void router.replace({ query: { ...route.query, range: id } }) })
const LABEL: Record<Quantity, string> = { temperature: 'Temperature', percent: 'Load and fill', memory: 'Memory', capacity: 'Space used', netrate: 'Network', diskrate: 'Disk activity', rpm: 'Fan speed', power: 'Power', frequency: 'Clock', count: 'Count' }
/** One lane per unit: never two scales on one chart. */
const lanes = computed(() => { const by = new Map<Quantity, { id: string; s: Sensor; label: string; color: number }[]>(); const hue = new Map<string, number>()
  for (const id of ids.value) { const x = split(id)!; const c = hue.get(id) ?? hue.size; hue.set(id, c); const l = by.get(x.s.quantity) ?? []; l.push({ id, s: x.s, label: `${x.m.name}, ${x.s.label}`, color: l.length }); by.set(x.s.quantity, l) } return [...by] })
const limit = (l: { id: string; s: Sensor }[]) => { const cls = new Set(l.map((x) => x.s.limitClass)); const f = l[0]!; return cls.size === 1 && f.s.quantity !== 'rpm' ? fleet.limitFor(f.id.split('/')[0]!, f.s) : null }
const mid = ref(''), key = ref('cpu.temp')
const pickFrom = computed(() => fleet.byId.get(mid.value) ?? fleet.visible[0])
const options = computed(() => { const by = new Map<string, Sensor[]>(); for (const s of Object.values(pickFrom.value?.sensors ?? {})) if (s.availability === 'ok') { const l = COMPONENT[s.component].label; by.set(l, [...(by.get(l) ?? []), s]) } return [...by] })
watch(pickFrom, (m) => { if (m && !m.sensors[key.value]) key.value = 'cpu.temp' })
const add = () => { const id = `${pickFrom.value?.id}/${key.value}`; if (!ids.value.includes(id)) put([...ids.value, id]) }
const full = computed(() => (lanes.value.find(([q]) => q === pickFrom.value?.sensors[key.value]?.quantity)?.[1].length ?? 0) >= 6)
const compare = (k: string) => put([...new Set([...ids.value.filter((i) => split(i)!.s.quantity !== fleet.machines[0]?.sensors[k]?.quantity), ...fleet.visible.filter((m) => m.sensors[k]?.availability === 'ok' && m.connectivity === 'online').slice(0, 6).map((m) => `${m.id}/${k}`)])])
</script>
<template>
  <div class="page">
    <TimeRangeSelector v-model="range" />
    <form class="bar" @submit.prevent="add"><select v-model="mid" class="field" aria-label="Machine"><option value="" disabled hidden>{{ pickFrom?.name }}</option><option v-for="m in fleet.ordered" :key="m.id" :value="m.id">{{ m.name }}</option></select><select v-model="key" class="field sen" aria-label="Sensor"><optgroup v-for="[g, ss] in options" :key="g" :label="g"><option v-for="s in ss" :key="s.key" :value="s.key">{{ s.label }}</option></optgroup></select><button class="btn" :disabled="full"><Plus :size="14" />Add</button><span v-if="full" class="muted">Six series per chart is the limit</span>
      <span class="push sub">Compare all</span><button type="button" class="btn quiet" @click="compare('cpu.temp')">CPU temperature</button><button type="button" class="btn quiet" @click="compare('cpu.util')">CPU load</button><button type="button" class="btn quiet" @click="compare('net.up')">Upload</button></form>
    <ul class="chips"><li v-for="id in ids" :key="id">{{ split(id)!.m.name }} <span class="sub">{{ split(id)!.s.label }}</span><button type="button" :aria-label="`Remove ${split(id)!.m.name} ${split(id)!.s.label}`" @click="put(ids.filter((x) => x !== id))"><X :size="12" /></button></li></ul>
    <section v-if="lanes.length" class="panel lanes"><HistoryChart v-for="[q, l] in lanes" :key="q" :title="LABEL[q]" :quantity="q" :traces="l" :limits="limit(l)" :range="range" :height="lanes.length > 2 ? 190 : 270" events tools @zoom="(a, b) => (range = { id: 'custom', from: a, to: b, live: false })" /></section>
    <EmptyState v-else title="Nothing selected" text="Choose a machine and a sensor above, then select Add." />
    <p class="muted hint">Lines are averages and bands show minimum to maximum. Gaps mean no telemetry arrived. Drag across a chart to zoom. ◆ marks an event.</p>
  </div>
</template>
<style scoped lang="scss">.lanes { display: grid; gap: 18px; padding: 8px 12px 12px; } .sen { width: 230px; } .chips { display: flex; flex-wrap: wrap; gap: 6px; li { display: flex; align-items: center; gap: 6px; height: 26px; padding: 0 4px 0 9px; border: 1px solid var(--line); border-radius: var(--r-s); } button { display: grid; place-items: center; width: 24px; height: 24px; color: var(--text-3); &:hover { color: var(--text); } } } .hint { font-size: var(--fs-s); }</style>
