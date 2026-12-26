<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import type { Machine, Volume } from '@/telemetry/schema'
import { isLive, storageTotals, topVolumes } from '@/lib/derive'
import { DASH, fmtCapacity } from '@/lib/format'
import { severityOf } from '@/lib/limits'
import { useFleet } from '@/stores/fleet'
import DataTable, { type Column } from '@/components/DataTable.vue'
import DiskTable from '@/components/DiskTable.vue'
import DriveRack from '@/components/DriveRack.vue'
import EmptyState from '@/components/EmptyState.vue'
import MetricValue from '@/components/MetricValue.vue'
import PoolPanel from '@/components/PoolPanel.vue'
import UtilisationBar from '@/components/UtilisationBar.vue'
const fleet = useFleet(), route = useRoute()
const VIEWS = { disks: 'Physical disks', racks: 'Drive bays', volumes: 'Filesystems and volumes', pools: 'Storage pools' }
const view = computed(() => String(route.params.view || 'disks') as keyof typeof VIEWS)
const ms = computed(() => fleet.visible)
const disks = computed(() => ms.value.flatMap((m) => m.disks.map((d) => ({ m, d }))))
const raw = computed(() => disks.value.reduce((a, x) => a + x.d.capacityBytes, 0))
const logical = computed(() => ms.value.reduce((a, m) => { const t = storageTotals(m); return { total: a.total + t.total, used: a.used + (t.used ?? 0) } }, { total: 0, used: 0 }))
const cap = (n: number | null) => { if (n === null) return DASH; const x = fmtCapacity(n); return `${x.n} ${x.u}` }
const trouble = computed(() => disks.value.filter(({ m, d }) => d.smart === 'attention' || d.smart === 'failed' || severityOf(isLive(m) ? m.sensors[`disk.${d.id}.temp`]?.value ?? null : null, fleet.limitFor(m.id, m.sensors[`disk.${d.id}.temp`]))))
const racks = computed(() => ms.value.filter((m) => m.disks.length).sort((a, b) => (b.bays?.columns ?? 0) - (a.bays?.columns ?? 0) || b.disks.length - a.disks.length))
const members = ref(false)
interface Row { m: Machine; v: Volume }
const vols = computed<Row[]>(() => ms.value.flatMap((m) => (members.value ? m.volumes : topVolumes(m)).map((v) => ({ m, v }))))
const u = (r: Row) => r.m.sensors[`vol.${r.v.id}.used`]?.value ?? null, p = (r: Row) => r.m.sensors[`vol.${r.v.id}.pct`]?.value ?? null
const columns: Column<Row>[] = [
  { key: 'machine', label: 'Machine', width: 150, sort: (r) => r.m.name }, { key: 'label', label: 'Volume', width: 170, sort: (r) => r.v.label, fixed: true }, { key: 'mount', label: 'Mounted at', width: 170, sort: (r) => r.v.mount }, { key: 'fs', label: 'Type', width: 120, sort: (r) => r.v.fs },
  { key: 'on', label: 'On', width: 150, sort: (r) => r.v.diskIds.length }, { key: 'total', label: 'Capacity', width: 90, num: true, sort: (r) => r.v.totalBytes }, { key: 'used', label: 'Used', width: 90, num: true, sort: u }, { key: 'free', label: 'Available', width: 90, num: true, sort: (r) => { const x = u(r); return x === null ? null : r.v.totalBytes - x } }, { key: 'pct', label: 'Fill', width: 220, num: true, sort: p },
]
const onDisks = (r: Row) => { const names = r.v.diskIds.map((id) => r.m.disks.find((d) => d.id === id)!); return names.length > 1 ? `${names.length} disks` : names[0]?.bay ? `Bay ${String(names[0].bay).padStart(2, '0')}, ${names[0].label}` : names[0]?.label ?? DASH }
</script>
<template>
  <div class="page">
    <div class="bar"><nav class="seg" aria-label="Storage views"><RouterLink v-for="(l, k) in VIEWS" :key="k" :to="{ name: 'storage', params: { view: k } }" :class="{ on: view === k }" :aria-current="view === k ? 'page' : undefined">{{ l }}</RouterLink></nav></div>
    <dl class="sum"><div><dt>Physical disks</dt><dd class="mono">{{ disks.length }}</dd></div><div><dt>Raw capacity</dt><dd class="mono">{{ cap(raw) }}</dd></div><div><dt>Usable capacity</dt><dd class="mono">{{ cap(logical.total) }}</dd></div><div><dt>Used</dt><dd class="mono">{{ cap(logical.used) }}</dd></div>
      <div class="tr"><dt>Needs attention</dt><dd><RouterLink v-for="x in trouble" :key="x.m.id + x.d.id" class="flag" :to="{ name: 'disk', params: { machine: x.m.id, disk: x.d.id } }">{{ x.m.name }} {{ x.d.bay ? `Bay ${String(x.d.bay).padStart(2, '0')}` : x.d.label }}</RouterLink><span v-if="!trouble.length" class="muted">No disks</span></dd></div></dl>
    <section v-if="view === 'disks'" class="panel t"><DiskTable :machines="ms" /></section>
    <div v-else-if="view === 'racks'" class="racks"><section v-for="m in racks" :key="m.id" class="panel" :class="{ span: (m.bays?.columns ?? 1) > 1, gone: !isLive(m) }"><header><h2><RouterLink :to="{ name: 'machine', params: { machine: m.id, tab: 'storage' } }">{{ m.name }}</RouterLink></h2><span class="muted">{{ !isLive(m) ? 'Offline, last known readings' : m.bays ? `${m.disks.filter((d) => m.bayLayout.includes(d.id)).length} of ${m.bays.count} bays filled` : `${m.disks.length} internal` }}</span></header><div class="body"><DriveRack :machine="m" :editable="!!m.bays" /></div></section></div>
    <section v-else-if="view === 'volumes'" class="panel t"><DataTable id="volumes" :columns="columns" :rows="vols" :row-key="(r) => `${r.m.id}/${r.v.id}`" label="Filesystems and volumes" :groups="{ machine: { label: 'Machine', of: (r) => r.m.name }, fs: { label: 'Type', of: (r) => r.v.fs } }" :row-class="(r) => (r.v.poolId ? 'member' : isLive(r.m) ? undefined : 'gone')">
      <template #tools><label class="check"><input v-model="members" type="checkbox" />Show pool members and parity</label><span v-if="members" class="muted">Members are already counted in their pool</span></template>
      <template #label="{ row: r }"><span :class="{ ind: r.v.poolId }">{{ r.v.label }}</span></template><template #mount="{ row: r }"><span class="mono s">{{ r.v.mount }}</span></template><template #fs="{ row: r }"><span class="mono s">{{ r.v.fs }}</span></template><template #on="{ row: r }"><span class="sub">{{ onDisks(r) }}</span></template>
      <template #total="{ row: r }"><span class="mono">{{ cap(r.v.totalBytes) }}</span></template><template #used="{ row: r }"><span class="mono">{{ cap(u(r)) }}</span></template><template #free="{ row: r }"><span class="mono">{{ u(r) === null ? DASH : cap(r.v.totalBytes - u(r)!) }}</span></template>
      <template #pct="{ row: r }"><span class="pc"><UtilisationBar :pct="p(r)" :severity="r.v.poolId || r.v.note?.startsWith('SnapRAID') || !isLive(r.m) ? null : severityOf(p(r), fleet.limitFor(r.m.id, r.m.sensors[`vol.${r.v.id}.pct`]))" :label="`${r.v.label} fill`" /><MetricValue v-if="!r.v.poolId && !r.v.note?.startsWith('SnapRAID')" :machine="r.m" :k="`vol.${r.v.id}.pct`" :ch="3" /><span v-else class="mono">{{ p(r)?.toFixed(0) }} %</span></span></template></DataTable></section>
    <template v-else><PoolPanel v-for="x in ms.flatMap((m) => m.volumes.filter((v) => v.kind === 'pool').map((v) => ({ m, v }))).sort((a, b) => b.v.diskIds.length - a.v.diskIds.length)" :key="x.m.id + x.v.id" :machine="x.m" :pool="x.v" /><EmptyState v-if="!ms.some((m) => m.volumes.some((v) => v.kind === 'pool'))" title="No storage pools" text="Pools from mergerFS, APFS, RAID and LVM appear here when an agent reports one." /></template>
  </div>
</template>
<style scoped lang="scss">
.sum { display: flex; flex-wrap: wrap; gap: 6px 36px; dt { font-size: var(--fs-s); color: var(--text-3); } dd { font-size: var(--fs-l); display: flex; gap: 8px; min-height: 24px; align-items: center; } } .flag { font-size: var(--fs-s); padding: 1px 8px; border: 1px solid #9a7a24; border-radius: var(--r-s); color: var(--warn); &:hover { background: var(--warn-soft); } }
.t { overflow: clip; --dt-max: calc(100dvh - 210px); } .racks { columns: 480px; column-gap: 12px; > section { break-inside: avoid; margin-bottom: 12px; } } .span { column-span: all; } h2 a:hover { text-decoration: underline; } .panel.gone { border-style: dashed; }
.s { font-size: var(--fs-s); } .pc { display: grid; grid-template-columns: 1fr 64px; gap: 8px; align-items: center; } .ind { padding-left: 14px; } :deep(.member) > td, :deep(tr.gone) > td { color: var(--text-3); }
@media (max-width: 700px) { .seg { overflow-x: auto; max-width: 100%; } .t { --dt-max: none; } }
</style>
