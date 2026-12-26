<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import type { Range } from '@/lib/ranges'
import { useFleet } from '@/stores/fleet'
import HistoryChart from '@/components/HistoryChart.vue'
const props = defineProps<{ machine: Machine; range: Range }>()
const emit = defineEmits<{ zoom: [from: number, to: number] }>()
const zoom = (a: number, b: number) => emit('zoom', a, b)
const fleet = useFleet(), id = (k: string) => `${props.machine.id}/${k}`, lim = (k: string) => fleet.limitFor(props.machine.id, props.machine.sensors[k])
const has = (k: string) => props.machine.sensors[k]?.availability === 'ok'
import DiskTable from '@/components/DiskTable.vue'
import DriveRack from '@/components/DriveRack.vue'
import PoolPanel from '@/components/PoolPanel.vue'
import StorageBar from '@/components/StorageBar.vue'
</script>
<template>
  <div v-if="machine.bays" class="two rk"><section class="panel"><header><h2>Drive bays</h2></header><div class="body"><DriveRack :machine="machine" editable /></div></section></div>
  <PoolPanel v-for="v in machine.volumes.filter((x) => x.kind === 'pool')" :key="v.id" :machine="machine" :pool="v" />
  <section v-if="machine.volumes.some((x) => x.kind === 'filesystem' && !x.poolId)" class="panel"><header><h2>Filesystems</h2></header><div class="body list"><StorageBar v-for="v in machine.volumes.filter((x) => x.kind === 'filesystem' && !x.poolId)" :key="v.id" :machine="machine" :volume="v" /></div></section>
  <section class="panel tb"><DiskTable :machines="[machine]" table-id="machine-disks" /></section>
  <section class="panel chart"><HistoryChart title="Disk temperatures" quantity="temperature" :traces="[...machine.disks].filter((d) => has(`disk.${d.id}.temp`)).sort((a, b) => (machine.sensors[`disk.${b.id}.temp`]?.value ?? 0) - (machine.sensors[`disk.${a.id}.temp`]?.value ?? 0)).slice(0, 6).map((d) => ({ id: id(`disk.${d.id}.temp`), label: d.bay ? `Bay ${String(d.bay).padStart(2, '0')}` : d.label }))" :limits="lim(`disk.${machine.disks[0]?.id}.temp`)" :range="range" events tools @zoom="zoom" /></section>
</template>
<style scoped lang="scss">@use './shared.scss'; .tb { overflow: clip; } .rk { grid-template-columns: minmax(0, 1fr); }</style>
