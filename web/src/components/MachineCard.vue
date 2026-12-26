<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Activity, ArrowDown, ArrowLeft, ArrowRight, ArrowUp, BatteryCharging, BatteryMedium, ChevronsUpDown, Copy, EllipsisVertical, Eye, Grid3x3, Plug, Rows3, Wrench } from '@lucide/vue'
import type { Machine } from '@/telemetry/schema'
import { activeGpu, fansOf, hottestDisk, isLive, smartSummary, storageTotals, val } from '@/lib/derive'
import { AVAILABILITY, bayName, DASH, duration, fmtCapacity, fmtMemory, stamp } from '@/lib/format'
import { OS, ROLE } from '@/lib/icons'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { copy, useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs, type Density } from '@/stores/prefs'
import AlertRow from './AlertRow.vue'
import CoreGrid from './CoreGrid.vue'
import DiskBay from './DiskBay.vue'
import MenuButton, { type MenuItem } from './MenuButton.vue'
import MetricValue from './MetricValue.vue'
import Sparkline from './Sparkline.vue'
import StatusIndicator from './StatusIndicator.vue'
import StorageBar from './StorageBar.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
import { cpuBrand, gpuBrand, osBrand } from '@/lib/brands'
import BrandIcon from './BrandIcon.vue'

/**
 * Every card uses one column grid: label, value, meter, trace, detail, temperature.
 * Temperatures always sit in the last column, so they line up down the page.
 */
const props = defineProps<{ machine: Machine; density: Density; wide?: boolean; static?: boolean }>()
const fleet = useFleet(), prefs = usePrefs(), router = useRouter(), now = useNow(10_000)
const open = ref(false)
const m = computed(() => props.machine)
const live = computed(() => isLive(m.value))
const gpu = computed(() => m.value.gpus.find((g) => g.id === prefs.gpuChoice[m.value.id]) ?? activeGpu(m.value))
const cpuSpark = fleet.spark(props.machine.id, 'cpu.util')
const gpuSpark = computed(() => (gpu.value ? fleet.spark(props.machine.id, `${gpu.value.id}.util`).value : []))
const gpuTemp = computed(() => gpu.value && m.value.sensors[`${gpu.value.id}.temp`])
const totals = computed(() => storageTotals(m.value))
const hot = computed(() => hottestDisk(m.value))
const smart = computed(() => smartSummary(m.value))
const alerts = computed(() => fleet.alertsOf(m.value.id))
const fans = computed(() => fansOf(m.value))
const cap = (v: number | null) => { if (v === null) return DASH; const x = fmtCapacity(v); return `${x.n} ${x.u}` }
const mem = (v: number | null) => (v === null ? DASH : fmtMemory(v).n)
const totalSev = computed(() => { const p = m.value.volumes.find((v) => v.kind === 'pool'); return p ? severityOf(val(m.value, `vol.${p.id}.pct`), fleet.limits.pool) : null })
const age = computed(() => {
  const x = m.value
  if (!live.value) return x.lastSeenAt ? `${x.connectivity === 'stale' ? 'No update for' : 'Last seen'} ${duration(now.value - x.lastSeenAt)}${x.connectivity === 'stale' ? '' : ' ago'}` : 'Never seen'
  return x.bootedAt ? `Up ${duration(now.value - x.bootedAt)}` : DASH
})
const heatmap = computed(() => prefs.nasView === 'heat' || m.value.disks.length > 24)
const move = (d: -1 | 1) => { const ids = fleet.ordered.map((x) => x.id), i = ids.indexOf(m.value.id), j = i + d; if (j < 0 || j >= ids.length) return; [ids[i], ids[j]] = [ids[j]!, ids[i]!]; prefs.machineOrder = ids }
const menu = computed<MenuItem[]>(() => [
  { label: open.value ? 'Show less' : 'Show more here', icon: ChevronsUpDown, run: () => (open.value = !open.value) },
  { label: 'View history', icon: Activity, run: () => void router.push({ name: 'machine', params: { machine: m.value.id, tab: 'history' } }) },
  { label: 'Show only this machine', icon: Eye, run: () => (prefs.scope = `machine:${m.value.id}`) },
  { label: 'Copy IP address', icon: Copy, run: () => void copy(m.value.ip, 'IP address') },
  ...(m.value.connectivity === 'online' || m.value.connectivity === 'maintenance' ? [{ label: m.value.connectivity === 'maintenance' ? 'End maintenance' : 'Start maintenance', icon: Wrench, run: () => void fleet.provider().updateMachine(m.value.id, { connectivity: m.value.connectivity === 'maintenance' ? 'online' : 'maintenance' }) }] : []),
  { label: 'Move earlier', icon: ArrowLeft, run: () => move(-1), divider: true }, { label: 'Move later', icon: ArrowRight, run: () => move(1) },
  ...(m.value.bays && m.value.role === 'nas' ? [{ label: prefs.nasView === 'heat' ? 'Show disks as bays' : 'Show disks as heatmap', icon: prefs.nasView === 'heat' ? Rows3 : Grid3x3, run: () => (prefs.nasView = prefs.nasView === 'heat' ? 'bays' : 'heat'), divider: true }] : []),
])
const gpuMenu = computed<MenuItem[]>(() => m.value.gpus.map((g) => ({ label: g.short, hint: `${val(m.value, `${g.id}.util`) ?? DASH} %`, checked: g.id === gpu.value?.id, run: () => (prefs.gpuChoice = { ...prefs.gpuChoice, [m.value.id]: g.id }) })))
</script>
<template>
  <article class="mc" :class="[density, `h-${machine.health}`, { wide, fixed: props.static, unreachable: !live, maint: machine.connectivity === 'maintenance', open }]" :aria-label="machine.name">
    <header>
      <span class="ic" v-tip="ROLE[machine.role].label"><component :is="ROLE[machine.icon ?? machine.role].icon" /></span>
      <h2 class="clip"><RouterLink :to="{ name: 'machine', params: { machine: machine.id } }">{{ machine.name }}</RouterLink></h2>
      <span class="ic os" v-tip="machine.osVersion"><BrandIcon :brand="osBrand(machine)" :size="13"><component :is="OS[machine.os].icon" /></BrandIcon></span>
      <span class="age" :class="{ away: !live }">{{ age }}</span>
      <StatusIndicator :connectivity="machine.connectivity" :label="machine.connectivity !== 'online'" />
      <StatusIndicator v-if="live" :health="machine.health" :label="machine.health !== 'healthy'" :tip="machine.health === 'healthy' ? 'Healthy' : undefined" />
      <MenuButton v-if="!static" :items="menu" :label="`Actions for ${machine.name}`"><EllipsisVertical :size="15" /></MenuButton>
    </header>
    <p v-if="density === 'comfortable'" class="ident clip"><BrandIcon :brand="cpuBrand(machine.cpu.model)" :size="12" /> {{ machine.cpu.short }}, {{ machine.osVersion }}, <span class="mono">{{ machine.ip }}</span></p>
    <div class="body">
      <div class="rows">
        <div class="row">
          <span class="lb">CPU</span><MetricValue :machine="machine" k="cpu.util" :ch="3" /><UtilisationBar :pct="val(machine, 'cpu.util')" label="CPU load" />
          <span class="tr"><Sparkline :points="cpuSpark" label="CPU load" /></span>
          <span class="dt"><MetricValue :machine="machine" k="cpu.clock" /></span><TemperatureValue :machine="machine" k="cpu.temp" />
        </div>
        <div v-if="gpu" class="row">
          <span class="lb">GPU</span><MetricValue :machine="machine" :k="`${gpu.id}.util`" :ch="3" :reason="false" /><UtilisationBar :pct="val(machine, `${gpu.id}.util`)" :label="`${gpu.short} load`" />
          <span class="tr"><Sparkline :points="gpuSpark" :label="`${gpu.short} load`" /></span>
          <span class="dt mono"><template v-if="gpu.vramBytes">{{ mem(val(machine, `${gpu.id}.vram`)) }} / {{ mem(gpu.vramBytes) }} <i>GiB</i></template><template v-else><i>{{ machine.memory.unified ? 'Unified' : 'Shared' }}</i></template></span>
          <TemperatureValue :machine="machine" :k="`${gpu.id}.temp`" />
          <span class="nt clip"><MenuButton v-if="machine.gpus.length > 1 && !static" class="pickgpu" :items="gpuMenu" :label="`${gpu.short}, ${gpu.index + 1} of ${machine.gpus.length}, choose graphics adapter`"><BrandIcon :brand="gpuBrand(gpu.model)" :size="11" />{{ gpu.short }}, {{ gpu.index + 1 }} of {{ machine.gpus.length }}<ChevronsUpDown :size="11" /></MenuButton><template v-else><BrandIcon :brand="gpuBrand(gpu.model)" :size="11" /> {{ gpu.short }}<template v-if="machine.gpus.length > 1">, {{ gpu.index + 1 }} of {{ machine.gpus.length }}</template></template></span>
          <span class="nr">{{ gpuTemp && gpuTemp.availability !== 'ok' ? AVAILABILITY[gpuTemp.availability].label : '' }}</span>
        </div>
        <div v-else class="row"><span class="lb">GPU</span><span class="muted wide2">No graphics adapter</span></div>
        <div class="row">
          <span class="lb">RAM</span><MetricValue :machine="machine" k="mem.pct" :ch="3" /><UtilisationBar class="long" :pct="val(machine, 'mem.pct')" label="Memory load" />
          <span class="dt mono">{{ mem(val(machine, 'mem.used')) }} / {{ mem(machine.memory.totalBytes) }} <i>GiB</i></span>
        </div>
        <div class="row">
          <span class="lb">Disk</span><span class="mono pc" :class="totalSev">{{ totals.pct === null ? DASH : totals.pct.toFixed(0) }}<i>%</i></span><UtilisationBar class="long" :pct="totals.pct" :severity="totalSev" label="Storage used" />
          <span class="dt mono">{{ cap(totals.used).replace(/ (\w+)$/, (u) => (u === cap(totals.total).match(/ \w+$/)?.[0] ? '' : u)) }} / {{ cap(totals.total).split(' ')[0] }} <i>{{ cap(totals.total).split(' ')[1] }}</i></span>
          <TemperatureValue v-if="hot" :machine="machine" :k="hot.sensor.key" /><span v-else class="mono muted dash" v-tip="'No disk temperature available'">{{ DASH }}</span>
          <span class="nt clip">{{ machine.disks.length }} {{ machine.disks.length === 1 ? 'disk' : 'disks' }}, <span :class="smart.level">{{ smart.text }}</span></span>
          <span class="nr clip">{{ hot && machine.disks.length > 1 ? `Hottest: ${hot.disk.bay ? bayName(hot.disk.bay) : hot.disk.label}` : '' }}</span>
        </div>
        <div class="row net">
          <span class="lb">Net</span>
          <span class="nd"><span><ArrowDown class="ar" /><span class="sr">Download</span><MetricValue :machine="machine" k="net.down" :ch="4" /></span><span><ArrowUp class="ar" /><span class="sr">Upload</span><MetricValue :machine="machine" k="net.up" :ch="4" /></span></span>
          <span class="dt lbr">Board</span><TemperatureValue :machine="machine" k="board.temp" />
        </div>
        <p v-if="density === 'comfortable'" class="foot">
          <span v-for="f in fans.slice(0, 3)" :key="f.key" class="fan"><span class="muted">{{ f.label.replace(/ fan/i, '').replace('Drive cage', 'Cage').replace('Fan', 'Fan').replace(/^Case (front|rear)$/, (_, x) => (x === 'front' ? 'Front' : 'Rear')) }}</span> <MetricValue :machine="machine" :k="f.key" /></span>
          <span v-if="machine.battery" class="fan bat"><component :is="machine.battery.state === 'discharging' ? BatteryMedium : machine.battery.state === 'external' ? Plug : BatteryCharging" :size="13" /><MetricValue :machine="machine" k="bat.pct" /><span class="muted">{{ { external: 'on power', charging: 'charging', full: 'full', discharging: 'on battery' }[machine.battery.state] }}</span></span>
        </p>
      </div>
      <div v-if="machine.bays && machine.role === 'nas'" class="disks" :class="{ heat: heatmap }" :style="{ '--n': machine.bayLayout.length }">
        <DiskBay v-for="(id, i) in machine.bayLayout" :key="i" :machine="machine" :disk="machine.disks.find((d) => d.id === id) ?? null" :slot-no="i + 1" :variant="heatmap ? 'heat' : 'mini'" />
      </div>
    </div>
    <div v-if="open" class="more">
      <section><h3>Cores</h3><CoreGrid :machine="machine" /></section>
      <section><h3>Volumes</h3><StorageBar v-for="v in machine.volumes.filter((x) => !x.poolId)" :key="v.id" :machine="machine" :volume="v" /></section>
      <section v-if="machine.gpus.length > 1"><h3>Graphics adapters</h3><p v-for="g in machine.gpus" :key="g.id" class="g"><span class="clip"><BrandIcon :brand="gpuBrand(g.model)" /> {{ g.model }}</span><MetricValue :machine="machine" :k="`${g.id}.util`" /><TemperatureValue :machine="machine" :k="`${g.id}.temp`" :scale="false" /></p></section>
    </div>
    <footer v-if="!live && machine.lastSeenAt" class="last">Last known readings from <span class="mono">{{ stamp(machine.lastSeenAt, now) }}</span></footer>
    <footer v-else-if="alerts[0]" class="issue"><AlertRow :alert="alerts[0]" variant="line" /><RouterLink v-if="alerts.length > 1" class="moreal" :to="{ name: 'alerts', query: { machine: machine.id } }">+{{ alerts.length - 1 }} more</RouterLink></footer>
  </article>
</template>
<style scoped lang="scss">
.mc { display: flex; flex-direction: column; min-width: 0; background: var(--surface); border: 1px solid var(--line); border-radius: var(--r-l); container-type: inline-size; }
.h-critical { border-color: #b8494f; }
header { display: flex; align-items: center; gap: 8px; height: 34px; padding: 0 4px 0 12px; h2 { font-size: var(--fs-l); font-weight: 600; a:hover { text-decoration: underline; } } :deep(.btn) { padding: 0 5px; min-width: 26px; } }
.fixed header { padding-right: 12px; }
.ic svg { width: 16px; height: 16px; stroke-width: 1.6; color: var(--text-2); } .os svg { width: 13px; height: 13px; color: var(--text-3); }
.age { margin-left: auto; font-size: var(--fs-s); color: var(--text-3); white-space: nowrap; }
.ident { padding: 0 12px 4px; margin-top: -3px; color: var(--text-3); font-size: var(--fs-s); }
.body { display: grid; padding: 2px 8px 4px 12px; gap: 4px 20px; } .wide .body { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
.rows { display: grid; align-content: start; gap: 4px; min-width: 0; }
.row { display: grid; grid-template-columns: 34px 46px minmax(30px, 1fr) minmax(40px, 1.15fr) 112px 62px; align-items: center; column-gap: 10px; min-height: 27px; }
.lb { color: var(--text-2); } .long { grid-column: span 2; } .tr { height: 24px; }
.dt { text-align: right; white-space: nowrap; font-size: var(--fs-s); color: var(--text-2); i { font-style: normal; color: var(--text-3); font-size: .92em; } } .lbr { color: var(--text-3); font-family: var(--sans); }
.pc { display: flex; justify-content: flex-end; align-items: baseline; gap: 3px; font-weight: 500; i { font-style: normal; font-weight: 400; font-size: .85em; color: var(--text-3); } }
.dash { text-align: right; padding-right: 5px; } .wide2 { grid-column: 2 / -1; }
.nt, .nr { font-size: var(--fs-xs); color: var(--text-3); line-height: 14px; } .nt { grid-column: 2 / 5; } .nt, .nr { height: 14px; } .nr { grid-column: 5 / 7; text-align: right; padding-right: 5px; }
.nt :deep(.warning) { color: var(--warn); } .healthy, .unknown { color: inherit; } .nt .critical { color: var(--crit); }
:deep(.pickgpu) { height: 14px !important; min-width: 0 !important; padding: 0 4px !important; margin-left: -4px; font-size: inherit; gap: 3px; color: var(--text-3); }
.nd { grid-column: 2 / 5; display: flex; gap: 18px; padding-left: 0; > span { display: inline-flex; align-items: center; gap: 4px; } } .ar { width: 12px; height: 12px; color: var(--text-3); }
.foot { display: flex; flex-wrap: wrap; gap: 2px 14px; padding: 3px 5px 0 0; font-size: var(--fs-s); min-height: 20px; } .fan { display: inline-flex; align-items: center; gap: 5px; white-space: nowrap; } .bat { color: var(--text-2); }
.disks { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); grid-auto-rows: minmax(40px, 1fr); gap: 5px; padding: 2px 4px 4px 0; } .heat.disks { grid-template-columns: repeat(auto-fill, minmax(74px, 1fr)); grid-auto-rows: minmax(26px, 44px); align-content: start; }
footer { margin-top: auto; min-height: 28px; display: flex; align-items: center; gap: 8px; padding: 0 12px; border-top: 1px solid var(--line); font-size: var(--fs-s); }
.issue { background: var(--warn-soft); } .h-critical .issue { background: var(--crit-soft); } .issue > :first-child { flex: 1; min-width: 0; } .moreal { color: var(--text); white-space: nowrap; &:hover { text-decoration: underline; } }
.issue { border-radius: 0 0 7px 7px; }
.last { color: var(--text-2); }
/* Compact: one line per row, no secondary notes */
.compact { header { height: 30px; } .rows { gap: 1px; } .row { min-height: 25px; grid-template-columns: 34px 44px minmax(24px, 1fr) minmax(30px, 1fr) 100px 62px; column-gap: 8px; } .nt, .nr { display: none; } .tr { height: 18px; } footer { min-height: 25px; } .disks { gap: 4px; grid-auto-rows: minmax(34px, 1fr); :deep(.bay.mini) { min-height: 34px; padding: 3px 6px; gap: 3px; } } }
/* Unreachable: values stay readable but lose every live cue */
.unreachable { border-style: dashed; background: transparent; h2, .lb, :deep(b), .dt, .pc { color: var(--off); font-weight: 400; } h2 { font-weight: 600; } .age.away { font-weight: 400; color: var(--text-2); } :deep(.fill), :deep(.sp) { opacity: .4; filter: grayscale(1); } :deep(.tv) { background: none; color: var(--off); } }
.maint { border-color: #6f5f96; }
.more { display: grid; gap: 14px; padding: 10px 12px 12px; border-top: 1px solid var(--line); section { display: grid; gap: 8px; } h3 { font-size: var(--fs-s); color: var(--text-2); font-weight: 500; } .g { display: grid; grid-template-columns: 1fr auto auto; gap: 12px; align-items: center; } }
.wide .more { grid-template-columns: 1fr 1fr; align-items: start; }
@container (max-width: 400px) { .row, .compact .row { grid-template-columns: 32px 44px minmax(20px, 1fr) 100px 60px; column-gap: 7px; } .tr { display: none; } .long { grid-column: auto; } .nt { grid-column: 2 / 4; } .nr { grid-column: 4 / 6; } .nd { grid-column: 2 / 4; gap: 4px; flex-wrap: wrap; } .age { font-size: var(--fs-xs); } .net .lbr { font-size: var(--fs-s); } }
</style>
