<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useFleet } from '@/stores/fleet'
import BrandMark from '@/components/BrandMark.vue'
import MachineCard from '@/components/MachineCard.vue'
import PairingFlow from '@/components/PairingFlow.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
const fleet = useFleet(), router = useRouter(), first = computed(() => fleet.machines[0])
</script>
<template>
  <main class="w"><div class="sig"><BrandMark variant="horizontal" :size="300" /><p>Every machine. One glance.</p></div>
    <header><div><h1>{{ first ? `${first.name} is reporting` : 'Add your first computer' }}</h1><p class="sub">{{ first ? 'These are live readings. Add more computers any time from Settings.' : 'Sentinel reads each computer through a small agent. Install one and its readings appear here within a few seconds.' }}</p></div></header>
    <p class="ok"><StatusIndicator health="healthy" tip="" />Server {{ fleet.server?.version }} is running</p>
    <template v-if="first"><MachineCard :machine="first" density="comfortable" static /><div class="bar"><button type="button" class="btn primary" @click="router.push({ name: 'overview' })">Open the overview</button><RouterLink class="btn" :to="{ name: 'settings', params: { section: 'add' } }">Add another computer</RouterLink></div></template>
    <PairingFlow v-else />
    <button v-if="fleet.isDemo && !first" type="button" class="link" @click="fleet.provider().demo?.setFleet(7); fleet.reload().then(() => router.push({ name: 'overview' }))">Leave the first-run demo and load the sample fleet</button></main>
</template>
<style scoped lang="scss">.w { width: min(640px, 100%); margin: 0 auto; padding: 6vh 16px 40px; display: grid; gap: 14px; } .sig { margin: 0 0 24px -12px; p { margin: 8px 0 0 12px; color: var(--text-2); font-size: var(--fs-l); } } header { display: flex; gap: 14px; align-items: flex-start; h1 { font-size: 22px; line-height: 1.3; } p { max-width: 60ch; margin-top: 4px; } } .ok { display: flex; align-items: center; gap: 8px; color: var(--text-2); } .link { justify-self: start; }</style>
