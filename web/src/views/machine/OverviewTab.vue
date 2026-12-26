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
import { computed } from 'vue'
import { activeGpu, fansOf } from '@/lib/derive'
import AlertRow from '@/components/AlertRow.vue'
import StorageBar from '@/components/StorageBar.vue'
import EmptyState from '@/components/EmptyState.vue'
const gpu = computed(() => activeGpu(props.machine))
const alerts = computed(() => fleet.alertsOf(props.machine.id))
const key = computed(() => ['cpu.temp', gpu.value && `${gpu.value.id}.temp`, gpu.value && `${gpu.value.id}.hotspot`, 'board.temp', 'board.vrm', ...props.machine.disks.map((d) => `disk.${d.id}.temp`)].filter((k): k is string => !!k && !!props.machine.sensors[k]))
const temps = computed(() => [{ id: id('cpu.temp'), label: 'CPU package', color: 0 }, ...(gpu.value && has(`${gpu.value.id}.temp`) ? [{ id: id(`${gpu.value.id}.temp`), label: gpu.value.short, color: 1 }] : [])])
const diskIo = computed(() => { const d = props.machine.disks; const busy = [...d].sort((a, b) => (props.machine.sensors[`disk.${b.id}.read`]?.max ?? 0) + (props.machine.sensors[`disk.${b.id}.write`]?.max ?? 0) - (props.machine.sensors[`disk.${a.id}.read`]?.max ?? 0) - (props.machine.sensors[`disk.${a.id}.write`]?.max ?? 0)).slice(0, 2); return busy.flatMap((x) => [{ id: id(`disk.${x.id}.read`), label: `${x.label} read` }, { id: id(`disk.${x.id}.write`), label: `${x.label} write` }]) })
</script>
<template>
  <div class="side">
    <div class="two pair">
      <section class="panel chart"><HistoryChart title="Load" quantity="percent" :traces="[{ id: id('cpu.util'), label: 'CPU' }, ...(gpu ? [{ id: id(`${gpu.id}.util`), label: gpu.short }] : [])]" :range="range" events @zoom="zoom" /></section>
      <section class="panel chart"><HistoryChart title="Temperature" quantity="temperature" :traces="temps" :limits="lim('cpu.temp')" :range="range" events @zoom="zoom" /></section>
      <section class="panel chart"><HistoryChart title="Memory" quantity="percent" :traces="[{ id: id('mem.pct'), label: 'Used' }]" :range="range" @zoom="zoom" /></section>
      <section class="panel chart"><HistoryChart title="Network" quantity="netrate" :traces="[{ id: id('net.down'), label: 'Download' }, { id: id('net.up'), label: 'Upload' }]" :range="range" @zoom="zoom" /></section>
      <section class="panel chart wide"><HistoryChart title="Disk activity" quantity="diskrate" :traces="diskIo" :range="range" @zoom="zoom" /></section>
    </div>
    <div class="stack">
      <section class="panel"><header><h2>Alerts</h2></header><div v-if="alerts.length" class="body al"><AlertRow v-for="a in alerts" :key="a.id" :alert="a" variant="line" /></div><EmptyState v-else title="No active alerts" /></section>
      <section class="panel"><header><h2>Temperatures</h2></header><ul class="body ts"><li v-for="k in key" :key="k"><span class="clip">{{ machine.sensors[k]!.label }}</span><TemperatureValue :machine="machine" :k="k" /></li></ul></section>
      <section v-if="fansOf(machine).length" class="panel"><header><h2>Fans</h2></header><ul class="body ts"><li v-for="f in fansOf(machine)" :key="f.key"><span>{{ f.label }}</span><MetricValue :machine="machine" :k="f.key" /></li></ul></section>
      <section class="panel"><header><h2>Storage</h2></header><div class="body list"><StorageBar v-for="v in machine.volumes.filter((x) => !x.poolId)" :key="v.id" :machine="machine" :volume="v" /></div></section>
    </div>
  </div>
</template>
<style scoped lang="scss">@use './shared.scss'; .ts li { display: flex; justify-content: space-between; align-items: center; gap: 12px; min-height: 30px; } .ts.body { padding: 6px 12px; } .pair { align-items: stretch; } .wide { grid-column: 1 / -1; } .al.body { padding: 6px 12px; }</style>
