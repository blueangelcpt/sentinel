<script setup lang="ts">
import type { Machine } from '@/telemetry/schema'
import { fmtCapacity, fmtMemory } from '@/lib/format'
import { ROLE } from '@/lib/icons'
import CapabilityList from '@/components/CapabilityList.vue'
import { cpuBrand, diskBrand, gpuBrand } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'
defineProps<{ machine: Machine }>()
defineOptions({ inheritAttrs: false })
const cap = (n: number) => { const x = fmtCapacity(n); return `${Number(x.n)} ${x.u}` }
</script>
<template>
  <div class="two">
    <section class="panel"><header><h2>Installed hardware</h2></header><dl class="facts body"><dt>Role</dt><dd>{{ ROLE[machine.role].label }}, {{ machine.group }}</dd><dt>Motherboard</dt><dd>{{ machine.board }}</dd><dt>Processor</dt><dd><BrandIcon :brand="cpuBrand(machine.cpu.model)" /> {{ machine.cpu.model }}</dd><template v-for="g in machine.gpus" :key="g.id"><dt>Graphics {{ g.index + 1 }}</dt><dd><BrandIcon :brand="gpuBrand(g.model)" /> {{ g.model }}</dd></template><dt>Memory</dt><dd>{{ fmtMemory(machine.memory.totalBytes).n }} GiB {{ machine.memory.type }}</dd><template v-for="d in machine.disks" :key="d.id"><dt>{{ d.bay ? `Bay ${String(d.bay).padStart(2, '0')}` : 'Disk' }}</dt><dd><BrandIcon :brand="diskBrand(d)" /> <RouterLink class="link" :to="{ name: 'disk', params: { machine: machine.id, disk: d.id } }">{{ d.vendor }} {{ d.model }}</RouterLink>, {{ cap(d.capacityBytes) }}</dd></template></dl></section>
    <section class="panel"><header><h2>What the agent can read</h2></header><CapabilityList :machine="machine" /></section>
  </div>
</template>
<style scoped lang="scss">@use './shared.scss';</style>
