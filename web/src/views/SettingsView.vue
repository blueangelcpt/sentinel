<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useFleet } from '@/stores/fleet'
import PairingFlow from '@/components/PairingFlow.vue'
import ComputersSection from './settings/ComputersSection.vue'
import DisksSection from './settings/DisksSection.vue'
import ThresholdsSection from './settings/ThresholdsSection.vue'
import CollectionSection from './settings/CollectionSection.vue'
import NotificationsSection from './settings/NotificationsSection.vue'
import DisplaySection from './settings/DisplaySection.vue'
import DemoSection from './settings/DemoSection.vue'
const fleet = useFleet(), route = useRoute()
const S = computed(() => ({ computers: 'Computers', add: 'Add a computer', disks: 'Disks and bays', thresholds: 'Thresholds', collection: 'Sampling and retention', notifications: 'Notifications', display: 'Display', ...(fleet.isDemo ? { demo: 'Demo data' } : {}) }))
const V = { computers: ComputersSection, add: PairingFlow, disks: DisksSection, thresholds: ThresholdsSection, collection: CollectionSection, notifications: NotificationsSection, display: DisplaySection, demo: DemoSection }
const at = computed(() => { const s = String(route.params.section || 'computers'); return (s in S.value ? s : 'computers') as keyof typeof V })
</script>
<template><div class="page se"><nav aria-label="Settings sections"><RouterLink v-for="(l, k) in S" :key="k" :to="{ name: 'settings', params: { section: k } }" :class="{ on: at === k }" :aria-current="at === k ? 'page' : undefined">{{ l }}<span v-if="k === 'add' && fleet.pending.length" class="mono n">{{ fleet.pending.length }}</span></RouterLink></nav><div class="c"><component :is="V[at]" /></div></div></template>
<style scoped lang="scss">.se { grid-template-columns: 180px minmax(0, 900px); gap: 24px; } nav { position: sticky; top: 60px; align-self: start; display: grid; gap: 2px; a { display: flex; justify-content: space-between; padding: 6px 10px; border-radius: var(--r-m); color: var(--text-2); white-space: nowrap; &:hover { background: var(--surface-2); } &.on { background: var(--surface-3); color: var(--text); } } .n { padding: 0 6px; border-radius: 8px; background: var(--accent); color: #02081b; font-size: var(--fs-xs); font-weight: 600; } } .c { display: grid; gap: 12px; min-width: 0; align-content: start; } @media (max-width: 900px) { .se { grid-template-columns: minmax(0, 1fr); gap: 12px; } nav { position: static; display: flex; overflow-x: auto; } }</style>
