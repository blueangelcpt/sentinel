<script setup lang="ts">
import { onBeforeUnmount, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import ConnectionBanner from './ConnectionBanner.vue'
import NavigationRail from './NavigationRail.vue'
import TopBar from './TopBar.vue'
const fleet = useFleet(), prefs = usePrefs(), router = useRouter()
const key = (e: KeyboardEvent) => {
  if (e.ctrlKey || e.metaKey || e.altKey || (e.target as HTMLElement).closest?.('input,textarea,select,dialog,[role=menu]')) return
  if (e.key === '[') prefs.navExpanded = !prefs.navExpanded
  if (e.key === 'm') void router.push({ name: 'monitor' })
}
onMounted(() => addEventListener('keydown', key)); onBeforeUnmount(() => removeEventListener('keydown', key))
const skip = () => { const m = document.getElementById('main'); m?.focus() }
</script>
<template>
  <div class="shell">
    <button type="button" class="skip btn primary" @click="skip">Skip to content</button>
    <NavigationRail />
    <div class="col">
      <TopBar /><ConnectionBanner />
      <main id="main" tabindex="-1" :class="{ frozen: fleet.link === 'lost' }"><slot /></main>
    </div>
  </div>
</template>
<style scoped lang="scss">
.shell { display: flex; min-height: 100dvh; } .col { flex: 1; min-width: 0; } main { outline: 0; }
.frozen { filter: saturate(.25); }
.skip { position: fixed; z-index: 99; top: 8px; left: 8px; &:not(:focus) { transform: translateY(-60px); } }
@media (max-width: 700px) { .col { padding-bottom: 56px; } }
</style>
