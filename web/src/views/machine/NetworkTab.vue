<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import type { Range } from '@/lib/ranges'
import HistoryChart from '@/components/HistoryChart.vue'
import MetricValue from '@/components/MetricValue.vue'
const props = defineProps<{ machine: Machine; range: Range }>()
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const zoom = (a: number, b: number) => emit('zoom', a, b)
const id = (k: string) => `${props.machine.id}/${k}`
</script>
<template>
  <section class="panel"><dl class="stats"><div><dt>Download</dt><dd><MetricValue :machine="machine" k="net.down" /></dd></div><div><dt>Upload</dt><dd><MetricValue :machine="machine" k="net.up" /></dd></div><div><dt>Address</dt><dd class="mono ad">{{ machine.ip }}</dd></div></dl></section>
  <section class="panel chart"><HistoryChart title="Throughput" quantity="netrate" :traces="[{ id: id('net.down'), label: 'Download' }, { id: id('net.up'), label: 'Upload' }]" :range="range" :height="260" events tools @zoom="zoom" /></section>
</template>
<style scoped lang="scss">@use './shared.scss'; .ad { font-size: var(--fs-m) !important; }</style>
