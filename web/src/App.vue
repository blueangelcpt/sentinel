<script setup lang="ts">
import { watchEffect } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { RefreshCw } from '@lucide/vue'
import { useFleet } from '@/stores/fleet'
import { toast } from '@/lib/use'
import ApplicationShell from '@/components/ApplicationShell.vue'
import EmptyState from '@/components/EmptyState.vue'
import BrandMark from '@/components/BrandMark.vue'
import SignIn from '@/components/SignIn.vue'
const fleet = useFleet(), route = useRoute(), router = useRouter()
watchEffect(() => {
  // The tab title carries the critical count, so a background tab still reports it.
  const n = fleet.criticals.length
  document.title = `${n ? `(${n} critical) ` : ''}${fleet.byId.get(String(route.params.machine ?? ''))?.name ?? route.meta.title ?? 'Overview'} | Sentinel`
})
watchEffect(() => { if (fleet.status === 'ready' && !fleet.machines.length && ['overview', 'machines', 'monitor'].includes(String(route.name))) void router.replace({ name: 'welcome' }) })
</script>
<template>
  <div v-if="fleet.status === 'loading'" class="boot" role="status"><BrandMark :size="72" /><span class="sub">Connecting to the Sentinel server</span></div>
  <div v-else-if="fleet.status === 'failed'" class="boot">
    <EmptyState :icon="RefreshCw" title="The Sentinel server did not answer" :text="`${fleet.failure}. Check that the service is running, then try again.`"><button class="btn primary" type="button" @click="fleet.reload()">Try again</button></EmptyState>
  </div>
  <SignIn v-else-if="fleet.status === 'signin'" />
  <RouterView v-else-if="route.meta.bare" />
  <ApplicationShell v-else><RouterView /></ApplicationShell>
  <Transition name="fade"><div v-if="toast" class="toast" role="status">{{ toast.text }}</div></Transition>
</template>
<style lang="scss">
.boot { min-height: 100dvh; display: grid; place-content: center; justify-items: center; gap: 12px; }
.toast { position: fixed; z-index: 95; left: 50%; bottom: 24px; transform: translateX(-50%); max-width: calc(100vw - 32px); padding: 8px 14px; border: 1px solid #3a5170; border-radius: var(--r-m); background: var(--surface-3); overflow-wrap: anywhere; }
</style>
