<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Copy } from '@lucide/vue'
import { isLive } from '@/lib/derive'
import { clock, DASH, duration, stamp } from '@/lib/format'
import { ROLE } from '@/lib/icons'
import { preset } from '@/lib/ranges'
import { copy, useNow } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import EmptyState from '@/components/EmptyState.vue'
import EventList from '@/components/EventList.vue'
import SensorTable from '@/components/SensorTable.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import TimeRangeSelector from '@/components/TimeRangeSelector.vue'
import OverviewTab from './machine/OverviewTab.vue'
import ProcessorTab from './machine/ProcessorTab.vue'
import GraphicsTab from './machine/GraphicsTab.vue'
import MemoryTab from './machine/MemoryTab.vue'
import StorageTab from './machine/StorageTab.vue'
import NetworkTab from './machine/NetworkTab.vue'
import HardwareTab from './machine/HardwareTab.vue'
import HistoryTab from './machine/HistoryTab.vue'
import { osBrand } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'

const TABS = { overview: 'Overview', processor: 'Processor', graphics: 'Graphics', memory: 'Memory', storage: 'Storage', network: 'Network', sensors: 'Sensors', hardware: 'Hardware', history: 'History', events: 'Events' }
const VIEWS = { overview: OverviewTab, processor: ProcessorTab, graphics: GraphicsTab, memory: MemoryTab, storage: StorageTab, network: NetworkTab, hardware: HardwareTab, history: HistoryTab }
const fleet = useFleet(), route = useRoute(), router = useRouter(), now = useNow(1000)
const m = computed(() => fleet.byId.get(String(route.params.machine)))
const tab = computed(() => (String(route.params.tab || 'overview') in TABS ? (String(route.params.tab || 'overview') as keyof typeof TABS) : 'overview'))
/** An unreachable machine opens on the hour before it went quiet, not on an empty one. */
const initial = () => { const x = m.value; return x && !isLive(x) && x.lastSeenAt ? { id: 'custom', from: x.lastSeenAt - 3_600_000, to: x.lastSeenAt, live: false } : preset('1h') }
const range = ref(initial())
watch(() => m.value?.id, () => (range.value = initial()))
const charts = computed(() => !['sensors', 'hardware', 'events'].includes(tab.value))
const zoom = (from: number, to: number) => (range.value = { id: 'custom', from, to, live: false })
</script>
<template>
  <EmptyState v-if="!m" title="This machine is not enrolled" text="It may have been renamed or removed."><button type="button" class="btn" @click="router.push({ name: 'machines' })">See all machines</button></EmptyState>
  <template v-else>
    <header class="mh">
      <div class="r1"><component :is="ROLE[m.icon ?? m.role].icon" class="ic" /><h2>{{ m.name }}</h2><StatusIndicator :connectivity="m.connectivity" label /><StatusIndicator v-if="isLive(m)" :health="m.health" label />
        <dl><div><dt>System</dt><dd><BrandIcon :brand="osBrand(m)" /> {{ m.osVersion }}</dd></div><div><dt>Address</dt><dd><button type="button" class="mono ip" :aria-label="`Copy ${m.ip}`" @click="copy(m.ip, 'IP address')">{{ m.ip }}<Copy :size="11" /></button></dd></div>
          <div><dt>Uptime</dt><dd class="mono">{{ isLive(m) && m.bootedAt ? duration(now - m.bootedAt) : DASH }}</dd></div><div><dt>{{ isLive(m) ? 'Updated' : 'Last seen' }}</dt><dd class="mono" :class="{ off: !isLive(m) }">{{ m.lastSeenAt ? (isLive(m) ? clock(m.lastSeenAt) : `${duration(now - m.lastSeenAt)} ago`) : DASH }}</dd></div><div><dt>Agent</dt><dd class="mono">{{ m.agentVersion }}</dd></div></dl></div>
      <nav class="tabs" aria-label="Machine sections"><RouterLink v-for="(l, k) in TABS" :key="k" :to="{ name: 'machine', params: { machine: m.id, tab: k === 'overview' ? '' : k } }" :class="{ on: tab === k }" :aria-current="tab === k ? 'page' : undefined" replace>{{ l }}</RouterLink></nav>
    </header>
    <div class="page" :key="m.id">
      <p v-if="!isLive(m)" class="stale">{{ m.name }} is {{ m.connectivity }}. These are its last known readings<template v-if="m.lastSeenAt"> from <span class="mono">{{ stamp(m.lastSeenAt) }}</span></template>, not live values.</p>
      <TimeRangeSelector v-if="charts" v-model="range" />
      <SensorTable v-if="tab === 'sensors'" :machine="m" :focus="String(route.query.sensor ?? '')" />
      <div v-else-if="tab === 'events'" class="panel"><EventList v-if="fleet.events.some((e) => e.machineId === m!.id)" :events="fleet.events.filter((e) => e.machineId === m!.id)" hide-machine /><EmptyState v-else title="No events recorded for this machine" /></div>
      <component :is="VIEWS[tab]" v-else :machine="m" :range="range" @zoom="zoom" />
    </div>
  </template>
</template>
<style scoped lang="scss">
.mh { position: sticky; top: 48px; z-index: 20; background: var(--nav); border-bottom: 1px solid var(--line); padding: 8px 16px 0; }
.r1 { display: flex; flex-wrap: wrap; align-items: center; gap: 6px 14px; .ic { width: 20px; height: 20px; stroke-width: 1.5; color: var(--text-2); margin-right: -4px; } h2 { font-size: var(--fs-xl); } dl { display: flex; flex-wrap: wrap; gap: 4px 24px; margin-left: auto; > div { display: flex; gap: 7px; } dt { color: var(--text-3); } } } .ip { display: inline-flex; align-items: center; gap: 5px; svg { color: var(--text-3); } &:hover { color: var(--accent); } } .off { color: var(--off); }
.tabs { display: flex; gap: 2px; margin: 6px -8px 0; overflow-x: auto; a { padding: 6px 10px 7px; color: var(--text-2); white-space: nowrap; border-bottom: 2px solid transparent; &:hover { color: var(--text); } &.on { color: var(--text); border-color: var(--accent); font-weight: 500; } &:focus-visible { outline-offset: -2px; } } }
.stale { padding: 7px 12px; border: 1px dashed var(--off); border-radius: var(--r-m); color: var(--text-2); }
@media (max-width: 700px) { .mh { position: static; } .r1 dl { margin: 0; gap: 2px 16px; } }
</style>
