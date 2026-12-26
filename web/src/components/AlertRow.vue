<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { BellOff, Check, ChartLine, EllipsisVertical, ExternalLink, SlidersHorizontal, Undo2 } from '@lucide/vue'
import type { Alert } from '@/telemetry/schema'
import { DASH, duration, stamp, text } from '@/lib/format'
import { say, useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import MenuButton, { type MenuItem } from './MenuButton.vue'
import StatusIndicator from './StatusIndicator.vue'

/** `line` for cards and the monitor, `full` for the alert centre. */
const props = defineProps<{ alert: Alert; variant?: 'line' | 'full'; showMachine?: boolean }>()
const fleet = useFleet(), router = useRouter(), now = useNow(10_000)
const m = computed(() => fleet.byId.get(props.alert.machineId))
const reading = computed(() => { const a = props.alert, live = a.sensorKey && a.state !== 'resolved' ? m.value?.sensors[a.sensorKey]?.value : undefined; return live === undefined ? a.reading : live })
const val = computed(() => text(props.alert.quantity, reading.value))
const lim = computed(() => text(props.alert.quantity, props.alert.threshold))
const lasting = computed(() => duration((props.alert.state === 'resolved' ? props.alert.lastAt : now.value) - props.alert.firstAt))
const isLimit = computed(() => !!props.alert.limitClass)
const target = computed(() => { const a = props.alert
  if (a.diskId) return { name: 'disk', params: { machine: a.machineId, disk: a.diskId } }
  const tab = ({ processor: 'processor', graphics: 'graphics', memory: 'memory', storage: 'storage', network: 'network' } as Record<string, string>)[a.component] ?? 'sensors'
  return { name: 'machine', params: { machine: a.machineId, tab }, ...(tab === 'sensors' && a.sensorKey ? { query: { sensor: a.sensorKey } } : {}) } })
const mute = (h: number) => { void fleet.provider().mute(props.alert.id, Date.now() + h * 3_600_000); say(`Muted for ${h === 1 ? '1 hour' : `${h} hours`}`) }
const ack = (on: boolean) => { void fleet.provider().acknowledge(props.alert.id, on); say(on ? 'Alert acknowledged' : 'Alert reopened') }
const menu = computed<MenuItem[]>(() => [
  { label: 'View component', icon: ExternalLink, run: () => void router.push(target.value) },
  ...(props.alert.sensorKey ? [{ label: 'View history', icon: ChartLine, run: () => void router.push({ name: 'performance', query: { s: `${props.alert.machineId}/${props.alert.sensorKey}`, range: '1h' } }) }] : []),
  ...(props.alert.limitClass ? [{ label: 'Edit threshold', icon: SlidersHorizontal, run: () => void router.push({ name: 'settings', params: { section: 'thresholds' }, query: { sensor: `${props.alert.machineId}/${props.alert.sensorKey}` } }) }] : []),
  ...(props.alert.state === 'suppressed' ? [{ label: 'Unmute', icon: Undo2, run: () => void fleet.provider().mute(props.alert.id, null), divider: true }]
    : props.alert.state === 'resolved' ? [] : [{ label: 'Mute for 1 hour', icon: BellOff, run: () => mute(1), divider: true }, { label: 'Mute for 8 hours', icon: BellOff, run: () => mute(8) }, { label: 'Mute for 24 hours', icon: BellOff, run: () => mute(24) }]),
])
</script>
<template>
  <RouterLink v-if="variant === 'line'" class="line" :to="target">
    <StatusIndicator :health="alert.severity" tip="" /><strong v-if="showMachine">{{ m?.name }}</strong>
    <span class="clip">{{ alert.problem }}<span class="sub">, {{ alert.subject }}</span></span><b class="mono v">{{ val }}</b><span class="mono sub d">{{ lasting }}</span>
  </RouterLink>
  <article v-else class="full" :class="[alert.severity, alert.state]">
    <StatusIndicator class="s" :health="alert.severity" label />
    <div class="what"><h3><RouterLink class="mn" :to="{ name: 'machine', params: { machine: alert.machineId } }">{{ m?.name ?? alert.machineId }}</RouterLink></h3><p>{{ alert.subject }}</p></div>
    <div class="prob"><p><strong>{{ alert.problem }}</strong><b class="mono v big">{{ val === DASH ? '' : val }}</b></p>
      <p class="sub"><template v-if="isLimit">{{ alert.severity === 'critical' ? 'Critical' : 'Warning' }} {{ alert.direction === 'below' ? 'at or below' : 'at' }} <span class="mono">{{ lim }}</span></template><template v-else>{{ alert.note }}</template></p></div>
    <dl class="when"><div><dt>{{ alert.state === 'resolved' ? 'Lasted' : 'For' }}</dt><dd class="mono">{{ lasting }}</dd></div><div><dt>First</dt><dd class="mono">{{ stamp(alert.firstAt, now) }}</dd></div><div><dt>Last</dt><dd class="mono">{{ stamp(alert.lastAt, now) }}</dd></div></dl>
    <div class="acts"><span v-if="alert.state === 'acknowledged'" class="sub ackd">Acknowledged{{ alert.acknowledgedAt ? ` ${stamp(alert.acknowledgedAt, now)}` : '' }}</span><span v-if="alert.mutedUntil" class="sub ackd">Muted until {{ stamp(alert.mutedUntil, now) }}</span>
      <button v-if="alert.state === 'active'" type="button" class="btn" @click="ack(true)"><Check :size="14" />Acknowledge</button><button v-if="alert.state === 'acknowledged'" type="button" class="btn quiet" @click="ack(false)">Reopen</button>
      <MenuButton :items="menu" :label="`More actions for ${alert.problem}`"><EllipsisVertical :size="15" /></MenuButton></div>
  </article>
</template>
<style scoped lang="scss">
.line { display: flex; align-items: center; gap: 7px; min-width: 0; min-height: 26px; white-space: nowrap; .v { font-weight: 600; } .d { font-size: .95em; } &:hover .clip { text-decoration: underline; } strong { font-weight: 600; } }
.full.full { color: var(--text); }
.full { display: grid; grid-template-columns: 84px minmax(130px, 1.1fr) minmax(200px, 1.5fr) 330px minmax(170px, auto); gap: 8px 16px; align-items: center; padding: 9px 8px 9px 12px; border-bottom: 1px solid var(--line); &:last-child { border: 0; } h3 a:hover { text-decoration: underline; } }
.full.critical.active { background: var(--crit-soft); } .v { font-weight: 600; } .big { margin-left: 10px; font-size: var(--fs-l); } .critical.active .v { color: var(--crit); } .warning.active .v { color: var(--warn); }
.when { display: grid; grid-template-columns: 1fr 1.15fr 1.15fr; gap: 8px; dt { font-size: var(--fs-xs); color: var(--text-3); } dd { font-size: var(--fs-s); white-space: nowrap; } }
.acts { display: flex; justify-content: flex-end; align-items: center; gap: 4px; .btn { padding: 0 8px; } } .ackd { font-size: var(--fs-s); }
.resolved, .suppressed { .s, strong { opacity: .85; } }
@media (max-width: 1150px) { .full { grid-template-columns: 84px 1fr 1.3fr; } .when { grid-column: 2; } .acts { grid-column: 3; } }
@media (max-width: 700px) { .full { grid-template-columns: 1fr; } .when, .acts { grid-column: auto; } .acts { justify-content: flex-start; } }
</style>
