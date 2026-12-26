<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import type { Range } from '@/lib/ranges'
import { useFleet } from '@/stores/fleet'
import HistoryChart from '@/components/HistoryChart.vue'
import MetricValue from '@/components/MetricValue.vue'
import TemperatureValue from '@/components/TemperatureValue.vue'
const props = defineProps<{ machine: Machine; range: Range }>()
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const zoom = (a: number, b: number) => emit('zoom', a, b)
const fleet = useFleet(), id = (k: string) => `${props.machine.id}/${k}`, lim = (k: string) => fleet.limitFor(props.machine.id, props.machine.sensors[k])
const has = (k: string) => props.machine.sensors[k]?.availability === 'ok'
import { fmtMemory } from '@/lib/format'
import { val } from '@/lib/derive'
import UtilisationBar from '@/components/UtilisationBar.vue'
import EmptyState from '@/components/EmptyState.vue'
import { gpuBrand } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'
const vram = (g: string, total: number | null) => { const v = val(props.machine, `${g}.vram`); return v === null || !total ? null : (v / total) * 100 }
</script>
<template>
  <EmptyState v-if="!machine.gpus.length" title="No graphics adapter found" />
  <section v-for="g in machine.gpus" :key="g.id" class="panel ad">
    <header><BrandIcon :brand="gpuBrand(g.model)" :size="18" /><h2>{{ g.model }}</h2><span class="sub">Adapter {{ g.index + 1 }} of {{ machine.gpus.length }}, {{ g.kind }}, driver <span class="mono">{{ g.driver }}</span></span></header>
    <dl class="stats"><div><dt>Load</dt><dd><MetricValue :machine="machine" :k="`${g.id}.util`" /></dd></div><div><dt>Core</dt><dd><TemperatureValue :machine="machine" :k="`${g.id}.temp`" /></dd></div><div><dt>Hotspot</dt><dd><TemperatureValue :machine="machine" :k="`${g.id}.hotspot`" /></dd></div><div><dt>Memory chips</dt><dd><TemperatureValue :machine="machine" :k="`${g.id}.memtemp`" /></dd></div>
      <div><dt>Core clock</dt><dd><MetricValue :machine="machine" :k="`${g.id}.clock`" /></dd></div><div><dt>Memory clock</dt><dd><MetricValue :machine="machine" :k="`${g.id}.memclock`" /></dd></div><div><dt>Power</dt><dd><MetricValue :machine="machine" :k="`${g.id}.power`" /></dd></div><div><dt>Fan</dt><dd><MetricValue :machine="machine" :k="`${g.id}.fan`" /></dd></div></dl>
    <div class="body eng">
      <div v-if="g.vramBytes" class="e"><span>VRAM</span><UtilisationBar tall :pct="vram(g.id, g.vramBytes)" label="VRAM used" /><span class="mono"><MetricValue :machine="machine" :k="`${g.id}.vram`" :unit="false" /> / {{ fmtMemory(g.vramBytes).n }} GiB</span></div>
      <div v-for="[k, l] in [['compute', 'Compute'], ['enc', 'Video encode'], ['dec', 'Video decode']]" :key="k" class="e"><span>{{ l }}</span><UtilisationBar tall :pct="val(machine, `${g.id}.${k}`)" :label="l!" /><MetricValue :machine="machine" :k="`${g.id}.${k}`" /></div>
    </div>
    <div v-if="has(`${g.id}.temp`) || g.index === 0" class="two charts">
      <HistoryChart title="Engine load" quantity="percent" :traces="[{ id: id(`${g.id}.util`), label: 'Overall' }, ...(has(`${g.id}.enc`) ? [{ id: id(`${g.id}.enc`), label: 'Video encode' }] : []), ...(has(`${g.id}.dec`) ? [{ id: id(`${g.id}.dec`), label: 'Video decode' }] : [])]" :range="range" tools @zoom="zoom" />
      <HistoryChart v-if="has(`${g.id}.temp`)" title="Temperature" quantity="temperature" :traces="[{ id: id(`${g.id}.temp`), label: 'Core' }, ...(has(`${g.id}.hotspot`) ? [{ id: id(`${g.id}.hotspot`), label: 'Hotspot' }] : []), ...(has(`${g.id}.memtemp`) ? [{ id: id(`${g.id}.memtemp`), label: 'Memory chips' }] : [])]" :limits="lim(`${g.id}.temp`)" :range="range" tools @zoom="zoom" />
      <HistoryChart v-if="has(`${g.id}.vram`)" title="VRAM used" quantity="memory" :traces="[{ id: id(`${g.id}.vram`), label: 'Used' }]" :range="range" tools @zoom="zoom" />
      <HistoryChart v-if="has(`${g.id}.power`)" title="Power" quantity="power" :traces="[{ id: id(`${g.id}.power`), label: 'Board power' }]" :range="range" tools @zoom="zoom" />
    </div>
  </section>
</template>
<style scoped lang="scss">@use './shared.scss'; .ad { overflow: clip; } .eng { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 340px), 1fr)); gap: 8px 32px; } .e { display: grid; grid-template-columns: 90px 1fr 118px; gap: 12px; align-items: center; > :last-child { text-align: right; } } .charts.two { grid-template-columns: repeat(auto-fit, minmax(min(100%, 370px), 1fr)); } .charts { padding: 4px 12px 12px; gap: 12px 28px; }</style>
