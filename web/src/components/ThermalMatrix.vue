<script setup lang="ts">
import { computed } from 'vue'
import type { Disk, Machine } from '@/telemetry/schema'
import { activeGpu, deviations, isLive } from '@/lib/derive'
import { AVAILABILITY, DASH } from '@/lib/format'
import { ROLE } from '@/lib/icons'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import SeverityGlyph from './SeverityGlyph.vue'

/**
 * Machines by component. In `limits` mode shade means "share of the way to
 * this sensor's own warning limit". In `relative` mode it means "distance
 * from the median of similar parts": disks against disks in the same machine,
 * processors against processors.
 */
const props = defineProps<{ machines: Machine[]; mode: 'limits' | 'relative'; diskSort: 'bay' | 'temp'; selected?: string[]; plain?: boolean }>()
const emit = defineEmits<{ toggle: [id: string] }>()
const fleet = useFleet()
const COLS = [{ key: 'cpu', label: 'CPU' }, { key: 'gpu', label: 'GPU' }, { key: 'hot', label: 'GPU hotspot' }, { key: 'vram', label: 'GPU memory' }, { key: 'board', label: 'Board' }, { key: 'vrm', label: 'VRM' }] as const
const keyOf = (m: Machine, c: (typeof COLS)[number]['key']) => { const g = activeGpu(m)?.id; return { cpu: 'cpu.temp', gpu: `${g}.temp`, hot: `${g}.hotspot`, vram: `${g}.memtemp`, board: 'board.temp', vrm: 'board.vrm' }[c] }
interface Cell { id: string; m: Machine; k: string; v: number | null; label: string; short?: string; delta: number | null; outlier: boolean; note: string }
const groups = computed(() => {
  const by = new Map<string, Machine[]>()
  for (const m of props.machines) by.set(m.group, [...(by.get(m.group) ?? []), m])
  return [...by]
})
const value = (m: Machine, k: string) => m.sensors[k]?.value ?? null
const colDev = computed(() => Object.fromEntries(COLS.map((c) => { const live = props.machines.filter(isLive); const d = deviations(live.map((m) => value(m, keyOf(m, c.key)))); return [c.key, new Map(live.map((m, i) => [m.id, d.items[i]]))] })))
function cell(m: Machine, k: string, dev: { delta: number; outlier: boolean } | null | undefined): Cell {
  const s = m.sensors[k]
  return { id: `${m.id}/${k}`, m, k, v: s?.value ?? null, label: s?.label ?? '', delta: dev?.delta ?? null, outlier: dev?.outlier ?? false, note: !s ? 'Not present' : s.availability !== 'ok' ? AVAILABILITY[s.availability].label : 'No reading' }
}
function disks(m: Machine): (Cell & { d: Disk })[] {
  const list = [...m.disks].sort((a, b) => (props.diskSort === 'temp' ? (value(m, `disk.${b.id}.temp`) ?? -1) - (value(m, `disk.${a.id}.temp`) ?? -1) : (a.bay ?? 99) - (b.bay ?? 99)))
  const out: (Cell & { d: Disk })[] = []
  for (const d of list) {
    const peers = m.disks.filter((x) => x.kind === d.kind)
    const dv = deviations(peers.map((x) => value(m, `disk.${x.id}.temp`)))
    out.push({ ...cell(m, `disk.${d.id}.temp`, peers.length >= 3 ? dv.items[peers.indexOf(d)] : null), short: d.bay ? String(d.bay).padStart(2, '0') : d.label, d })
  }
  return out
}
const lim = (c: Cell) => fleet.limitFor(c.m.id, c.m.sensors[c.k])
const sev = (c: Cell) => (isLive(c.m) ? severityOf(c.v, lim(c)) : null)
function paint(c: Cell) {
  if (c.v === null || !isLive(c.m)) return undefined
  if (props.mode === 'relative') {
    if (c.delta === null) return undefined
    const a = Math.min(1, Math.abs(c.delta) / 12)
    return { background: `color-mix(in oklab, var(--surface-2), ${c.delta > 0 ? '#c2683a' : '#2f6db5'} ${Math.round(a * 85)}%)` }
  }
  const l = lim(c); if (!l || sev(c)) return undefined
  return { background: `color-mix(in oklab, var(--surface-2), #1b6d9c ${Math.round(Math.max(0, Math.min(1, (c.v - 25) / (l.warn - 25))) * 70)}%)` }
}
const tip = (c: Cell) => { const l = lim(c); return c.v === null ? `${c.label || 'No sensor'}\n${c.note}` : `${c.m.name}, ${c.label}\n${c.v.toFixed(1)} °C` + (l ? `, warns at ${l.warn} °C` : '') + (c.delta === null ? '' : `\n${c.delta >= 0 ? '+' : ''}${c.delta.toFixed(1)} °C against similar parts${c.outlier ? ', outlier' : ''}`) }
const face = (c: Cell) => (c.v === null ? DASH : props.mode === 'relative' && c.delta !== null ? `${c.delta >= 0 ? '+' : '−'}${Math.abs(c.delta).toFixed(1)}` : `${c.v.toFixed(0)}°`)
</script>
<template>
  <div class="tm" tabindex="0" role="region" aria-label="Thermal matrix"><table><caption class="sr">Temperatures in degrees Celsius by machine and component</caption>
    <thead><tr><th scope="col">Machine</th><th v-for="c in COLS" :key="c.key" scope="col">{{ c.label }}</th><th scope="col" class="d">Disks</th></tr></thead>
    <tbody v-for="[g, ms] in groups" :key="g"><tr class="grp"><th :colspan="COLS.length + 2" scope="rowgroup">{{ g }}</th></tr>
      <tr v-for="m in ms" :key="m.id" :class="{ away: !isLive(m) }"><th scope="row"><RouterLink :to="{ name: 'machine', params: { machine: m.id, tab: 'sensors' } }"><component :is="ROLE[m.icon ?? m.role].icon" class="i" /><span class="clip">{{ m.name }}</span></RouterLink><span v-if="!isLive(m)" class="muted off">{{ m.connectivity }}</span></th>
        <td v-for="c in COLS" :key="c.key"><component :is="plain ? 'span' : 'button'" v-for="x in [cell(m, keyOf(m, c.key), colDev[c.key]!.get(m.id))]" :key="x.id" :type="plain ? undefined : 'button'" class="c mono" :class="[mode === 'limits' ? sev(x) : x.outlier ? 'out' : '', { none: x.v === null, sel: selected?.includes(x.id) }]" :style="paint(x)" :aria-pressed="plain || x.v === null ? undefined : selected?.includes(x.id) ?? false" :aria-disabled="x.v === null" v-tip="tip(x)" @click="!plain && x.v !== null && emit('toggle', x.id)"><SeverityGlyph :severity="mode === 'limits' ? sev(x) : null" /><span aria-hidden="true">{{ face(x) }}</span><span class="sr">{{ tip(x) }}</span></component></td>
        <td class="d"><span class="ds"><component :is="plain ? 'span' : 'button'" v-for="x in disks(m)" :key="x.id" :type="plain ? undefined : 'button'" class="c mono dk" :class="[{ lab: x.d.bay === null }, mode === 'limits' ? sev(x) : x.outlier ? 'out' : '', { none: x.v === null, sel: selected?.includes(x.id) }]" :style="paint(x)" :aria-pressed="plain || x.v === null ? undefined : selected?.includes(x.id) ?? false" :aria-disabled="x.v === null" v-tip="tip(x)" @click="!plain && x.v !== null && emit('toggle', x.id)"><i aria-hidden="true">{{ x.short }}</i><SeverityGlyph :severity="mode === 'limits' ? sev(x) : null" /><span aria-hidden="true">{{ face(x) }}</span><span class="sr">{{ tip(x) }}</span></component></span></td></tr></tbody></table></div>
</template>
<style scoped lang="scss">
.tm { position: relative; overflow-x: auto; } table { width: 100%; border-collapse: separate; border-spacing: 0 3px; padding: 0 10px 6px; }
thead th { font-size: var(--fs-s); font-weight: 400; color: var(--text-3); text-align: center; padding: 6px 4px 2px; white-space: nowrap; &:first-child, &.d { text-align: left; } } th.d, td.d { padding-left: 16px; }
.grp th { text-align: left; font-size: var(--fs-s); font-weight: 500; color: var(--text-2); padding: 6px 0 0; }
tbody th { white-space: nowrap; text-align: left; font-weight: 500; padding-right: 14px; a { display: inline-flex; align-items: center; gap: 8px; max-width: 170px; vertical-align: middle; &:hover { text-decoration: underline; } } .i { width: 14px; height: 14px; color: var(--text-3); } .off { font-weight: 400; margin-left: 8px; font-size: var(--fs-s); } }
td { padding: 0 2px; }
.c { display: flex; align-items: center; justify-content: center; gap: 4px; width: 100%; min-width: 64px; height: 30px; border-radius: 3px; background: var(--surface-2); font-weight: 500; color: var(--text); white-space: nowrap; i { font-style: normal; font-weight: 400; color: var(--text-2); font-size: var(--fs-xs); margin-right: auto; } }
.dk.lab { width: auto; } .dk { width: 74px; min-width: 0; padding: 0 7px; } .ds { display: flex; flex-wrap: wrap; gap: 3px; } button.c:not(.none):hover { box-shadow: inset 0 0 0 1px var(--text-2); }
@media (max-width: 1000px) { .ds { min-width: 460px; } }
.none { background: none; border: 1px dashed var(--line); color: var(--text-3); cursor: default; } .sel { box-shadow: inset 0 0 0 2px var(--accent); }
.c.warning { background: var(--warn); color: #1c1503; i { color: inherit; } } .c.critical { background: var(--crit-solid); color: #fff; i { color: inherit; } } .out { box-shadow: inset 0 0 0 2px #ffb38a; } .out.sel { box-shadow: inset 0 0 0 2px var(--accent), 0 0 0 2px #ffb38a; }
.away { th a, .c { color: var(--off); } .c { background: none; border: 1px solid var(--line); } }
</style>
