<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Expand, LogOut, MonitorPlay, Radio, Settings, SlidersHorizontal, Unplug } from '@lucide/vue'
import { clock } from '@/lib/format'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import DeviceSelector from './DeviceSelector.vue'
import MenuButton, { type MenuItem } from './MenuButton.vue'
import SearchPalette from './SearchPalette.vue'
import StatusIndicator from './StatusIndicator.vue'

const fleet = useFleet(), prefs = usePrefs(), route = useRoute(), router = useRouter()
const title = computed(() => ({ machine: 'Machines', disk: 'Storage' })[String(route.name)] ?? route.meta.title)
const full = () => { if (document.fullscreenElement) void document.exitFullscreen(); else document.documentElement.requestFullscreen?.().catch(() => undefined) }
const menu = computed<MenuItem[]>(() => [
  { label: 'Comfortable density', checked: prefs.density === 'comfortable', run: () => (prefs.density = 'comfortable') },
  { label: 'Compact density', checked: prefs.density === 'compact', run: () => (prefs.density = 'compact') },
  { label: 'Network in Mb/s', checked: prefs.bits, run: () => (prefs.bits = !prefs.bits), divider: true },
  { label: 'Mask serial numbers', checked: prefs.maskSerials, run: () => (prefs.maskSerials = !prefs.maskSerials) },
  { label: 'Toggle browser full screen', icon: Expand, run: full, divider: true },
  ...(fleet.isDemo ? [{ label: fleet.link === 'lost' ? 'Demo: reconnect server' : 'Demo: disconnect server', icon: fleet.link === 'lost' ? Radio : Unplug, run: () => fleet.provider().demo?.setConnected(fleet.link === 'lost') }] : []),
  { label: 'All settings', icon: Settings, run: () => void router.push({ name: 'settings' }) },
  ...(fleet.session?.user ? [{ label: `Sign out ${fleet.session.user}`, icon: LogOut, run: () => void fleet.signOut(), divider: true }] : []),
])
</script>
<template>
  <header class="top">
    <h1 class="clip">{{ title }}</h1>
    <DeviceSelector />
    <SearchPalette />
    <span class="gap" />
    <RouterLink v-if="fleet.criticals.length" class="critlink" :to="{ name: 'alerts' }"><StatusIndicator health="critical" tip="Open alerts" />{{ fleet.criticals.length }} critical</RouterLink>
    <span class="live" :class="fleet.link" v-tip="fleet.link === 'live' ? 'Connected to the Sentinel server' : 'Readings are frozen'">
      <StatusIndicator :connectivity="fleet.link === 'live' ? 'online' : fleet.link === 'lost' ? 'offline' : 'pending'" tip="" />
      <span>{{ fleet.link === 'live' ? 'Live' : fleet.link === 'lost' ? 'Frozen' : 'Connecting' }}</span>
      <span v-if="fleet.link === 'live'" class="every muted">every {{ fleet.server?.sampleSeconds }} s</span>
      <time class="mono">{{ fleet.lastFrameAt ? clock(fleet.lastFrameAt) : '' }}</time>
    </span>
    <RouterLink class="btn quiet" :to="{ name: 'monitor' }" aria-label="Open full-screen monitor" v-tip="'Full-screen monitor'"><MonitorPlay :size="16" /></RouterLink>
    <MenuButton :items="menu" label="Display options"><SlidersHorizontal :size="16" /></MenuButton>
  </header>
</template>
<style scoped lang="scss">
.top { position: sticky; top: 0; z-index: 30; display: flex; align-items: center; gap: 10px; height: 48px; padding: 0 12px 0 16px; background: var(--bg); border-bottom: 1px solid var(--line); }
h1 { font-size: var(--fs-l); font-weight: 600; margin-right: 6px; flex: 0 1 auto; }
.gap { flex: 1; }
.live { display: flex; align-items: center; gap: 6px; white-space: nowrap; time { color: var(--text-2); min-width: 8ch; } &.lost { color: var(--warn); time { color: inherit; text-decoration: line-through; } } }
.critlink { display: flex; align-items: center; gap: 6px; height: 24px; padding: 0 9px; border-radius: var(--r-s); background: var(--crit-solid); color: #fff; font-weight: 500; white-space: nowrap; :deep(.st) { color: #fff; } &:hover { background: #c92f36; } }
:deep(.btn.quiet) { padding: 0 6px; min-width: 28px; }
@media (max-width: 1000px) { .every { display: none; } }
@media (max-width: 700px) { .top { gap: 6px; padding: 0 8px 0 12px; } .live time, .live > span:nth-child(2) { display: none; } .live.lost > span:nth-child(2) { display: inline; } :deep(.ds) { width: 110px; } h1 { font-size: var(--fs-m); } .critlink { font-size: 0; gap: 0; padding: 0 7px; } }
@media (max-width: 480px) { :deep(.ds) { display: none; } }
</style>
