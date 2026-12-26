<script setup lang="ts">
import type { Severity } from '@/telemetry/schema'
defineProps<{ severity: Severity | null | undefined }>()
</script>
<template>
  <svg v-if="severity" class="g" viewBox="0 0 12 12" role="img" :aria-label="severity === 'critical' ? 'Critical' : 'Warning'">
    <path v-if="severity === 'critical'" d="M3.8 .6h4.4l3.2 3.2v4.4l-3.2 3.2H3.8L.6 8.2V3.8z" fill="currentColor" /><path v-else d="M6 1.2L11.4 10.8H.6z" fill="currentColor" />
  </svg>
</template>
<style scoped>.g { width: 10px; height: 10px; }</style>
