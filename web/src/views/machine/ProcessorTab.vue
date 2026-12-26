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
import { computed } from 'vue'
import { DASH } from '@/lib/format'
import CoreGrid from '@/components/CoreGrid.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import { cpuBrand } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'
const c = computed(() => props.machine.cpu)
const THR = { none: 'Not throttling', thermal: 'Throttling: too hot', power: 'Throttling: power limit', unknown: 'Throttle state unknown' }
const clocks = (a: number | null, b: number | null) => a !== null && b !== null ? `${a.toFixed(1)} to ${b.toFixed(1)} GHz` : b !== null ? `Up to ${b.toFixed(1)} GHz` : a !== null ? `${a.toFixed(1)} GHz base` : DASH
const count = (k: string) => c.value.cores.filter((x) => x.kind === k).length
</script>
<template>
  <section class="panel"><dl class="stats"><div><dt>Load</dt><dd><MetricValue :machine="machine" k="cpu.util" /></dd></div><div><dt>Package</dt><dd><TemperatureValue :machine="machine" k="cpu.temp" /></dd></div><div><dt>Clock</dt><dd><MetricValue :machine="machine" k="cpu.clock" /></dd></div><div><dt>Package power</dt><dd><MetricValue :machine="machine" k="cpu.power" /></dd></div><div v-if="machine.sensors['fan.cpu']"><dt>CPU fan</dt><dd><MetricValue :machine="machine" k="fan.cpu" /></dd></div><div class="thr"><dt>Throttling</dt><dd class="t"><StatusIndicator :health="c.throttling === 'none' ? 'healthy' : c.throttling === 'unknown' ? 'unknown' : 'critical'" tip="" />{{ THR[c.throttling] }}</dd></div></dl></section>
  <section class="panel"><header><h2>Cores</h2></header><div class="body"><CoreGrid :machine="machine" detail /></div></section>
  <div class="two">
    <section class="panel chart"><HistoryChart title="Load" quantity="percent" :traces="[{ id: id('cpu.util'), label: 'CPU load' }]" :range="range" events tools @zoom="zoom" /></section>
    <section class="panel chart"><HistoryChart title="Package temperature" quantity="temperature" :traces="[{ id: id('cpu.temp'), label: 'CPU package' }]" :limits="lim('cpu.temp')" :range="range" events tools @zoom="zoom" /></section>
    <section class="panel chart"><HistoryChart title="Clock" quantity="frequency" :traces="[{ id: id('cpu.clock'), label: 'Average clock' }]" :range="range" tools @zoom="zoom" /></section>
    <section class="panel chart"><HistoryChart title="Package power" quantity="power" :traces="[{ id: id('cpu.power'), label: 'Package' }]" :range="range" tools @zoom="zoom" /></section>
  </div>
  <section class="panel"><header><h2>Specification</h2></header><dl class="facts body"><dt>Model</dt><dd><BrandIcon :brand="cpuBrand(c.model)" /> {{ c.model }}</dd><dt>Cores</dt><dd>{{ count('performance') ? `${count('performance')} performance, ${count('efficiency')} efficiency` : c.cores.length }}</dd><dt>Threads</dt><dd class="mono">{{ c.threads }}</dd><dt>Clock range</dt><dd class="mono">{{ clocks(c.baseGhz, c.boostGhz) }}</dd><dt>Rated power</dt><dd class="mono">{{ c.tdpWatts === null ? DASH : `${c.tdpWatts} W` }}</dd></dl></section>
</template>
<style scoped lang="scss">@use './shared.scss'; .t { font-size: var(--fs-m) !important; gap: 6px; white-space: nowrap; } .thr { grid-column: span 2; }</style>
