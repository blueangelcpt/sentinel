<script setup lang="ts">
import { Unplug } from '@lucide/vue'
import { clock, duration } from '@/lib/format'
import { useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
const fleet = useFleet(), now = useNow(1000)
</script>
<template>
  <div v-if="fleet.link === 'lost' && fleet.status === 'ready'" class="cb" role="alert">
    <Unplug class="i" /><strong>Lost connection to the Sentinel server.</strong>
    <span>Readings are frozen at <span class="mono">{{ fleet.lastFrameAt ? clock(fleet.lastFrameAt) : 'unknown' }}</span>, <span class="mono">{{ fleet.lastFrameAt ? duration(now - fleet.lastFrameAt) : '' }}</span> ago. Reconnecting automatically.</span>
    <slot />
  </div>
</template>
<style scoped lang="scss">.cb { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 10px; padding: 6px 16px; background: var(--warn); color: #1c1503; } .i { width: 16px; height: 16px; }</style>
