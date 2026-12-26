<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ChartLine, Pin, PinOff } from '@lucide/vue'
import type { Machine, Sensor } from '@/telemetry/schema'
import { isLive } from '@/lib/derive'
import { AVAILABILITY, clock, DASH, fmt, stamp, unitOf } from '@/lib/format'
import { COMPONENT } from '@/lib/icons'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import DataTable, { type Column } from './DataTable.vue'
import MetricValue from './MetricValue.vue'
import StatusIndicator from './StatusIndicator.vue'
const props = defineProps<{ machine: Machine; focus?: string }>()
const fleet = useFleet(), prefs = usePrefs()
const q = ref(''), part = ref(''), only = ref(false)
const rows = computed(() => Object.values(props.machine.sensors).filter((s) => (!q.value || `${s.label} ${s.source} ${s.key}`.toLowerCase().includes(q.value.toLowerCase())) && (!part.value || s.component === part.value) && (!only.value || s.availability !== 'ok' || sev(s))))
const sev = (s: Sensor) => severityOf(s.value, fleet.limitFor(props.machine.id, s))
const one = (s: Sensor, v: number | null) => (v === null ? DASH : fmt(s.quantity, v, prefs.bits).n)
const columns: Column<Sensor>[] = [
  { key: 'label', label: 'Sensor', width: 230, sort: (s) => s.label, fixed: true }, { key: 'value', label: 'Current', width: 90, num: true, sort: (s) => s.value },
  { key: 'min', label: 'Minimum', width: 84, num: true, sort: (s) => s.min }, { key: 'max', label: 'Maximum', width: 84, num: true, sort: (s) => s.max }, { key: 'avg', label: 'Average', width: 84, num: true, sort: (s) => s.avg },
  { key: 'unit', label: 'Unit', width: 60 }, { key: 'status', label: 'Status', width: 170, sort: (s) => (s.availability !== 'ok' ? 3 : sev(s) === 'critical' ? 0 : sev(s) ? 1 : 2) },
  { key: 'source', label: 'Source', width: 160, sort: (s) => s.source }, { key: 'at', label: 'Updated', width: 110, num: true, sort: (s) => s.at }, { key: 'act', label: 'Actions', width: 76, num: true, fixed: true },
]
const groups = { component: { label: 'Component', of: (s: Sensor) => COMPONENT[s.component].label } }
const id = (s: Sensor) => `${props.machine.id}/${s.key}`
onMounted(() => { if (props.focus) requestAnimationFrame(() => document.querySelector('.focus')?.scrollIntoView({ block: 'center' })) })
</script>
<template>
  <div class="panel"><DataTable id="sensors" :columns="columns" :rows="rows" :row-key="(s) => s.key" :label="`Sensors on ${machine.name}`" :groups="groups" default-group="component" empty="No sensors match" :row-class="(s) => (s.key === focus ? 'focus' : undefined)">
    <template #tools><input v-model="q" class="field" type="search" placeholder="Filter sensors" aria-label="Filter sensors" /><select v-model="part" class="field" aria-label="Component"><option value="">All components</option><option v-for="(c, k) in COMPONENT" :key="k" :value="k">{{ c.label }}</option></select><label class="check"><input v-model="only" type="checkbox" />Only problems and missing</label></template>
    <template #value="{ row }"><MetricValue :machine="machine" :k="row.key" :unit="false" :reason="false" /></template>
    <template #min="{ row }"><span class="mono sub">{{ one(row, row.min) }}</span></template><template #max="{ row }"><span class="mono sub">{{ one(row, row.max) }}</span></template><template #avg="{ row }"><span class="mono sub">{{ one(row, row.avg) }}</span></template>
    <template #unit="{ row }"><span class="muted">{{ row.value !== null && row.quantity === 'capacity' ? fmt('capacity', row.value).u : unitOf(row.quantity, prefs.bits) }}</span></template>
    <template #status="{ row }"><span v-if="row.availability !== 'ok'" class="sub" v-tip="row.detail">{{ AVAILABILITY[row.availability].label }}</span><StatusIndicator v-else-if="sev(row)" :health="sev(row)!" label /><span v-else class="muted">{{ row.limitClass ? 'Within limits' : 'No limit set' }}</span></template>
    <template #source="{ row }"><span class="mono sub">{{ row.source }}</span></template>
    <template #at="{ row }"><span class="mono muted">{{ row.at === null ? DASH : isLive(machine) ? clock(fleet.lastFrameAt ?? row.at) : stamp(row.at) }}</span></template>
    <template #act="{ row }"><span class="act"><button type="button" class="btn quiet icon" :aria-pressed="prefs.pinned.includes(id(row))" :aria-label="`Pin ${row.label} to overview`" v-tip="prefs.pinned.includes(id(row)) ? 'Unpin from overview' : 'Pin to overview'" @click="prefs.togglePin(id(row))"><component :is="prefs.pinned.includes(id(row)) ? PinOff : Pin" :size="13" /></button><RouterLink v-if="row.availability === 'ok'" class="btn quiet icon" :to="{ name: 'performance', query: { s: id(row), range: '1h' } }" :aria-label="`History of ${row.label}`" v-tip="'View history'"><ChartLine :size="13" /></RouterLink></span></template>
  </DataTable></div>
</template>
<style scoped lang="scss">.act { display: inline-flex; vertical-align: middle; .btn { height: 24px; width: 26px; } } :deep(.focus) > td { background: var(--accent-soft); }</style>
