<script setup lang="ts">
import { Activity, Bell, HardDrive, LayoutGrid, PanelLeftClose, PanelLeftOpen, ScrollText, Server, Settings, Thermometer } from '@lucide/vue'
import { useRoute } from 'vue-router'
import { vTip } from '@/lib/tip'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import BrandMark from './BrandMark.vue'
const fleet = useFleet(), prefs = usePrefs(), route = useRoute()
const items = [
  { name: 'overview', label: 'Overview', icon: LayoutGrid }, { name: 'machines', label: 'Machines', icon: Server }, { name: 'storage', label: 'Storage', icon: HardDrive },
  { name: 'temperatures', label: 'Temperatures', icon: Thermometer }, { name: 'performance', label: 'Performance', icon: Activity },
  { name: 'alerts', label: 'Alerts', icon: Bell }, { name: 'events', label: 'Events', icon: ScrollText }, { name: 'settings', label: 'Settings', icon: Settings },
]
</script>
<template>
  <nav class="rail" :class="{ wide: prefs.navExpanded }" aria-label="Main">
    <RouterLink to="/" class="brand" aria-label="Sentinel, overview"><BrandMark v-if="prefs.navExpanded" class="full" variant="horizontal" :size="168" /><BrandMark class="mark" :size="30" /></RouterLink>
    <ul>
      <li v-for="i in items" :key="i.name">
        <RouterLink :to="{ name: i.name }" class="item" :class="{ on: route.meta.nav === i.name }" :aria-current="route.meta.nav === i.name ? 'page' : undefined" v-tip="prefs.navExpanded ? null : i.label">
          <component :is="i.icon" class="ic" /><span class="t">{{ i.label }}</span>
          <span v-if="i.name === 'alerts' && fleet.open.length" class="count mono" :class="{ crit: fleet.criticals.length }">{{ fleet.open.length }}<span class="sr"> active alerts, {{ fleet.criticals.length }} critical</span></span>
        </RouterLink>
      </li>
    </ul>
    <button type="button" class="item fold" :aria-expanded="prefs.navExpanded" @click="prefs.navExpanded = !prefs.navExpanded" v-tip="prefs.navExpanded ? null : 'Expand navigation'">
      <component :is="prefs.navExpanded ? PanelLeftClose : PanelLeftOpen" class="ic" /><span class="t">Collapse</span>
    </button>
  </nav>
</template>
<style scoped lang="scss">
.rail { position: sticky; top: 0; z-index: 40; display: flex; flex-direction: column; width: 52px; height: 100dvh; padding: 0 6px 8px; background: var(--nav); border-right: 1px solid var(--line); }
.wide { width: 200px; .mark { display: none; } }
.brand { display: flex; align-items: center; height: 60px; margin-bottom: 4px; } .wide .brand { padding-left: 4px; } .rail:not(.wide) .brand { justify-content: center; }
.rail:not(.wide) .t { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
.item { position: relative; display: flex; align-items: center; gap: 10px; width: 100%; height: 34px; padding: 0 11px; margin-bottom: 2px; border-radius: var(--r-m); color: var(--text-2); white-space: nowrap; transition: background var(--t);
  &:hover { background: var(--surface-2); color: var(--text); } &.on { background: var(--surface-3); color: var(--text); .ic { color: var(--accent); } } }
.ic { width: 17px; height: 17px; stroke-width: 1.6; }
.count { margin-left: auto; min-width: 20px; padding: 0 5px; border-radius: 9px; text-align: center; font-size: var(--fs-xs); line-height: 18px; background: var(--warn); color: #1c1503; font-weight: 600; &.crit { background: var(--crit-solid); color: #fff; } }
.rail:not(.wide) .count { position: absolute; top: 1px; right: 1px; min-width: 16px; line-height: 15px; padding: 0 4px; font-size: 10px; }
.fold { margin-top: auto; }
@media (max-width: 700px) {
  .rail, .rail.wide { position: fixed; inset: auto 0 0; width: auto; height: auto; padding: 4px 4px calc(4px + env(safe-area-inset-bottom)); border: 0; border-top: 1px solid var(--line); .brand, .fold { display: none; }
    ul { display: flex; } li { flex: 1; min-width: 0; } .t { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
    .item { height: 44px; margin: 0; padding: 0; justify-content: center; } .ic { width: 20px; height: 20px; } .count { position: absolute; top: 2px; right: calc(50% - 20px); min-width: 16px; line-height: 15px; padding: 0 4px; } }
}
</style>
