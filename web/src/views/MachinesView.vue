<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus } from '@lucide/vue'
import MachineTable from '@/components/MachineTable.vue'
import { useFleet } from '@/stores/fleet'
const fleet = useFleet(), q = ref('')
const rows = computed(() => fleet.visible.filter((m) => !q.value || `${m.name} ${m.ip} ${m.cpu.model} ${m.osVersion} ${m.group}`.toLowerCase().includes(q.value.toLowerCase())))
</script>
<template>
  <div class="page">
    <p v-if="fleet.pending.length" class="bar note"><span>{{ fleet.pending.length === 1 ? `${fleet.pending[0]!.name} is waiting for approval.` : `${fleet.pending.length} computers are waiting for approval.` }}</span><RouterLink class="link" :to="{ name: 'settings', params: { section: 'add' } }">Review</RouterLink></p>
    <div class="panel t"><MachineTable :machines="rows"><template #tools><input v-model="q" type="search" class="field" placeholder="Filter machines" aria-label="Filter machines" /><RouterLink class="btn" :to="{ name: 'settings', params: { section: 'add' } }"><Plus :size="14" />Add a computer</RouterLink></template></MachineTable></div>
  </div>
</template>
<style scoped>.t { overflow: clip; --dt-max: calc(100dvh - 130px); } .note { padding: 8px 12px; border: 1px solid var(--line); border-radius: var(--r-m); background: var(--surface-2); }</style>
