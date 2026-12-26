<script setup lang="ts">
import { computed } from 'vue'
import type { Machine } from '@/telemetry/schema'
import { AVAILABILITY, DASH, fmt } from '@/lib/format'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import SeverityGlyph from './SeverityGlyph.vue'

/**
 * One reading. Three outcomes that never look alike:
 *   a number (zero included), an em dash with a reason, an em dash meaning "none taken yet".
 * `ch` reserves the number's width so changing digits never move neighbours.
 */
const props = withDefaults(defineProps<{ machine: Machine; k: string; ch?: number; unit?: boolean; reason?: boolean }>(), { unit: true, reason: true })
const fleet = useFleet(), prefs = usePrefs()
const s = computed(() => props.machine.sensors[props.k])
const m = computed(() => (s.value && s.value.value !== null ? fmt(s.value.quantity, s.value.value, prefs.bits) : null))
const why = computed(() => {
  const x = s.value
  if (!x) return { short: 'n/a', label: 'Not reported by this machine' }
  if (x.availability !== 'ok') { const a = AVAILABILITY[x.availability]; return { short: a.short, label: `${a.label}. ${x.detail ?? ''}`.trim() } }
  return x.value === null ? { short: 'none', label: 'No reading received' } : null
})
const sev = computed(() => (s.value ? severityOf(s.value.value, fleet.limitFor(props.machine.id, s.value)) : null))
</script>
<template>
  <span v-if="m" class="mv mono" :class="sev"><SeverityGlyph :severity="sev" /><b :style="ch ? { minWidth: `${ch}ch` } : undefined">{{ m.n }}</b><i v-if="unit && m.u">{{ m.u }}</i></span>
  <span v-else class="mv mono none" v-tip="why?.label"><b :style="ch ? { minWidth: `${ch}ch` } : undefined">{{ DASH }}</b><i v-if="reason && why">{{ why.short }}</i><span class="sr">{{ why?.label }}</span></span>
</template>
<style scoped lang="scss">
.mv { display: inline-flex; align-items: baseline; justify-content: flex-end; gap: 3px; white-space: nowrap;
  b { font-weight: 500; text-align: right; } i { font-style: normal; font-size: .85em; color: var(--text-3); }
  .g { align-self: center; } }
.none b { color: var(--text-3); }
.mv.warning, .mv.critical { i { color: inherit; } }
</style>
