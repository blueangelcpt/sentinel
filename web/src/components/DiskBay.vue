<script setup lang="ts">
import { computed } from 'vue'
import type { Disk, Machine } from '@/telemetry/schema'
import { bayName, DASH, fmtCapacity, fmtRate } from '@/lib/format'
import { DISK } from '@/lib/icons'
import { severityOf } from '@/lib/limits'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import SeverityGlyph from './SeverityGlyph.vue'
import StatusIndicator from './StatusIndicator.vue'
import TemperatureValue from './TemperatureValue.vue'
import UtilisationBar from './UtilisationBar.vue'
import { diskBrand } from '@/lib/brands'
import BrandIcon from './BrandIcon.vue'

/** One drive. `mini` for cards, `heat` for many drives, `full` for the rack. */
const props = defineProps<{ machine: Machine; disk: Disk | null; slotNo: number; variant: 'mini' | 'heat' | 'full'; static?: boolean }>()
const fleet = useFleet()
const v = (k: string) => (props.disk ? props.machine.sensors[`disk.${props.disk.id}.${k}`]?.value ?? null : null)
const temp = computed(() => v('temp'))
const lim = computed(() => (props.disk ? fleet.limitFor(props.machine.id, props.machine.sensors[`disk.${props.disk.id}.temp`]) : null))
const heat = computed(() => severityOf(temp.value, lim.value))
const smart = computed(() => ({ passed: 'healthy', attention: 'warning', failed: 'critical', unavailable: 'unknown' } as const)[props.disk?.smart ?? 'unavailable'])
const worst = computed(() => (heat.value === 'critical' || smart.value === 'critical' ? 'critical' : heat.value || smart.value === 'warning' ? 'warning' : null))
const pct = computed(() => { const u = v('used'); return u === null || !props.disk ? null : (u / props.disk.capacityBytes) * 100 })
const busy = computed(() => (v('read') ?? 0) + (v('write') ?? 0) > 1e6)
const cap = computed(() => { const m = fmtCapacity(props.disk?.capacityBytes ?? 0); return `${Number(m.n)} ${m.u}` })
const r = (k: string) => { const x = v(k); if (x === null) return DASH; const m = fmtRate(x, false); return m.n }
const tip = computed(() => {
  const d = props.disk; if (!d) return null
  return [`${d.bay === null ? '' : bayName(d.bay) + ', '}${d.label}`, `${d.vendor} ${d.model}, ${cap.value}`, `Serial ${d.serial}`,
    temp.value === null ? 'No temperature reading' : `${temp.value.toFixed(1)} °C, warns at ${lim.value?.warn ?? DASH} °C`,
    pct.value === null ? 'Fill not attributable to this disk' : `${pct.value.toFixed(0)} % used`, d.smartDetail ?? `SMART ${d.smart}`].join('\n')
})
const no = computed(() => { const n = props.disk?.bay ?? props.slotNo; return n ? String(n).padStart(2, '0') : DASH })
</script>
<template>
  <div v-if="!disk" class="bay empty" :class="variant"><span class="mono no">{{ no }}</span><span class="muted">Empty</span></div>
  <component :is="static ? 'div' : 'RouterLink'" v-else class="bay" :class="[variant, worst]" v-bind="static ? {} : { to: { name: 'disk', params: { machine: machine.id, disk: disk.id } } }" v-tip="variant === 'full' ? null : tip">
    <template v-if="variant === 'heat'">
      <span class="mono no">{{ no }}</span><SeverityGlyph :severity="worst" /><span class="mono t" :class="heat">{{ temp === null ? DASH : temp.toFixed(0) }}°</span>
    </template>
    <template v-else-if="variant === 'mini'">
      <span class="l1"><span class="mono no">{{ no }}</span><StatusIndicator :health="smart" :tip="`SMART: ${disk.smart}`" /><span class="mono t" :class="heat"><SeverityGlyph :severity="heat" />{{ temp === null ? DASH : temp.toFixed(0) }}<i>°C</i></span></span>
      <UtilisationBar :pct="pct" :label="`${bayName(disk.bay)} fill`" />
    </template>
    <template v-else>
      <span class="handle"><span class="mono no">{{ no }}</span><i class="led" :class="{ busy }" /><span class="sr">{{ busy ? 'Active' : 'Idle' }}</span></span>
      <span class="id"><span class="clip"><strong>{{ disk.label }}</strong> <component :is="DISK[disk.kind].icon" class="k" /></span><span class="clip sub"><BrandIcon :brand="diskBrand(disk)" :size="12" /> {{ disk.vendor }} {{ disk.model }}, {{ cap }}</span></span>
      <span class="use"><span class="mono small">{{ pct === null ? 'Fill n/a' : `${pct.toFixed(0)} %` }}</span><UtilisationBar :pct="pct" :label="`${bayName(disk.bay)} fill`" /></span>
      <span class="io mono small"><span>R <b>{{ r('read') }}</b></span><span>W <b>{{ r('write') }}</b></span></span>
      <StatusIndicator :health="smart" :tip="disk.smartDetail ?? `SMART: ${disk.smart}`" />
      <TemperatureValue :machine="machine" :k="`disk.${disk.id}.temp`" />
    </template>
  </component>
</template>
<style scoped lang="scss">
.bay { display: block; min-width: 0; border: 1px solid var(--line); border-radius: var(--r-s); background: var(--bg); transition: border-color var(--t); }
a.bay:hover { border-color: var(--line-strong); }
.no { color: var(--text-2); font-size: var(--fs-s); }
.bay { color: var(--text); }
.bay.warning { border-color: #9a7a24; background: #17191f; } .bay.critical { border-color: var(--crit); background: #2a1524; }
.bay.empty { border-style: dashed; background: transparent; }
.t { display: inline-flex; align-items: center; gap: 3px; i { font-style: normal; font-size: .82em; color: var(--text-3); } }
.t.warning, .t.critical { font-weight: 600; background: none; i { color: inherit; } } .t.warning { color: var(--warn); } .t.critical { color: var(--crit); }
.bay.mini { display: grid; align-content: center; gap: 5px; padding: 5px 7px; min-height: 40px; .l1 { display: flex; align-items: center; gap: 6px; .t { margin-left: auto; } } &.empty { display: flex; align-items: center; justify-content: flex-start; gap: 8px; font-size: var(--fs-s); } }
.bay.heat { display: flex; align-items: center; gap: 4px; padding: 3px 6px; min-height: 26px; .t { margin-left: auto; } .no { font-size: var(--fs-xs); color: var(--text-3); } &.empty { font-size: var(--fs-xs); } }
.bay.full { display: grid; grid-template-columns: 40px minmax(90px, 1fr) 72px 58px 12px 62px; align-items: center; gap: 10px; height: 48px; padding: 0 8px 0 0; overflow: hidden;
  .handle { display: flex; align-items: center; justify-content: center; gap: 5px; height: 100%; background: var(--surface-2); border-right: 1px solid var(--line); }
  .led { width: 5px; height: 5px; border-radius: 50%; border: 1px solid var(--text-3); &.busy { background: var(--accent); border-color: var(--accent); } }
  .id { display: grid; line-height: 1.3; min-width: 0; font-size: var(--fs-s); strong { font-size: var(--fs-m); font-weight: 500; } .k { display: inline-block; vertical-align: -2px; width: 12px; height: 12px; color: var(--text-3); } }
  .use { display: grid; gap: 4px; } .small { font-size: var(--fs-xs); color: var(--text-2); } .io { display: grid; b { display: inline-block; min-width: 4ch; text-align: right; font-weight: 400; color: var(--text); } }
  &.empty { display: flex; padding: 0 12px; } }
</style>
