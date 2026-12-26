<script setup lang="ts">
import { computed } from 'vue'
import type { Machine } from '@/telemetry/schema'
import { activeGpu, hottestDisk, isLive, storageTotals, val } from '@/lib/derive'
import { bayName, DASH, duration, fmtCapacity } from '@/lib/format'
import { OS, ROLE } from '@/lib/icons'
import { vTip } from '@/lib/tip'
import { useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import AlertRow from './AlertRow.vue'
import CoreGrid from './CoreGrid.vue'
import DataTable, { type Column } from './DataTable.vue'
import MetricValue from './MetricValue.vue'
import Sparkline from './Sparkline.vue'
import StatusIndicator from './StatusIndicator.vue'
import StorageBar from './StorageBar.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
import { cpuBrand, gpuBrand, osBrand } from '@/lib/brands'
import BrandIcon from './BrandIcon.vue'
defineProps<{ machines: Machine[]; hideTools?: boolean; tableId?: string }>()
const fleet = useFleet(), now = useNow(10_000)
const gk = (m: Machine, k: string) => { const g = activeGpu(m); return g ? `${g.id}.${k}` : '' }
const RANK = { critical: 0, warning: 1, healthy: 2, unknown: 3 }
const columns = computed<Column<Machine>[]>(() => [
  { key: 'status', label: 'Status', width: 104, slim: 84, sort: (m) => RANK[m.health] },
  { key: 'machine', label: 'Machine', width: 172, slim: 155, sort: (m) => m.name, fixed: true },
  { key: 'os', label: 'OS', width: 44, slim: 38, sort: (m) => m.osVersion },
  { key: 'cpu', label: 'CPU', width: 166, slim: 90, num: true, sort: (m) => val(m, 'cpu.util') },
  { key: 'cput', label: 'CPU temp', width: 80, slim: 78, num: true, sort: (m) => val(m, 'cpu.temp') },
  { key: 'gpu', label: 'GPU', width: 166, slim: 90, num: true, sort: (m) => val(m, gk(m, 'util')) },
  { key: 'gput', label: 'GPU temp', width: 80, slim: 78, num: true, sort: (m) => val(m, gk(m, 'temp')) },
  { key: 'board', label: 'Board', width: 80, slim: 78, num: true, sort: (m) => val(m, 'board.temp') },
  { key: 'ram', label: 'Memory', width: 118, slim: 90, num: true, sort: (m) => val(m, 'mem.pct') },
  { key: 'storage', label: 'Storage', width: 158, slim: 88, num: true, sort: (m) => storageTotals(m).pct },
  { key: 'disk', label: 'Hottest disk', width: 124, slim: 78, num: true, sort: (m) => hottestDisk(m)?.sensor.value ?? null },
  { key: 'down', label: 'Down', width: 84, slim: 80, num: true, sort: (m) => val(m, 'net.down') },
  { key: 'up', label: 'Up', width: 84, slim: 80, num: true, sort: (m) => val(m, 'net.up') },
  { key: 'uptime', label: 'Uptime', width: 106, slim: 86, num: true, sort: (m) => (isLive(m) && m.bootedAt ? now.value - m.bootedAt : null) },
  { key: 'alerts', label: 'Alerts', width: 60, slim: 50, num: true, sort: (m) => fleet.alertsOf(m.id).length },
  { key: 'ip', label: 'IP address', width: 120, sort: (m) => m.ip, hidden: true },
])
const groups = { group: { label: 'Group', of: (m: Machine) => m.group }, os: { label: 'Operating system', of: (m: Machine) => OS[m.os].label }, health: { label: 'Health', of: (m: Machine) => ({ critical: 'Critical', warning: 'Warning', healthy: 'Healthy', unknown: 'Unreachable' })[m.health] } }
const cap = (n: number) => { const x = fmtCapacity(n); return `${x.n} ${x.u}` }
</script>
<template>
  <DataTable :id="tableId ?? 'machines'" :columns="columns" :rows="machines" :row-key="(m) => m.id" label="Machine comparison" :groups="groups" expandable :hide-tools="hideTools" empty="No machines match these filters" :row-class="(m) => [isLive(m) ? '' : 'gone', m.health === 'critical' ? 'iscrit' : ''].join(' ')">
    <template #tools><slot name="tools" /></template>
    <template #status="{ row: m }"><StatusIndicator v-if="isLive(m) && m.connectivity === 'online'" :health="m.health" label /><StatusIndicator v-else :connectivity="m.connectivity" label /></template>
    <template #machine="{ row: m }"><RouterLink class="nm" :to="{ name: 'machine', params: { machine: m.id } }"><component :is="ROLE[m.icon ?? m.role].icon" class="i" /><span class="clip">{{ m.name }}</span></RouterLink></template>
    <template #os="{ row: m }"><span class="osx" v-tip="m.osVersion"><BrandIcon :brand="osBrand(m)"><component :is="OS[m.os].icon" class="i" /></BrandIcon><span class="sr">{{ m.osVersion }}</span></span></template>
    <template #cpu="{ row: m }"><span class="u"><span class="s"><Sparkline :points="fleet.spark(m.id, 'cpu.util').value" label="CPU load" /></span><UtilisationBar :pct="val(m, 'cpu.util')" label="CPU load" /><MetricValue :machine="m" k="cpu.util" :ch="3" /></span></template>
    <template #cput="{ row: m }"><TemperatureValue :machine="m" k="cpu.temp" /></template>
    <template #gpu="{ row: m }"><span v-if="activeGpu(m)" class="u" v-tip="activeGpu(m)!.model"><span class="s"><Sparkline :points="fleet.spark(m.id, gk(m, 'util')).value" label="GPU load" /></span><UtilisationBar :pct="val(m, gk(m, 'util'))" label="GPU load" /><MetricValue :machine="m" :k="gk(m, 'util')" :ch="3" :reason="false" /></span></template>
    <template #gput="{ row: m }"><TemperatureValue :machine="m" :k="gk(m, 'temp')" /></template>
    <template #board="{ row: m }"><TemperatureValue :machine="m" k="board.temp" /></template>
    <template #ram="{ row: m }"><span class="u two"><UtilisationBar :pct="val(m, 'mem.pct')" label="Memory load" /><MetricValue :machine="m" k="mem.pct" :ch="3" /></span></template>
    <template #storage="{ row: m }"><span class="u st"><UtilisationBar :pct="storageTotals(m).pct" label="Storage used" /><span class="mono">{{ storageTotals(m).pct?.toFixed(0) ?? DASH }}<i>%</i></span><span class="mono muted of">{{ cap(storageTotals(m).total) }}</span></span></template>
    <template #disk="{ row: m }"><span v-if="hottestDisk(m)" class="hd"><span class="muted">{{ hottestDisk(m)!.disk.bay ? bayName(hottestDisk(m)!.disk.bay) : '' }}</span><TemperatureValue :machine="m" :k="hottestDisk(m)!.sensor.key" /></span><span v-else>{{ DASH }}</span></template>
    <template #down="{ row: m }"><MetricValue :machine="m" k="net.down" :ch="4" /></template><template #up="{ row: m }"><MetricValue :machine="m" k="net.up" :ch="4" /></template>
    <template #uptime="{ row: m }"><span class="mono" v-tip="isLive(m) ? null : m.lastSeenAt ? `Last seen ${duration(now - m.lastSeenAt)} ago` : null">{{ isLive(m) && m.bootedAt ? duration(now - m.bootedAt).replace(' min', 'm') : DASH }}</span></template>
    <template #alerts="{ row: m }"><RouterLink v-if="fleet.alertsOf(m.id).length" class="mono al" :class="fleet.alertsOf(m.id)[0]!.severity" :to="{ name: 'alerts', query: { machine: m.id } }">{{ fleet.alertsOf(m.id).length }}</RouterLink><span v-else class="mono muted">0</span></template>
    <template #ip="{ row: m }"><span class="mono">{{ m.ip }}</span></template>
    <template #expand="{ row: m }"><div class="ex"><div><p v-if="!isLive(m) && m.lastSeenAt" class="sub">Last known readings, {{ duration(now - m.lastSeenAt) }} old</p><p class="sub hw"><span><BrandIcon :brand="cpuBrand(m.cpu.model)" /> {{ m.cpu.model }}</span><span v-if="activeGpu(m)"><BrandIcon :brand="gpuBrand(activeGpu(m)!.model)" /> {{ activeGpu(m)!.model }}</span><span><BrandIcon :brand="osBrand(m)" /> {{ m.osVersion }}</span></p><AlertRow v-for="a in fleet.alertsOf(m.id)" :key="a.id" :alert="a" variant="line" /><CoreGrid :machine="m" /></div><div class="vols"><StorageBar v-for="v in m.volumes.filter((x) => !x.poolId)" :key="v.id" :machine="m" :volume="v" /></div></div></template>
  </DataTable>
</template>
<style scoped lang="scss">
.nm { display: flex; align-items: center; gap: 8px; font-weight: 500; &:hover { text-decoration: underline; } } .i { width: 15px; height: 15px; stroke-width: 1.6; color: var(--text-3); } .osx { display: inline-block; } .hw { display: flex; flex-wrap: wrap; gap: 4px 18px; }
.u { display: grid; grid-template-columns: 1fr 34px 48px; align-items: center; gap: 8px; } .s { height: 20px; } .two { grid-template-columns: 1fr 48px; } .st { grid-template-columns: 1fr 40px 52px; i { font-style: normal; font-size: .85em; color: var(--text-3); margin-left: 3px; } .of { font-size: var(--fs-s); } }
.hd { display: flex; align-items: center; justify-content: flex-end; gap: 6px; font-size: inherit; .muted { font-size: var(--fs-s); } } .al { font-weight: 600; &:hover { text-decoration: underline; } }
.ex { display: grid; grid-template-columns: 1.4fr 1fr; gap: 12px 32px; > div { display: grid; gap: 10px; align-content: start; } } @media (max-width: 900px) { .ex { grid-template-columns: 1fr; max-width: calc(100vw - 60px); } }
:deep(.gone) { td { color: var(--off); } b { color: var(--off); font-weight: 400; } .fill, .sp { opacity: .4; filter: grayscale(1); } .tv { background: none; color: var(--off); } }
:deep(.slim) { .s, .of, .hd > .muted { display: none; } .u { grid-template-columns: 1fr 48px; gap: 6px; } .st { grid-template-columns: 1fr 40px; } }
:deep(.iscrit) > td { background: var(--crit-soft); }
</style>
