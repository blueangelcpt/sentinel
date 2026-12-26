<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowLeft, Copy } from '@lucide/vue'
import { isLive } from '@/lib/derive'
import { bayName, DASH, day, fmtCapacity, hours, maskSerial, stamp } from '@/lib/format'
import { DISK } from '@/lib/icons'
import { preset } from '@/lib/ranges'
import { copy } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import AlertRow from '@/components/AlertRow.vue'
import DiskBay from '@/components/DiskBay.vue'
import EmptyState from '@/components/EmptyState.vue'
import HistoryChart from '@/components/HistoryChart.vue'
import MetricValue from '@/components/MetricValue.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import TemperatureValue from '@/components/TemperatureValue.vue'
import TimeRangeSelector from '@/components/TimeRangeSelector.vue'
import { diskBrand, diskMaker } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'
const fleet = useFleet(), prefs = usePrefs(), route = useRoute(), range = ref(preset('24h')), long = ref(preset('90d'))
const m = computed(() => fleet.byId.get(String(route.params.machine))), d = computed(() => m.value?.disks.find((x) => x.id === route.params.disk))
const k = (s: string) => `disk.${d.value?.id}.${s}`, id = (s: string) => `${m.value?.id}/${k(s)}`
const cap = (n: number | null) => { if (n === null) return DASH; const x = fmtCapacity(n); return `${Number(x.n)} ${x.u}` }
const used = computed(() => (d.value?.usageAttributable ? m.value?.sensors[k('used')]?.value ?? null : null))
const vols = computed(() => m.value?.volumes.filter((v) => d.value && v.kind === 'filesystem' && v.diskIds.includes(d.value.id)) ?? [])
const pools = computed(() => m.value?.volumes.filter((v) => d.value && v.kind === 'pool' && v.diskIds.includes(d.value.id)) ?? [])
const alerts = computed(() => fleet.alertsOf(m.value?.id ?? '').filter((a) => a.diskId === d.value?.id))
const SM = { passed: ['healthy', 'SMART passed'], attention: ['warning', 'Needs attention'], failed: ['critical', 'SMART failed'], unavailable: ['unknown', 'SMART unavailable'] } as const
const attrs = computed(() => [...(d.value?.attributes ?? [])].sort((a, b) => Number(b.state !== 'ok') - Number(a.state !== 'ok') || a.id - b.id))
/** Collapses repeated samples into the moments the value changed. */
const changes = computed(() => attrs.value.flatMap((a) => (a.history ?? []).flatMap((h, i, all) => (i && all[i - 1]!.raw !== h.raw ? [{ at: h.at, name: a.name, from: all[i - 1]!.raw, to: h.raw }] : []))).sort((a, b) => b.at - a.at))
</script>
<template>
  <EmptyState v-if="!m || !d" title="This disk is no longer reported" text="It may have been removed from its machine." />
  <div v-else class="page">
    <header class="bar hd"><RouterLink class="btn quiet" :to="{ name: 'machine', params: { machine: m.id, tab: 'storage' } }"><ArrowLeft :size="14" />{{ m.name }}</RouterLink><component :is="DISK[d.kind].icon" :size="20" /><h2>{{ d.bay ? `${bayName(d.bay)}, ` : '' }}{{ d.label }}</h2><span class="sub"><BrandIcon :brand="diskBrand(d)" :size="16" /> {{ d.vendor }} {{ d.model }}</span><StatusIndicator :health="SM[d.smart][0]" tip="" /><span>{{ SM[d.smart][1] }}</span><span v-if="!isLive(m)" class="muted">Last known {{ m.lastSeenAt ? stamp(m.lastSeenAt) : '' }}</span></header>
    <section v-if="alerts.length || d.smartDetail" class="panel warnp"><AlertRow v-for="a in alerts" :key="a.id" :alert="a" variant="full" /><p v-if="d.smartDetail" class="body sub">{{ d.smartDetail }}</p></section>
    <div class="cols">
      <div class="stack">
        <section class="panel"><dl class="stats"><div><dt>Temperature</dt><dd><TemperatureValue :machine="m" :k="k('temp')" /></dd></div><div><dt>Read</dt><dd><MetricValue :machine="m" :k="k('read')" /></dd></div><div><dt>Write</dt><dd><MetricValue :machine="m" :k="k('write')" /></dd></div><div><dt>Used</dt><dd class="mono">{{ cap(used) }}</dd></div><div><dt>Power-on</dt><dd class="mono">{{ d.powerOnHours === null ? DASH : `${hours(d.powerOnHours)} h` }}</dd></div></dl></section>
        <TimeRangeSelector v-model="range" />
        <section class="panel chart"><HistoryChart title="Temperature" quantity="temperature" :traces="[{ id: id('temp'), label: d.label }]" :limits="fleet.limitFor(m.id, m.sensors[k('temp')])" :range="range" events tools @zoom="(a, b) => (range = { id: 'custom', from: a, to: b, live: false })" /></section>
        <section class="panel chart"><HistoryChart title="Activity" quantity="diskrate" :traces="[{ id: id('read'), label: 'Read' }, { id: id('write'), label: 'Write' }]" :range="range" tools @zoom="(a, b) => (range = { id: 'custom', from: a, to: b, live: false })" /></section>
        <section v-if="d.usageAttributable && m.sensors[k('used')]" class="panel chart"><HistoryChart title="Space used, last 90 days" quantity="capacity" group="capacity" :traces="[{ id: id('used'), label: 'Used' }]" :range="long" :height="120" /></section>
        <section class="panel"><header><h2>SMART attributes</h2><span class="muted">Raw values from the drive. Sentinel does not calculate a health score.</span></header>
          <div v-if="attrs.length" class="sc" tabindex="0"><table class="sm"><thead><tr><th>ID</th><th>Attribute</th><th class="n">Value</th><th class="n">Worst</th><th class="n">Threshold</th><th class="n">Raw</th><th>State</th></tr></thead><tbody><tr v-for="a in attrs" :key="a.id" :class="a.state"><td class="mono muted">{{ a.id }}</td><td>{{ a.name }}</td><td class="mono n">{{ a.value ?? DASH }}</td><td class="mono n">{{ a.worst ?? DASH }}</td><td class="mono n">{{ a.threshold ?? DASH }}</td><td class="mono n raw">{{ a.raw }}</td><td><span v-if="a.state === 'ok'" class="muted">Steady</span><span v-else class="fl"><StatusIndicator :health="a.state === 'failing' ? 'critical' : 'warning'" tip="" />{{ a.state === 'failing' ? 'Failing' : 'Getting worse' }}</span></td></tr></tbody></table></div><EmptyState v-else title="No SMART data" :text="d.smartDetail ?? 'This drive does not report SMART attributes.'" /></section>
      </div>
      <div class="stack">
        <section v-if="m.bays && d.bay" class="panel"><header><h2>Where it is</h2></header><div class="body loc" :style="{ '--c': m.bays.columns, '--r': Math.ceil(m.bays.count / m.bays.columns) }"><span v-for="(s, i) in m.bayLayout" :key="i" :class="{ here: s === d.id, none: !s }"><DiskBay v-if="s" :machine="m" :disk="m.disks.find((x) => x.id === s) ?? null" :slot-no="i + 1" variant="heat" /><span v-else class="mono muted em">{{ String(i + 1).padStart(2, '0') }}</span></span></div></section>
        <section class="panel"><header><h2>Identification</h2></header><dl class="facts body"><dt>Machine</dt><dd>{{ m.name }}</dd><dt>Bay</dt><dd>{{ d.bay ? bayName(d.bay) : 'Not in a bay' }}</dd><dt>Type</dt><dd>{{ DISK[d.kind].label }}</dd><dt>Maker</dt><dd><BrandIcon :brand="diskBrand(d)" /> {{ diskMaker(d) || DASH }}</dd><dt>Model</dt><dd class="mono">{{ d.model }}</dd><dt>Serial</dt><dd class="mono ser">{{ prefs.maskSerials ? maskSerial(d.serial) : d.serial }}<button type="button" class="btn quiet icon" aria-label="Copy full serial number" @click="copy(d.serial, 'Serial number')"><Copy :size="13" /></button></dd><dt>Firmware</dt><dd class="mono">{{ d.firmware }}</dd><dt>Interface</dt><dd>{{ d.interface }}</dd><dt>Capacity</dt><dd class="mono">{{ cap(d.capacityBytes) }}</dd><dt>Device</dt><dd class="mono muted">{{ d.device }}</dd></dl></section>
        <section class="panel"><header><h2>Used by</h2></header><dl class="facts body"><template v-for="v in vols" :key="v.id"><dt>Filesystem</dt><dd>{{ v.label }}, {{ v.fs }} at <span class="mono">{{ v.mount }}</span><span v-if="v.note" class="sub"><br />{{ v.note }}</span></dd></template><template v-for="p in pools" :key="p.id"><dt>Pool</dt><dd><RouterLink class="link" :to="{ name: 'storage', params: { view: 'pools' } }">{{ p.label }}</RouterLink>, {{ p.technology }}, {{ p.diskIds.length === 1 ? 'only member' : `one of ${p.diskIds.length} members` }}</dd></template></dl></section>
        <section v-if="changes.length" class="panel"><header><h2>Attribute changes</h2></header><ul class="body ch"><li v-for="c in changes" :key="c.at + c.name"><time class="mono muted">{{ day(c.at) }}</time><span>{{ c.name }}</span><span class="mono"><span class="muted">{{ c.from }} to</span> <b>{{ c.to }}</b></span></li></ul></section>
      </div>
    </div>
  </div>
</template>
<style scoped lang="scss">
@use './machine/shared.scss'; .hd h2 { font-size: var(--fs-xl); } .cols { display: grid; grid-template-columns: minmax(0, 1fr) 380px; gap: 12px; align-items: start; } .warnp { border-color: #9a7a24; }
.sc { position: relative; overflow-x: auto; } .sm { width: 100%; border-collapse: collapse; th, td { padding: 6px 12px; text-align: left; border-bottom: 1px solid var(--line); font-weight: 400; white-space: nowrap; } th { color: var(--text-3); font-size: var(--fs-s); } .n { text-align: right; } tr:last-child td { border: 0; } .deteriorating { background: var(--warn-soft); .raw { color: var(--warn); font-weight: 600; } } .failing { background: var(--crit-soft); .raw { color: var(--crit); font-weight: 600; } } } .fl { display: flex; gap: 6px; align-items: center; }
.loc { display: grid; grid-auto-flow: column; grid-template-columns: repeat(var(--c), 1fr); grid-template-rows: repeat(var(--r), auto); gap: 4px; .here { outline: 2px solid var(--accent); border-radius: var(--r-s); outline-offset: 1px; } .em { display: block; padding: 3px 6px; min-height: 26px; border: 1px dashed var(--line); border-radius: var(--r-s); font-size: var(--fs-xs); } }
.ser { display: flex; align-items: center; gap: 4px; .btn { height: 20px; } } .ch li { display: grid; grid-template-columns: 60px 1fr auto; gap: 8px; padding: 3px 0; } @media (max-width: 1100px) { .cols { grid-template-columns: minmax(0, 1fr); } }
</style>
