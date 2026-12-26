<script setup lang="ts">
import { computed } from 'vue'
import type { Machine, Volume } from '@/telemetry/schema'
import { DASH, fmtCapacity } from '@/lib/format'
import { severityOf } from '@/lib/limits'
import { useFleet } from '@/stores/fleet'
import UtilisationBar from './UtilisationBar.vue'
import MetricValue from './MetricValue.vue'
const props = defineProps<{ machine: Machine; volume: Volume }>()
const fleet = useFleet()
const pctS = computed(() => props.machine.sensors[`vol.${props.volume.id}.pct`])
const used = computed(() => props.machine.sensors[`vol.${props.volume.id}.used`]?.value ?? null)
const limits = computed(() => fleet.limitFor(props.machine.id, pctS.value))
const c = (v: number | null) => { if (v === null) return DASH; const m = fmtCapacity(v); return `${m.n} ${m.u}` }
</script>
<template>
  <div class="sb">
    <div class="top"><span class="clip">{{ volume.label }} <span class="muted mono">{{ volume.mount }}</span></span><MetricValue :machine="machine" :k="`vol.${volume.id}.pct`" :ch="3" /></div>
    <UtilisationBar tall :pct="pctS?.value ?? null" :severity="severityOf(pctS?.value ?? null, limits)" :mark="limits?.warn ?? null" :label="`${volume.label} fill`" />
    <div class="top muted mono small"><span>{{ c(used) }} of {{ c(volume.totalBytes) }}</span><span>{{ used === null ? DASH : c(volume.totalBytes - used) }} free</span></div>
  </div>
</template>
<style scoped lang="scss">.sb { display: grid; gap: 4px; min-width: 0; } .top { display: flex; justify-content: space-between; gap: 12px; min-width: 0; } .small { font-size: var(--fs-xs); }</style>
