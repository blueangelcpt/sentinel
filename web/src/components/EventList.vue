<script setup lang="ts">
import { computed } from 'vue'
import { Bell, CircuitBoard, Info, Network } from '@lucide/vue'
import type { FleetEvent } from '@/telemetry/schema'
import { stamp } from '@/lib/format'
import { useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import StatusIndicator from './StatusIndicator.vue'
const props = defineProps<{ events: FleetEvent[]; hideMachine?: boolean; dense?: boolean }>()
const fleet = useFleet(), now = useNow(60_000)
const ICON = { connectivity: Network, hardware: CircuitBoard, alert: Bell, system: Info }
const rows = computed(() => props.events.map((e) => ({ e, m: e.machineId ? fleet.byId.get(e.machineId) : undefined })))
</script>
<template>
  <ol class="el" :class="{ dense }"><li v-for="{ e, m } in rows" :key="e.id"><time class="mono muted">{{ stamp(e.at, now) }}</time>
    <StatusIndicator v-if="e.severity" :health="e.severity === 'resolved' ? 'healthy' : e.severity" :tip="e.severity === 'resolved' ? 'Resolved' : undefined" /><component :is="ICON[e.kind]" v-else class="i" />
    <span class="tx"><RouterLink v-if="m && !hideMachine" class="m" :to="{ name: 'machine', params: { machine: m.id, tab: 'events' } }">{{ m.name }}</RouterLink> {{ e.text }}</span></li></ol>
</template>
<style scoped lang="scss">.el li { display: grid; grid-template-columns: 92px 14px minmax(0, 1fr); gap: 8px; align-items: start; padding: 6px 12px; border-bottom: 1px solid var(--line); &:last-child { border: 0; } } time { font-size: var(--fs-s); line-height: 18px; } .st, .i { margin-top: 3px; } .i { width: 12px; height: 12px; color: var(--text-3); } .m { font-weight: 500; margin-right: 4px; &:hover { text-decoration: underline; } } .dense li { padding: 4px 12px; border: 0; }</style>
