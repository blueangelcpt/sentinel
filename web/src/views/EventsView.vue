<script setup lang="ts">
import { computed, ref } from 'vue'
import type { EventKind } from '@/telemetry/schema'
import { useFleet } from '@/stores/fleet'
import EmptyState from '@/components/EmptyState.vue'
import EventList from '@/components/EventList.vue'
const fleet = useFleet(), kind = ref<EventKind | ''>(''), q = ref('')
const ids = computed(() => new Set(fleet.visible.map((m) => m.id)))
const rows = computed(() => fleet.events.filter((e) => (!kind.value || e.kind === kind.value) && (!e.machineId || ids.value.has(e.machineId)) && (!q.value || `${e.text} ${fleet.byId.get(e.machineId ?? '')?.name}`.toLowerCase().includes(q.value.toLowerCase()))))
</script>
<template><div class="page"><div class="bar"><div class="seg" role="group" aria-label="Event type"><button v-for="(l, k) in { '': 'All', connectivity: 'Connectivity', hardware: 'Hardware', alert: 'Alerts', system: 'System' }" :key="k" type="button" :aria-pressed="kind === k" @click="kind = k as EventKind | ''">{{ l }}</button></div><input v-model="q" type="search" class="field" placeholder="Filter events" aria-label="Filter events" /></div>
  <section class="panel"><EventList v-if="rows.length" :events="rows" /><EmptyState v-else title="No events match" /></section></div></template>
<style scoped>@media (max-width: 700px) { .seg { overflow-x: auto; max-width: 100%; } }</style>
