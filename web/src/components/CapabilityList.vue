<script setup lang="ts">
import { Copy } from '@lucide/vue'
import type { Machine } from '@/telemetry/schema'
import { AVAILABILITY } from '@/lib/format'
import { copy } from '@/lib/use'
import StatusIndicator from './StatusIndicator.vue'
defineProps<{ machine: Machine }>()
</script>
<template><ul class="cl"><li v-for="c in machine.capabilities" :key="c.name"><StatusIndicator :health="c.state === 'ok' ? 'healthy' : c.state === 'unsupported' ? 'unknown' : 'warning'" tip="" /><div><p><strong>{{ c.name }}</strong> <span v-if="c.state !== 'ok'" class="sub">{{ AVAILABILITY[c.state].label }}</span></p><p class="sub">{{ c.detail }}</p><p v-if="c.fix" class="fix"><code class="mono">{{ c.fix }}</code><button type="button" class="btn quiet icon" aria-label="Copy command" @click="copy(c.fix, 'Command')"><Copy :size="13" /></button></p></div></li></ul></template>
<style scoped lang="scss">.cl li { display: grid; grid-template-columns: 12px minmax(0, 1fr); gap: 10px; padding: 8px 12px; border-bottom: 1px solid var(--line); &:last-child { border: 0; } } strong { font-weight: 500; } .st { height: 18px; } .fix { display: flex; align-items: center; gap: 4px; margin-top: 4px; code { flex: 1; min-width: 0; padding: 5px 8px; background: var(--bg); border: 1px solid var(--line); border-radius: var(--r-s); font-size: var(--fs-s); overflow-wrap: anywhere; } }</style>
