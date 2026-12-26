<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref } from 'vue'
import { LayoutGrid, Rows3, X } from '@lucide/vue'
import { rem, useMedia, useWidth } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import EmptyState from '@/components/EmptyState.vue'
import EventList from '@/components/EventList.vue'
import MachineCard from '@/components/MachineCard.vue'
import MachineTable from '@/components/MachineTable.vue'
import StatusSummary from '@/components/StatusSummary.vue'

const fleet = useFleet(), prefs = usePrefs()
const grid = ref<HTMLElement | null>(null)
const { width, height } = useWidth(grid)
const FleetTrends = defineAsyncComponent(() => import('@/components/FleetTrends.vue'))
const screen = ref(innerHeight), onSize = () => (screen.value = innerHeight)
onMounted(() => addEventListener('resize', onSize)); onBeforeUnmount(() => removeEventListener('resize', onSize))
/** Room under the cards, in design px. Trends appear only if they fit without scrolling. */
const under = computed(() => (height.value ? (screen.value - height.value) / rem() - 190 - (prefs.pinned.length ? 36 : 0) : 0))
const phone = useMedia('(max-width: 700px)')
const health = ref<'all' | 'issues' | 'offline'>('all'), os = ref('')
const machines = computed(() => fleet.visible.filter((m) => (!os.value || m.os === os.value) && (health.value === 'all' || (health.value === 'issues' ? m.health === 'warning' || m.health === 'critical' : m.connectivity !== 'online'))))
const cols = computed(() => Math.max(1, Math.floor((width.value + 12) / (rem() * (prefs.density === 'compact' ? 412 : 482)))))
const isWide = (m: (typeof machines.value)[number]) => m.role === 'nas' && !!m.bays && cols.value > 1
/** Cells left over in the last row show recent events instead of a hole. */
const spare = computed(() => { const used = machines.value.reduce((a, m) => a + (isWide(m) ? 2 : 1), 0); return cols.value < 3 || machines.value.length > 12 || !fleet.events.length ? 0 : (cols.value - (used % cols.value)) % cols.value })
const scopeName = computed(() => (prefs.scope === 'all' ? '' : prefs.scope.startsWith('group:') ? prefs.scope.slice(6) : fleet.byId.get(prefs.scope.slice(8))?.name ?? ''))
const clear = () => { health.value = 'all'; os.value = ''; prefs.scope = 'all' }
</script>
<template>
  <StatusSummary />
  <div class="page ov">
    <div class="bar">
      <div class="seg" role="group" aria-label="Layout"><button type="button" :aria-pressed="prefs.layout === 'grid'" @click="prefs.layout = 'grid'"><LayoutGrid :size="14" />Cards</button><button type="button" :aria-pressed="prefs.layout === 'table'" @click="prefs.layout = 'table'"><Rows3 :size="14" />Table</button></div>
      <div class="seg" role="group" aria-label="Status filter"><button v-for="(l, k) in { all: 'All', issues: 'With alerts', offline: 'Not online' }" :key="k" type="button" :aria-pressed="health === k" @click="health = k">{{ l }}</button></div>
      <select v-if="!phone" v-model="os" class="field" aria-label="Operating system"><option value="">Any OS</option><option value="windows">Windows</option><option value="linux">Linux</option><option value="macos">macOS</option></select>
      <button v-if="scopeName" type="button" class="btn on" @click="prefs.scope = 'all'">{{ scopeName }}<X :size="13" /><span class="sr">Clear filter</span></button>
      <div v-if="prefs.layout === 'grid' && !phone" class="seg push" role="group" aria-label="Density"><button type="button" :aria-pressed="prefs.density === 'comfortable'" @click="prefs.density = 'comfortable'">Comfortable</button><button type="button" :aria-pressed="prefs.density === 'compact'" @click="prefs.density = 'compact'">Compact</button></div>
    </div>
    <div ref="grid">
      <EmptyState v-if="!machines.length" title="No machines match these filters"><button type="button" class="btn" @click="clear">Clear filters</button></EmptyState>
      <div v-else-if="prefs.layout === 'table'" class="panel tbl"><MachineTable :machines="machines" /></div>
      <div v-else-if="width" class="grid" :style="{ '--cols': cols }">
        <MachineCard v-for="m in machines" :key="m.id" :machine="m" :density="prefs.density" :wide="isWide(m)" :style="isWide(m) ? { gridColumn: 'span 2' } : undefined" />
        <section v-if="spare" class="spare" :style="{ gridColumn: `span ${spare}` }"><header><h2>Recent events</h2><RouterLink class="link" :to="{ name: 'events' }">All events</RouterLink></header><EventList :events="fleet.events.slice(0, 8)" dense /></section>
      </div>
    </div>
    <FleetTrends v-if="under > 420 && width / rem() > 1000 && machines.some((m) => m.connectivity === 'online')" :machines="machines" :height="Math.min(420, under - 250)" />
  </div>
</template>
<style scoped lang="scss">
.ov { gap: 10px; padding-top: 10px; } .grid { display: grid; grid-template-columns: repeat(var(--cols), minmax(0, 1fr)); grid-auto-flow: dense; gap: 12px; }
.tbl { overflow: clip; --dt-max: calc(100dvh - 190px); }
.spare { min-width: 0; max-height: 320px; overflow: hidden; header { display: flex; justify-content: space-between; align-items: center; height: 34px; padding: 0 12px; h2 { font-size: var(--fs-m); } } }
</style>
