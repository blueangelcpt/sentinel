<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { BellOff, CheckCheck } from '@lucide/vue'
import type { AlertState } from '@/telemetry/schema'
import { useFleet } from '@/stores/fleet'
import AlertRow from '@/components/AlertRow.vue'
import EmptyState from '@/components/EmptyState.vue'
import EventList from '@/components/EventList.vue'
const fleet = useFleet(), route = useRoute(), router = useRouter()
const state = ref<AlertState | 'events'>('active'), sev = ref('')
const machine = computed({ get: () => String(route.query.machine ?? ''), set: (v) => void router.replace({ query: v ? { machine: v } : {} }) })
const visible = computed(() => new Set(fleet.visible.map((m) => m.id)))
const base = computed(() => fleet.alerts.filter((a) => visible.value.has(a.machineId) && (!machine.value || a.machineId === machine.value) && (!sev.value || a.severity === sev.value)))
const by = (s: AlertState) => base.value.filter((a) => a.state === s).sort((a, b) => Number(b.severity === 'critical') - Number(a.severity === 'critical') || b.firstAt - a.firstAt)
const TABS: Record<AlertState, string> = { active: 'Active', acknowledged: 'Acknowledged', suppressed: 'Muted', resolved: 'Resolved' }
const EMPTY: Record<AlertState, [string, string]> = { active: ['No active alerts', 'Every reading is within its limits.'], acknowledged: ['Nothing acknowledged', 'Acknowledged alerts stay here until the reading recovers.'], suppressed: ['Nothing muted', 'Muted alerts return on their own when the time is up.'], resolved: ['Nothing resolved yet', 'Alerts move here once the reading is back within limits.'] }
const events = computed(() => fleet.events.filter((e) => (e.kind === 'connectivity' || e.kind === 'hardware') && (!machine.value || e.machineId === machine.value) && (!e.machineId || visible.value.has(e.machineId))))
const list = computed(() => (state.value === 'events' ? [] : by(state.value)))
const ackAll = () => { for (const a of by('active')) void fleet.provider().acknowledge(a.id, true) }
</script>
<template>
  <div class="page">
    <div class="bar"><div class="seg" role="group" aria-label="Alert state"><button v-for="(l, k) in TABS" :key="k" type="button" :aria-pressed="state === k" @click="state = k">{{ l }}<span class="mono muted">{{ by(k).length }}</span></button><button type="button" :aria-pressed="state === 'events'" @click="state = 'events'">Connectivity and hardware</button></div>
      <select v-model="machine" class="field" aria-label="Machine"><option value="">All machines</option><option v-for="m in fleet.ordered" :key="m.id" :value="m.id">{{ m.name }}</option></select><select v-model="sev" class="field" aria-label="Severity"><option value="">Any severity</option><option value="critical">Critical</option><option value="warning">Warning</option></select>
      <button v-if="state === 'active' && list.length > 1" type="button" class="btn push" @click="ackAll"><CheckCheck :size="14" />Acknowledge all {{ list.length }}</button></div>
    <section v-if="state === 'events'" class="panel"><EventList v-if="events.length" :events="events" /><EmptyState v-else title="No connectivity or hardware events" /></section>
    <template v-else-if="list.length"><section v-for="s in (['critical', 'warning'] as const).filter((x) => list.some((a) => a.severity === x))" :key="s" class="panel clipx"><header><h2>{{ s === 'critical' ? 'Critical' : 'Warnings' }}</h2><span class="muted mono">{{ list.filter((a) => a.severity === s).length }}</span></header><AlertRow v-for="a in list.filter((x) => x.severity === s)" :key="a.id" :alert="a" variant="full" /></section></template>
    <section v-else class="panel"><EmptyState :icon="BellOff" :title="EMPTY[state][0]" :text="EMPTY[state][1]" /></section>
  </div>
</template>
<style scoped>.clipx { overflow: clip; } @media (max-width: 700px) { .seg { overflow-x: auto; max-width: 100%; } }</style>
