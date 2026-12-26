<script setup lang="ts">
import { computed, ref } from 'vue'
import { Copy } from '@lucide/vue'
import type { Disk, Machine } from '@/telemetry/schema'
import { bayName, DASH, fmtCapacity, hours, maskSerial } from '@/lib/format'
import { diskConcern, isLive } from '@/lib/derive'
import { DISK } from '@/lib/icons'
import { vTip } from '@/lib/tip'
import { copy } from '@/lib/use'
import { usePrefs } from '@/stores/prefs'
import DataTable, { type Column } from './DataTable.vue'
import MetricValue from './MetricValue.vue'
import StatusIndicator from './StatusIndicator.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
import { diskBrand, diskMaker } from '@/lib/brands'
import BrandIcon from './BrandIcon.vue'
interface Row { m: Machine; d: Disk }
const props = defineProps<{ machines: Machine[]; tableId?: string }>()
const prefs = usePrefs(), q = ref(''), kind = ref('')
const one = computed(() => props.machines.length === 1)
const rows = computed<Row[]>(() => props.machines.flatMap((m) => m.disks.map((d) => ({ m, d }))).filter(({ m, d }) => (!kind.value || d.kind === kind.value) && (!q.value || `${m.name} ${d.label} ${diskMaker(d)} ${d.model} ${d.serial} ${bayName(d.bay)}`.toLowerCase().includes(q.value.toLowerCase()))))
const v = (r: Row, k: string) => r.m.sensors[`disk.${r.d.id}.${k}`]?.value ?? null
const used = (r: Row) => (r.d.usageAttributable ? v(r, 'used') : null)
const pct = (r: Row) => { const u = used(r); return u === null ? null : (u / r.d.capacityBytes) * 100 }
const cap = (n: number | null) => { if (n === null) return DASH; const x = fmtCapacity(n); return `${x.n} ${x.u}` }
const SM = { passed: ['healthy', 'Passed'], attention: ['warning', 'Attention'], failed: ['critical', 'Failed'], unavailable: ['unknown', 'Unavailable'] } as const
const columns = computed<Column<Row>[]>(() => [
  { key: 'machine', label: 'Machine', width: 140, slim: 114, sort: (r) => r.m.name, hidden: one.value }, { key: 'bay', label: 'Bay', width: 62, slim: 44, sort: (r) => r.d.bay }, { key: 'label', label: 'Disk', width: 116, slim: 104, sort: (r) => r.d.label, fixed: true },
  { key: 'vendor', label: 'Maker', width: 158, slim: 112, sort: (r) => diskMaker(r.d) }, { key: 'model', label: 'Model', width: 160, slim: 126, sort: (r) => r.d.model }, { key: 'serial', label: 'Serial number', width: 168, slim: 134, sort: (r) => r.d.serial },
  { key: 'cap', label: 'Capacity', width: 80, slim: 72, num: true, sort: (r) => r.d.capacityBytes }, { key: 'used', label: 'Used', width: 80, slim: 72, num: true, sort: used }, { key: 'free', label: 'Available', width: 80, slim: 72, num: true, sort: (r) => { const u = used(r); return u === null ? null : r.d.capacityBytes - u } },
  { key: 'pct', label: 'Fill', width: 118, slim: 56, num: true, sort: pct }, { key: 'temp', label: 'Temp', width: 80, slim: 78, num: true, sort: (r) => { const t = v(r, 'temp'); return t === null ? null : diskConcern(r.d.kind, t) }, tip: 'Disks past their own limit sort first' },
  { key: 'smart', label: 'SMART', width: 104, slim: 90, sort: (r) => ({ failed: 0, attention: 1, unavailable: 2, passed: 3 })[r.d.smart] }, { key: 'hours', label: 'Power-on', width: 88, slim: 80, num: true, sort: (r) => r.d.powerOnHours },
  { key: 'read', label: 'Read', width: 88, slim: 82, num: true, sort: (r) => v(r, 'read') }, { key: 'write', label: 'Write', width: 88, slim: 82, num: true, sort: (r) => v(r, 'write') },
  { key: 'dev', label: 'Device', width: 110, sort: (r) => r.d.device, hidden: true },
])
const groups = { machine: { label: 'Machine', of: (r: Row) => r.m.name }, kind: { label: 'Disk type', of: (r: Row) => DISK[r.d.kind].label }, health: { label: 'SMART state', of: (r: Row) => SM[r.d.smart][1] } }
</script>
<template>
  <DataTable :id="tableId ?? 'disks'" :columns="columns" :rows="rows" :row-key="(r) => `${r.m.id}/${r.d.id}`" label="Physical disks" :groups="groups" :default-group="one ? undefined : 'machine'" empty="No disks match" :row-class="(r) => (isLive(r.m) ? undefined : 'gone')">
    <template #tools><input v-model="q" type="search" class="field" placeholder="Filter by serial, model or bay" aria-label="Filter disks" /><select v-model="kind" class="field" aria-label="Disk type"><option value="">All types</option><option v-for="(k, i) in DISK" :key="i" :value="i">{{ k.label }}</option></select><label class="check"><input v-model="prefs.maskSerials" type="checkbox" />Mask serials</label></template>
    <template #machine="{ row: r }"><RouterLink :to="{ name: 'machine', params: { machine: r.m.id, tab: 'storage' } }" class="h">{{ r.m.name }}</RouterLink></template>
    <template #bay="{ row: r }"><span class="mono">{{ r.d.bay === null ? DASH : String(r.d.bay).padStart(2, '0') }}</span></template>
    <template #label="{ row: r }"><RouterLink class="nm" :to="{ name: 'disk', params: { machine: r.m.id, disk: r.d.id } }"><span v-tip="DISK[r.d.kind].label"><component :is="DISK[r.d.kind].icon" class="i" /></span><span class="clip">{{ r.d.label }}</span></RouterLink></template>
    <template #vendor="{ row: r }"><span class="mk"><span class="lg"><BrandIcon :brand="diskBrand(r.d)" /></span><span class="clip">{{ diskMaker(r.d) || DASH }}</span></span></template><template #model="{ row: r }"><span class="mono s">{{ r.d.model }}</span></template>
    <template #serial="{ row: r }"><span class="ser mono s"><span class="clip">{{ prefs.maskSerials ? maskSerial(r.d.serial) : r.d.serial }}</span><button type="button" :aria-label="`Copy full serial number of ${r.d.label}`" @click="copy(r.d.serial, 'Serial number')"><Copy :size="12" /></button></span></template>
    <template #cap="{ row: r }"><span class="mono">{{ cap(r.d.capacityBytes) }}</span></template><template #used="{ row: r }"><span class="mono" v-tip="r.d.usageAttributable ? null : 'Holds parity, so used space is not attributable'">{{ cap(used(r)) }}</span></template><template #free="{ row: r }"><span class="mono">{{ used(r) === null ? DASH : cap(r.d.capacityBytes - used(r)!) }}</span></template>
    <template #pct="{ row: r }"><span class="pc"><UtilisationBar :pct="pct(r)" :label="`${r.d.label} fill`" /><span class="mono">{{ pct(r)?.toFixed(0) ?? DASH }}<i>{{ pct(r) === null ? '' : '%' }}</i></span></span></template>
    <template #temp="{ row: r }"><TemperatureValue :machine="r.m" :k="`disk.${r.d.id}.temp`" /></template>
    <template #smart="{ row: r }"><StatusIndicator :health="SM[r.d.smart][0]" :tip="r.d.smartDetail" /> <span class="sub" v-tip="r.d.smartDetail">{{ SM[r.d.smart][1] }}</span></template>
    <template #hours="{ row: r }"><span class="mono" v-tip="r.d.powerOnHours === null ? null : `${(r.d.powerOnHours / 8766).toFixed(1)} years`">{{ r.d.powerOnHours === null ? DASH : `${hours(r.d.powerOnHours)} h` }}</span></template>
    <template #read="{ row: r }"><MetricValue :machine="r.m" :k="`disk.${r.d.id}.read`" :ch="4" /></template><template #write="{ row: r }"><MetricValue :machine="r.m" :k="`disk.${r.d.id}.write`" :ch="4" /></template><template #dev="{ row: r }"><span class="mono">{{ r.d.device }}</span></template>
  </DataTable>
</template>
<style scoped lang="scss">.nm { display: flex; gap: 7px; align-items: center; font-weight: 500; &:hover { text-decoration: underline; } } .mk { display: flex; align-items: center; gap: 8px; } .lg { display: flex; justify-content: center; flex: none; width: 48px; } .h:hover { text-decoration: underline; } .i { width: 14px; height: 14px; color: var(--text-3); stroke-width: 1.6; } .s { font-size: var(--fs-s); } .ser { display: flex; align-items: center; gap: 6px; button { color: var(--text-3); padding: 4px; &:hover { color: var(--accent); } } } .pc { display: grid; grid-template-columns: 1fr 42px; gap: 8px; align-items: center; i { font-style: normal; font-size: .85em; color: var(--text-3); margin-left: 3px; } } :deep(.slim) .pc { grid-template-columns: 1fr; .ub { display: none; } > .mono { text-align: right; } }
:deep(.gone) > td { color: var(--off); .fill { opacity: .4; } .tv { background: none; color: var(--off); } }</style>
