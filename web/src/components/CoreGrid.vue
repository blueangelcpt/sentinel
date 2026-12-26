<script setup lang="ts">
import { computed } from 'vue'
import type { CpuInfo, Machine } from '@/telemetry/schema'
import MetricValue from './MetricValue.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
import { val } from '@/lib/derive'
const props = defineProps<{ machine: Machine; detail?: boolean }>()
const NAMES = { performance: 'Performance cores', efficiency: 'Efficiency cores', standard: 'Cores' } as const
const sets = computed(() => (['performance', 'efficiency', 'standard'] as CpuInfo['cores'][number]['kind'][]).map((kind) => ({ kind, cores: props.machine.cpu.cores.filter((c) => c.kind === kind) })).filter((s) => s.cores.length))
</script>
<template>
  <div class="cg">
    <div v-for="s in sets" :key="s.kind"><p class="muted cap">{{ NAMES[s.kind] }}, {{ s.cores.length }}</p>
      <ul :class="{ detail }"><li v-for="c in s.cores" :key="c.id"><span class="mono muted">{{ c.kind === 'performance' ? 'P' : c.kind === 'efficiency' ? 'E' : '' }}{{ c.id }}</span><UtilisationBar :tall="detail" :pct="val(machine, `core.${c.id}.util`)" :label="`Core ${c.id} load`" /><MetricValue :machine="machine" :k="`core.${c.id}.util`" :ch="3" /><TemperatureValue :machine="machine" :k="`core.${c.id}.temp`" :scale="detail ?? false" /></li></ul>
    </div>
  </div>
</template>
<style scoped lang="scss">.cg { display: grid; gap: 10px; } .cap { font-size: var(--fs-s); margin-bottom: 4px; } ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 210px), 1fr)); gap: 3px 20px; } ul.detail { grid-template-columns: repeat(auto-fill, minmax(min(100%, 300px), 1fr)); gap: 6px 28px; } li { display: grid; grid-template-columns: 24px minmax(0, 1fr) 46px 62px; gap: 8px; align-items: center; }</style>
