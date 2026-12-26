<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { LogOut, Settings2 } from '@lucide/vue'
import { isLive } from '@/lib/derive'
import { clock, day } from '@/lib/format'
import { rem, useNow, useWidth } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs, type MonitorView, type Panel } from '@/stores/prefs'
import AlertRow from '@/components/AlertRow.vue'
import BrandMark from '@/components/BrandMark.vue'
import ConnectionBanner from '@/components/ConnectionBanner.vue'
import DriveRack from '@/components/DriveRack.vue'
import EmptyState from '@/components/EmptyState.vue'
import MachineCard from '@/components/MachineCard.vue'
import MachineTable from '@/components/MachineTable.vue'
import PoolPanel from '@/components/PoolPanel.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import ThermalMatrix from '@/components/ThermalMatrix.vue'

const fleet = useFleet(), prefs = usePrefs(), router = useRouter(), now = useNow(1000)
const root = ref<HTMLElement | null>(null), stage = ref<HTMLElement | null>(null), dlg = ref<HTMLDialogElement | null>(null)
const { width, height } = useWidth(stage)
const VIEWS: Record<MonitorView, string> = { machines: 'All machines', thermal: 'Temperatures', storage: 'Storage', selected: 'Selected machines', custom: 'Custom layout' }
const PANELS: Record<Panel, string> = { machines: 'Machine cards', table: 'Comparison table', thermal: 'Thermal matrix', racks: 'Drive bays', pools: 'Storage pools', alerts: 'Active alerts' }
const mon = computed(() => prefs.monitor)
const chosen = computed(() => (mon.value.view === 'selected' ? fleet.ordered.filter((m) => mon.value.selected.includes(m.id)) : fleet.ordered))
const panels = computed<Panel[]>(() => ({ machines: ['machines'], thermal: ['thermal', 'alerts'], storage: ['racks', 'pools'], selected: ['machines'], custom: mon.value.panels }[mon.value.view] as Panel[]))
const NAS = (m: (typeof chosen.value)[number]) => m.role === 'nas' && !!m.bays
/**
 * Fills the screen: tries each column count and keeps the one that lets cards
 * be drawn largest without scrolling. Card sizes below are their natural minimums.
 */
const fit = computed(() => {
  const k = rem(), W = width.value, H = height.value, small = mon.value.density === 'compact'
  const w = (small ? 462 : 500) * k, h = (small ? 232 : 300) * k
  let best = { cols: 1, zoom: 0 }
  for (let cols = 1; cols <= 8; cols++) {
    const cells = chosen.value.reduce((n, m) => n + (NAS(m) && cols > 1 ? 2 : 1), 0)
    const zoom = Math.min(W / (cols * w), panels.value.length > 1 ? 1 : H / (Math.ceil(cells / cols) * h), 2.2)
    if (zoom > best.zoom) best = { cols, zoom }
  }
  const used = chosen.value.reduce((n, m) => n + (NAS(m) && best.cols > 1 ? 2 : 1), 0)
  return { cols: best.cols, zoom: Math.max(0.85, best.zoom), spare: (best.cols - (used % best.cols)) % best.cols }
})
const wide = (m: (typeof chosen.value)[number]) => NAS(m) && fit.value.cols > 1
const racks = computed(() => fleet.ordered.filter((m) => m.bays))
const pools = computed(() => fleet.ordered.flatMap((m) => m.volumes.filter((v) => v.kind === 'pool' && v.diskIds.length > 1).map((v) => ({ m, v }))))
const online = computed(() => fleet.machines.filter(isLive).length)

// Controls hide after four idle seconds. Alerts, link state and clock never do.
const active = ref(true); let idle = 0
const wake = () => { active.value = true; clearTimeout(idle); idle = window.setTimeout(() => { if (!dlg.value?.open && !root.value?.querySelector('.ctl :focus-visible')) active.value = false }, 4000) }
let rot = 0
const plan = () => { clearInterval(rot); if (mon.value.rotate) rot = window.setInterval(() => { if (dlg.value?.open) return; const seq: MonitorView[] = ['machines', 'thermal', 'storage']; mon.value.view = seq[(seq.indexOf(mon.value.view) + 1) % seq.length]! }, Math.max(10, mon.value.rotateSeconds) * 1000) }
watch(() => [mon.value.rotate, mon.value.rotateSeconds], plan)
const leave = () => { if (document.fullscreenElement) void document.exitFullscreen().catch(() => undefined); void router.push({ name: 'overview' }) }
const key = (e: KeyboardEvent) => { wake(); if (e.key === 'Escape' && !dlg.value?.open) leave() }
let entered = false
const fsc = () => { if (document.fullscreenElement) entered = true; else if (entered) leave() }
let lock: { release(): Promise<void> } | null = null
onMounted(() => {
  document.documentElement.requestFullscreen?.().catch(() => undefined)
  navigator.wakeLock?.request('screen').then((l) => (lock = l)).catch(() => undefined)
  for (const e of ['pointermove', 'pointerdown', 'focusin']) addEventListener(e, wake)
  addEventListener('keydown', key); document.addEventListener('fullscreenchange', fsc); wake(); plan()
})
onBeforeUnmount(() => { for (const e of ['pointermove', 'pointerdown', 'focusin']) removeEventListener(e, wake); removeEventListener('keydown', key); document.removeEventListener('fullscreenchange', fsc); clearTimeout(idle); clearInterval(rot); void lock?.release().catch(() => undefined) })
const flip = <T,>(l: T[], x: T) => (l.includes(x) ? l.filter((y) => y !== x) : [...l, x])
const shift = (i: number, d: number) => { const ids = fleet.ordered.map((m) => m.id), j = i + d; if (j < 0 || j >= ids.length) return; [ids[i], ids[j]] = [ids[j]!, ids[i]!]; prefs.machineOrder = ids }
</script>
<template>
  <div ref="root" class="mon" :class="{ idle: !active }">
    <header class="mt"><BrandMark :size="24" /><h1 class="sr">Sentinel monitor</h1>
      <span class="st"><b class="mono">{{ online }}</b><span class="sub">of</span><b class="mono">{{ fleet.machines.length }}</b><span class="sub">reachable</span></span>
      <span class="al" :class="{ c: fleet.criticals.length }"><StatusIndicator :health="fleet.criticals.length ? 'critical' : 'healthy'" tip="" /><b class="mono">{{ fleet.criticals.length }}</b> critical</span>
      <span class="al" :class="{ w: fleet.warnings.length }"><StatusIndicator :health="fleet.warnings.length ? 'warning' : 'healthy'" tip="" /><b class="mono">{{ fleet.warnings.length }}</b> warnings</span>
      <AlertRow v-if="fleet.criticals[0]" class="first" :alert="fleet.criticals[0]" variant="line" show-machine />
      <span class="gap" />
      <nav class="ctl seg" aria-label="Monitor view"><button v-for="(l, k) in VIEWS" :key="k" type="button" :aria-pressed="mon.view === k" @click="mon.view = k">{{ l }}</button></nav>
      <button type="button" class="ctl btn" @click="dlg?.showModal()"><Settings2 :size="14" />Set up</button>
      <span class="lk" :class="fleet.link"><StatusIndicator :connectivity="fleet.link === 'live' ? 'online' : fleet.link === 'lost' ? 'offline' : 'pending'" tip="" />{{ fleet.link === 'live' ? 'Live' : 'Frozen' }}</span>
      <time v-if="mon.clock" class="mono clk"><span class="sub">{{ day(now) }}</span> {{ clock(now) }}</time>
      <button type="button" class="btn exit" @click="leave"><LogOut :size="14" />Exit</button></header>
    <ConnectionBanner />
    <main ref="stage" :class="{ frozen: fleet.link === 'lost', multi: panels.length > 1 }">
      <template v-for="p in panels" :key="p">
        <template v-if="p === 'machines'">
          <EmptyState v-if="!chosen.length" title="No machines selected" text="Choose which machines appear in this view."><button type="button" class="btn" @click="dlg?.showModal()">Choose machines</button></EmptyState>
          <div v-else-if="chosen.length > 12" class="panel tb"><MachineTable :machines="chosen" hide-tools table-id="monitor" /></div>
          <div v-else-if="width" class="cards" :style="{ '--cols': fit.cols, zoom: fit.zoom, ...(fit.cols === 1 && chosen.length > 1 ? { gridAutoRows: 'auto' } : {}) }"><MachineCard v-for="m in chosen" :key="m.id" :machine="m" :density="mon.density" static :wide="wide(m)" :style="wide(m) ? { gridColumn: 'span 2' } : undefined" />
            <section v-if="fit.spare && panels.length === 1" class="panel sp" :style="{ gridColumn: `span ${fit.spare}` }"><header><h2>Active alerts</h2></header><div class="body"><AlertRow v-for="a in fleet.open.slice(0, 7)" :key="a.id" :alert="a" variant="line" show-machine /><p v-if="!fleet.open.length" class="sub">None. Every reading is within its limits.</p></div></section></div>
        </template>
        <div v-else-if="p === 'table'" class="panel tb"><MachineTable :machines="fleet.ordered" hide-tools table-id="monitor" /></div>
        <section v-else-if="p === 'thermal'" class="panel th"><ThermalMatrix :machines="fleet.ordered" mode="limits" disk-sort="bay" plain /></section>
        <div v-else-if="p === 'racks'" class="rk"><section v-for="m in racks" :key="m.id" class="panel" :style="{ flexGrow: m.bays!.columns }"><header><h2>{{ m.name }}</h2></header><div class="body"><DriveRack :machine="m" /></div></section></div>
        <div v-else-if="p === 'pools'" class="pl"><PoolPanel v-for="x in pools" :key="x.m.id + x.v.id" :machine="x.m" :pool="x.v" /></div>
        <section v-else class="panel"><header><h2>Active alerts</h2></header><div class="body"><AlertRow v-for="a in fleet.open" :key="a.id" :alert="a" variant="line" show-machine /><p v-if="!fleet.open.length" class="sub">None. Every reading is within its limits.</p></div></section>
      </template>
    </main>
    <dialog ref="dlg" class="dg" aria-labelledby="dgt"><form method="dialog"><h2 id="dgt">Monitor setup</h2>
      <div class="opts"><label class="check"><input v-model="mon.clock" type="checkbox" />Show clock</label><label class="check"><input type="checkbox" :checked="mon.density === 'comfortable'" @change="mon.density = mon.density === 'compact' ? 'comfortable' : 'compact'" />Larger cards</label><label class="check"><input v-model="mon.rotate" type="checkbox" />Rotate views every</label><label><input v-model.number="mon.rotateSeconds" class="field n mono" type="number" min="10" max="600" aria-label="Seconds per view" /> seconds</label></div>
      <div class="cl2"><fieldset><legend>Machines and their order</legend><ul><li v-for="(m, i) in fleet.ordered" :key="m.id"><label class="check"><input type="checkbox" :checked="mon.selected.includes(m.id)" @change="mon.selected = flip(mon.selected, m.id)" />{{ m.name }}</label><span><button type="button" class="btn quiet" :aria-label="`Move ${m.name} earlier`" :disabled="i === 0" @click="shift(i, -1)">↑</button><button type="button" class="btn quiet" :aria-label="`Move ${m.name} later`" :disabled="i === fleet.ordered.length - 1" @click="shift(i, 1)">↓</button></span></li></ul><p class="muted">Ticked machines appear in Selected machines. Order applies everywhere.</p></fieldset>
        <fieldset><legend>Custom layout</legend><label v-for="(l, k) in PANELS" :key="k" class="check"><input type="checkbox" :checked="mon.panels.includes(k)" @change="mon.panels = flip(mon.panels, k)" />{{ l }}</label><p class="muted">Panels stack in the order you tick them.</p></fieldset></div>
      <button class="btn primary">Done</button></form></dialog>
  </div>
</template>
<style scoped lang="scss">
.mon { min-height: 100dvh; display: flex; flex-direction: column; background: var(--bg); } .idle { cursor: none; .ctl { visibility: hidden; opacity: 0; } }
.mt { display: flex; align-items: center; gap: 14px; height: 40px; padding: 0 12px; border-bottom: 1px solid var(--line); background: var(--nav); white-space: nowrap; b { font-weight: 600; } } .st, .al, .lk { display: flex; align-items: center; gap: 6px; } .al { color: var(--text-2); } .al.c { padding: 2px 9px; background: var(--crit-solid); color: #fff; border-radius: var(--r-s); :deep(.st) { color: #fff; } } .al.w { color: var(--warn); } .gap { flex: 1; } .ctl { transition: opacity var(--t); } .clk { min-width: 15ch; text-align: right; font-size: var(--fs-l); .sub { font-size: var(--fs-s); } } .lk.lost { color: var(--warn); } .first { flex: 0 1 auto; min-width: 0; color: var(--text); }
main { flex: 1; display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; padding: 10px 12px; min-width: 0; align-content: stretch; } main.multi { align-content: start; } .frozen { filter: saturate(.25); }
.cards { display: grid; grid-template-columns: repeat(var(--cols), minmax(0, 1fr)); grid-auto-flow: dense; grid-auto-rows: 1fr; gap: 10px; } .multi .cards { grid-auto-rows: auto; } .sp { min-width: 0; overflow: hidden; } .tb { overflow: clip; align-self: start; } .rk { display: flex; flex-wrap: wrap; gap: 10px; align-items: flex-start; > * { flex: 1 1 420px; } } .pl { display: grid; gap: 10px; } .th { align-self: start; zoom: 1.2; :deep(.c) { height: 40px; font-size: var(--fs-l); } :deep(.dk) { width: 88px; } }
.dg { width: min(720px, calc(100vw - 24px)); padding: 16px; border: 1px solid #3a5170; border-radius: var(--r-l); background: var(--surface-2); color: inherit; &::backdrop { background: rgb(1 4 14 / 72%); } form { display: grid; gap: 14px; } fieldset { border: 0; padding: 0; margin: 0; display: grid; gap: 4px; align-content: start; } legend { font-weight: 600; margin-bottom: 6px; } .btn.primary { justify-self: end; } } .opts { display: flex; flex-wrap: wrap; gap: 8px 20px; align-items: center; } .n { width: 64px; } .cl2 { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; li { display: flex; justify-content: space-between; } ul { max-height: 40vh; overflow: auto; } p { font-size: var(--fs-s); } }
@media (max-width: 1500px) { .first { display: none; } } @media (max-width: 1100px) { .mt { flex-wrap: wrap; height: auto; padding: 6px 12px; gap: 8px; } .ctl.seg { order: 9; overflow-x: auto; max-width: 100%; } .idle .ctl { display: none; } .cl2 { grid-template-columns: 1fr; } }
</style>
