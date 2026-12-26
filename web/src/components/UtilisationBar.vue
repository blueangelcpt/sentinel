<script setup lang="ts">
import type { Severity } from '@/telemetry/schema'
/** Meter from 0 to 100 %. null draws a broken track, which cannot be read as an empty one. */
defineProps<{ pct: number | null; severity?: Severity | null; label: string; mark?: number | null; tall?: boolean }>()
</script>
<template>
  <span class="ub" :class="[severity, { none: pct === null, tall }]" v-bind="pct === null ? { role: 'img', 'aria-label': `${label}, no reading` } : { role: 'meter', 'aria-valuemin': 0, 'aria-valuemax': 100, 'aria-valuenow': Math.round(pct), 'aria-valuetext': `${Math.round(pct)} percent`, 'aria-label': label }">
    <span v-if="pct !== null" class="fill" :style="{ transform: `scaleX(${Math.min(100, Math.max(0, pct)) / 100})` }" />
    <span v-if="mark" class="mark" :style="{ left: `${mark}%` }" />
  </span>
</template>
<style scoped lang="scss">
.ub { position: relative; display: block; height: 5px; min-width: 20px; border-radius: 1px; background: var(--track); overflow: clip; }
.ub.tall { height: 8px; }
.fill { position: absolute; inset: 0; background: var(--meter); transform-origin: left; }
.mark { position: absolute; inset: 0 auto; width: 1px; background: var(--text-2); }
.ub.none { background: repeating-linear-gradient(90deg, var(--track) 0 4px, transparent 4px 8px); }
.ub.warning > .fill { background: var(--warn); } .ub.critical > .fill { background: var(--crit); }
@media (forced-colors: active) { .ub { border: 1px solid; } .fill { background: Highlight; } }
</style>
