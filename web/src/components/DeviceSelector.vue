<script setup lang="ts">
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
const fleet = useFleet(), prefs = usePrefs()
</script>
<template>
  <select v-model="prefs.scope" class="field ds" :class="{ set: prefs.scope !== 'all' }" aria-label="Show machines">
    <option value="all">All machines ({{ fleet.machines.length }})</option>
    <optgroup label="Groups"><option v-for="g in fleet.groups" :key="g" :value="`group:${g}`">{{ g }}</option></optgroup>
    <optgroup label="Machines"><option v-for="m in fleet.ordered" :key="m.id" :value="`machine:${m.id}`">{{ m.name }}</option></optgroup>
  </select>
</template>
<style scoped>.ds { width: 168px; background: var(--surface); border-color: var(--line-strong); } .set { border-color: var(--accent); } option, optgroup { background: var(--surface-3); }</style>
