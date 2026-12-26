<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import type { Range } from '@/lib/ranges'
import { activeGpu } from '@/lib/derive'
import { useFleet } from '@/stores/fleet'
import HistoryChart from '@/components/HistoryChart.vue'
const props = defineProps<{ machine: Machine; range: Range }>()
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const fleet = useFleet(), id = (k: string) => `${props.machine.id}/${k}`, gpu = activeGpu(props.machine)
const temps = [{ id: id('cpu.temp'), label: 'CPU package' }, ...(gpu && props.machine.sensors[`${gpu.id}.temp`]?.availability === 'ok' ? [{ id: id(`${gpu.id}.temp`), label: gpu.short }] : []), ...(props.machine.sensors['board.temp']?.availability === 'ok' ? [{ id: id('board.temp'), label: 'Motherboard' }] : [])]
const z = (a: number, b: number) => emit('zoom', a, b)
</script>
<template>
  <section class="panel lanes">
    <HistoryChart title="Load" quantity="percent" :traces="[{ id: id('cpu.util'), label: 'CPU' }, ...(gpu ? [{ id: id(`${gpu.id}.util`), label: gpu.short }] : []), { id: id('mem.pct'), label: 'Memory' }]" :range="range" events tools @zoom="z" />
    <HistoryChart title="Temperature" quantity="temperature" :traces="temps" :limits="fleet.limitFor(machine.id, machine.sensors['cpu.temp'])" :range="range" events tools @zoom="z" />
    <HistoryChart title="CPU power" quantity="power" :traces="[{ id: id('cpu.power'), label: 'Package' }]" :range="range" :height="120" events tools @zoom="z" />
    <HistoryChart title="Network" quantity="netrate" :traces="[{ id: id('net.down'), label: 'Download' }, { id: id('net.up'), label: 'Upload' }]" :range="range" :height="140" events tools @zoom="z" />
  </section>
</template>
<style scoped>.lanes { display: grid; gap: 14px; padding: 8px 12px 12px; }</style>
