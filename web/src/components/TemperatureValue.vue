<script setup lang="ts">
import { computed } from 'vue'
import type { Machine } from '@/telemetry/schema'
import { AVAILABILITY, DASH } from '@/lib/format'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import SeverityGlyph from './SeverityGlyph.vue'

/**
 * A temperature with its headroom scale. The scale always ends at this
 * sensor's own critical limit, with a notch at its warning limit, so a 70 °C
 * processor and a 70 °C disk can never be mistaken for the same thing.
 */
const props = withDefaults(defineProps<{ machine: Machine; k: string; scale?: boolean; label?: string }>(), { scale: true })
const fleet = useFleet()
const FLOOR = 20
const s = computed(() => props.machine.sensors[props.k])
const limits = computed(() => fleet.limitFor(props.machine.id, s.value))
const sev = computed(() => severityOf(s.value?.value ?? null, limits.value))
const pos = (v: number) => (limits.value ? Math.min(100, Math.max(0, ((v - FLOOR) / (limits.value.crit - FLOOR)) * 100)) : 0)
const tip = computed(() => {
  const x = s.value, l = limits.value
  if (!x) return 'Not reported by this machine'
  if (x.availability !== 'ok') return `${x.label}\n${AVAILABILITY[x.availability].label}. ${x.detail ?? ''}`
  if (x.value === null) return `${x.label}\nNo reading received`
  return `${props.label ?? x.label} ${x.value.toFixed(1)} °C` + (l ? `\nWarns at ${l.warn} °C, critical at ${l.crit} °C` : '')
})
</script>
<template>
  <span class="tv" :class="[sev, { none: !s || s.value === null }]" v-tip="tip">
    <span class="mono num"><SeverityGlyph :severity="sev" /><b>{{ s && s.value !== null ? s.value.toFixed(0) : DASH }}</b><i>{{ s && s.value !== null ? '°C' : s && s.availability !== 'ok' ? AVAILABILITY[s.availability].short : 'n/a' }}</i></span>
    <span v-if="scale" class="scale" aria-hidden="true"><template v-if="limits && s && s.value !== null"><span class="fill" :style="{ width: `${pos(s.value)}%` }" /><span class="notch" :style="{ left: `${pos(limits.warn)}%` }" /></template></span>
  </span>
</template>
<style scoped lang="scss">
.tv { display: inline-grid; gap: 3px; width: 62px; padding: 2px 5px; border-radius: var(--r-s); }
.num { display: flex; align-items: baseline; justify-content: flex-end; gap: 3px; line-height: 1.15; white-space: nowrap;
  b { font-weight: 500; font-size: 1.08em; } i { font-style: normal; font-size: .82em; color: var(--text-3); } .g { align-self: center; margin-right: auto; } }
.scale { position: relative; height: 3px; background: var(--track); border-radius: 1px; }
.fill { position: absolute; inset: 0 auto 0 0; background: var(--meter); border-radius: 1px; }
.notch { position: absolute; top: -1px; bottom: -1px; width: 1px; background: var(--text-2); }
.tv.none { b { color: var(--text-3); } .scale { background: repeating-linear-gradient(90deg, var(--track) 0 3px, transparent 3px 6px); } }
.tv.warning { color: var(--warn); background: var(--warn-soft); i { color: inherit; } .fill { background: var(--warn); } }
.tv.critical { color: #fff; background: var(--crit-solid); i { color: inherit; } b { font-weight: 600; } .scale { background: rgb(0 0 0 / 35%); } .fill { background: #fff; } }
</style>
