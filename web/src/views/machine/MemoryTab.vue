<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import type { Range } from '@/lib/ranges'
import HistoryChart from '@/components/HistoryChart.vue'
import MetricValue from '@/components/MetricValue.vue'
const props = defineProps<{ machine: Machine; range: Range }>()
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const zoom = (a: number, b: number) => emit('zoom', a, b)
const id = (k: string) => `${props.machine.id}/${k}`
import { computed } from 'vue'
import { DASH, fmtMemory } from '@/lib/format'
import { val } from '@/lib/derive'
const mem = computed(() => props.machine.memory)
const used = computed(() => val(props.machine, 'mem.used')), cached = computed(() => val(props.machine, 'mem.cached'))
const g = (v: number | null) => (v === null ? DASH : `${fmtMemory(v).n} GiB`)
const pct = (v: number | null) => `${((v ?? 0) / mem.value.totalBytes) * 100}%`
</script>
<template>
  <section class="panel"><dl class="stats"><div><dt>Installed</dt><dd class="mono">{{ g(mem.totalBytes) }}</dd></div><div><dt>Used</dt><dd><MetricValue :machine="machine" k="mem.used" /></dd></div><div><dt>Available</dt><dd class="mono">{{ used === null ? DASH : g(mem.totalBytes - used) }}</dd></div><div><dt>Cached</dt><dd><MetricValue :machine="machine" k="mem.cached" /></dd></div><div><dt>{{ machine.os === 'windows' ? 'Page file' : 'Swap' }}</dt><dd class="mono"><MetricValue :machine="machine" k="mem.swap" :unit="false" />&nbsp;<span class="muted sm">/ {{ g(mem.swapBytes) }}</span></dd></div><div><dt>Type</dt><dd class="ty">{{ mem.type }}</dd></div></dl>
    <div class="body"><div class="seg2" role="img" :aria-label="`Used ${g(used)}, cached ${g(cached)}, of ${g(mem.totalBytes)}`"><span class="u" :style="{ width: pct(used) }" /><span class="c" :style="{ width: pct(cached) }" /></div><p class="key sub"><span><i class="u" />Used</span><span><i class="c" />Cached, released when needed</span><span><i class="f" />Free</span></p><p v-if="mem.unified" class="sub">Unified memory: the processor and graphics share this pool, so there is no separate VRAM figure.</p></div></section>
  <div class="two">
    <section class="panel chart"><HistoryChart title="Memory load" quantity="percent" :traces="[{ id: id('mem.pct'), label: 'Used' }]" :range="range" tools @zoom="zoom" /></section>
    <section class="panel"><header><h2>{{ mem.unified ? 'Package' : 'Modules' }}</h2></header><table class="mods"><thead><tr><th>Slot</th><th>Size</th><th>Speed</th><th>Part</th></tr></thead><tbody><tr v-if="!mem.modules.length"><td colspan="4" class="muted">The agent cannot read the modules on this computer.</td></tr><tr v-for="x in mem.modules" :key="x.slot" :class="{ muted: x.bytes === null }"><td>{{ x.slot }}</td><td class="mono">{{ x.bytes === null ? 'Empty' : g(x.bytes) }}</td><td class="mono">{{ x.speed ? `${x.speed} MT/s` : DASH }}</td><td class="mono">{{ x.part ?? DASH }}</td></tr></tbody></table></section>
  </div>
</template>
<style scoped lang="scss">@use './shared.scss'; .sm { font-size: var(--fs-s); white-space: nowrap; } .ty { font-size: var(--fs-m) !important; } .seg2 { display: flex; gap: 2px; height: 14px; background: var(--track); border-radius: 2px; overflow: clip; } .u { background: var(--meter); } .c { background: #465a72; } .f { background: var(--track); } .key { display: flex; flex-wrap: wrap; gap: 16px; margin-top: 8px; font-size: var(--fs-s); span { display: flex; align-items: center; gap: 6px; } i { width: 10px; height: 10px; border-radius: 2px; } + p { margin-top: 8px; } }
.mods { width: 100%; border-collapse: collapse; th, td { text-align: left; padding: 6px 12px; border-bottom: 1px solid var(--line); font-weight: 400; } th { color: var(--text-3); font-size: var(--fs-s); } tr:last-child td { border: 0; } }</style>
