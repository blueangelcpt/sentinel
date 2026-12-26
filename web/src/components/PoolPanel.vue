<script setup lang="ts">
import { computed } from 'vue'
import type { Machine, Volume } from '@/telemetry/schema'
import { bayName, DASH, fmtCapacity } from '@/lib/format'
import { isLive } from '@/lib/derive'
import { severityOf } from '@/lib/limits'
import { useFleet } from '@/stores/fleet'
import MetricValue from './MetricValue.vue'
import StatusIndicator from './StatusIndicator.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
const props = defineProps<{ machine: Machine; pool: Volume }>()
const fleet = useFleet()
const TECH = { mergerfs: 'mergerFS', apfs: 'APFS container', raid: 'RAID array', lvm: 'LVM volume group' }
const v = (k: string) => props.machine.sensors[k]?.value ?? null
const used = computed(() => v(`vol.${props.pool.id}.used`))
const lim = computed(() => fleet.limitFor(props.machine.id, props.machine.sensors[`vol.${props.pool.id}.pct`]))
const cap = (n: number | null) => { if (n === null) return DASH; const x = fmtCapacity(n); return `${x.n} ${x.u}` }
const members = computed(() => props.pool.diskIds.flatMap((id) => { const d = props.machine.disks.find((x) => x.id === id); return d ? [d] : [] }))
const raw = computed(() => members.value.reduce((a, d) => a + d.capacityBytes, 0))
const hot = computed(() => members.value.map((d) => ({ d, t: v(`disk.${d.id}.temp`) })).filter((x) => x.t !== null).sort((a, b) => b.t! - a.t!)[0])
const extra = computed(() => props.machine.volumes.filter((x) => x.note?.startsWith('SnapRAID')))
const sm = { passed: 'healthy', attention: 'warning', failed: 'critical', unavailable: 'unknown' } as const
</script>
<template>
  <section class="panel pool" :class="{ gone: !isLive(machine) }"><header><h2>{{ machine.name }}: {{ pool.label }}</h2><span class="sub">{{ TECH[pool.technology ?? 'lvm'] }} at <span class="mono">{{ pool.mount }}</span></span></header>
    <div class="body">
      <div class="big"><UtilisationBar tall :pct="v(`vol.${pool.id}.pct`)" :severity="severityOf(v(`vol.${pool.id}.pct`), lim)" :mark="lim?.warn ?? null" label="Pool fill" /><MetricValue :machine="machine" :k="`vol.${pool.id}.pct`" /></div>
      <dl class="fig"><div><dt>Pool capacity</dt><dd class="mono">{{ cap(pool.totalBytes) }}</dd></div><div><dt>Used</dt><dd class="mono">{{ cap(used) }}</dd></div><div><dt>Available</dt><dd class="mono">{{ used === null ? DASH : cap(pool.totalBytes - used) }}</dd></div><div><dt>Physical, {{ members.length }} {{ members.length === 1 ? 'disk' : 'disks' }}</dt><dd class="mono sub">{{ cap(raw) }}</dd></div><div v-if="hot"><dt>Hottest, {{ hot.d.bay ? bayName(hot.d.bay) : hot.d.label }}</dt><dd><TemperatureValue :machine="machine" :k="`disk.${hot.d.id}.temp`" :scale="false" /></dd></div></dl>
      <p v-if="pool.note" class="sub">{{ pool.note }}</p><p v-for="x in extra" :key="x.id" class="sub">{{ bayName(machine.disks.find((d) => d.id === x.diskIds[0])?.bay ?? null) }} is separate. {{ x.note }}</p>
      <ul v-if="members.length > 1" class="mem"><li v-for="d in members" :key="d.id"><RouterLink :to="{ name: 'disk', params: { machine: machine.id, disk: d.id } }"><span class="mono">{{ bayName(d.bay) }}</span> <span class="muted">{{ d.label }}</span></RouterLink><StatusIndicator :health="sm[d.smart]" :tip="d.smartDetail ?? `SMART ${d.smart}`" /><span class="track" :style="{ width: `${(d.capacityBytes / Math.max(...members.map((x) => x.capacityBytes))) * 100}%` }"><UtilisationBar tall :pct="v(`disk.${d.id}.used`) === null ? null : (v(`disk.${d.id}.used`)! / d.capacityBytes) * 100" :label="`${bayName(d.bay)} fill`" /></span><span class="mono s">{{ cap(v(`disk.${d.id}.used`)) }} / {{ cap(d.capacityBytes) }}</span><TemperatureValue :machine="machine" :k="`disk.${d.id}.temp`" /></li></ul>
    </div></section>
</template>
<style scoped lang="scss">.body { display: grid; gap: 12px; } .big { display: grid; grid-template-columns: 1fr auto; gap: 12px; align-items: center; font-size: var(--fs-l); :deep(.ub) { height: 14px; } } .fig { display: flex; flex-wrap: wrap; gap: 8px 32px; dt { font-size: var(--fs-s); color: var(--text-3); } dd { font-size: var(--fs-l); .tv { margin-left: -5px; } } } .mem { display: grid; gap: 2px; li { display: grid; grid-template-columns: 104px 12px minmax(60px, 1fr) 150px 62px; gap: 12px; align-items: center; min-height: 28px; } a:hover { text-decoration: underline; } .s { text-align: right; font-size: var(--fs-s); color: var(--text-2); } } .gone { border-style: dashed; dd, .mv { color: var(--off); } } @media (max-width: 700px) { .mem li { grid-template-columns: 96px 12px 1fr 62px; .s { display: none; } } }</style>
