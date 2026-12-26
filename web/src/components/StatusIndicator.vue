<script setup lang="ts">
import { computed } from 'vue'
import type { Connectivity, Health } from '@/telemetry/schema'
import { vTip } from '@/lib/tip'

const props = defineProps<{ connectivity?: Connectivity; health?: Health; label?: boolean; tip?: string }>()
const TEXT: Record<Connectivity | Health, string> = {
  online: 'Online', stale: 'Stale', offline: 'Offline', sleeping: 'Sleeping', maintenance: 'Maintenance', pending: 'Pending',
  healthy: 'Healthy', warning: 'Warning', critical: 'Critical', unknown: 'Health unknown',
}
const s = computed(() => props.health ?? props.connectivity ?? 'unknown')
</script>
<template>
  <span class="st" :class="s" v-tip="label ? tip : tip ?? TEXT[s]">
    <svg viewBox="0 0 12 12" aria-hidden="true">
      <circle v-if="s === 'online'" cx="6" cy="6" r="3.5" fill="currentColor" />
      <g v-else-if="s === 'stale'"><circle cx="6" cy="6" r="4" fill="none" stroke="currentColor" stroke-width="1.5" /><path d="M6 2a4 4 0 0 1 0 8z" fill="currentColor" /></g>
      <path v-else-if="s === 'offline'" d="M2.5 2.5l7 7M9.5 2.5l-7 7" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
      <path v-else-if="s === 'sleeping'" d="M10 7.4A4.4 4.4 0 1 1 5 1.8a3.5 3.5 0 0 0 5 5.6z" fill="currentColor" />
      <path v-else-if="s === 'maintenance'" d="M6 1.2L10.8 6 6 10.8 1.2 6z" fill="none" stroke="currentColor" stroke-width="1.6" />
      <circle v-else-if="s === 'pending'" cx="6" cy="6" r="4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-dasharray="2.2 2" />
      <path v-else-if="s === 'healthy'" d="M2.5 6.3l2.4 2.4 4.6-5.2" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" />
      <path v-else-if="s === 'warning'" d="M6 1.2L11.4 10.8H.6z" fill="currentColor" />
      <path v-else-if="s === 'critical'" d="M3.8 .6h4.4l3.2 3.2v4.4l-3.2 3.2H3.8L.6 8.2V3.8z" fill="currentColor" />
      <path v-else d="M2.5 6h7" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
    </svg>
    <span :class="{ sr: !label }">{{ TEXT[s] }}</span>
  </span>
</template>
<style scoped lang="scss">
.st { display: inline-flex; align-items: center; gap: 5px; color: var(--text-2); white-space: nowrap; svg { width: 11px; height: 11px; } }
.st.online svg, .st.healthy svg { color: var(--ok); }
.st.warning, .st.stale { color: var(--warn); } .st.critical { color: var(--crit); } .st.offline, .st.sleeping, .st.pending { color: var(--off); } .st.maintenance { color: var(--maint); }
</style>
