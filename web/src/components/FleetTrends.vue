<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Machine } from '@/telemetry/schema'
import { preset } from '@/lib/ranges'
import HistoryChart from './HistoryChart.vue'
import TimeRangeSelector from './TimeRangeSelector.vue'
/** Shown on the overview only when the cards leave room for it, on tall or very wide displays. */
const props = defineProps<{ machines: Machine[]; height: number }>()
const range = ref(preset('1h'))
const LANES = [{ title: 'CPU temperature', key: 'cpu.temp', q: 'temperature' }, { title: 'CPU load', key: 'cpu.util', q: 'percent' }, { title: 'Upload', key: 'net.up', q: 'netrate' }] as const
const list = computed(() => props.machines.filter((m) => m.connectivity === 'online').slice(0, 6))
const zoom = (from: number, to: number) => (range.value = { id: 'custom', from, to, live: false })
</script>
<template>
  <section class="panel ft" aria-label="Fleet trends"><header><h2>Trends</h2><TimeRangeSelector v-model="range" /></header>
    <div class="body g"><HistoryChart v-for="l in LANES" :key="l.key" group="fleet" :title="l.title" :quantity="l.q" :traces="list.map((m) => ({ id: `${m.id}/${l.key}`, label: m.name }))" :range="range" :height="height" tools @zoom="zoom" /></div></section>
</template>
<style scoped>.g { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 480px), 1fr)); gap: 16px 28px; }</style>
