<script setup lang="ts">
import type { ServerSettings } from '@/telemetry/schema'
import { ref } from 'vue'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
type N = ServerSettings['notifications'][number]
const fleet = useFleet(), err = ref<string | null>(null)
const NAMES = { ntfy: ['ntfy push', 'Topic address'], email: ['Email', 'Send to'], webhook: ['Webhook', 'Address to call'] } as const
async function set(c: N, p: Partial<N>) { const next = { ...c, ...p }; if (next.enabled && !next.target) { err.value = c.channel; if (p.enabled) return } else err.value = null; await fleet.saveServer({ notifications: fleet.server!.notifications.map((x) => (x.channel === c.channel ? next : x)) }); say('Saved') }
</script>
<template>
  <section v-if="!fleet.isDemo" class="panel"><p class="body">This server cannot send notifications yet. Alerts show in the dashboard only.</p></section>
  <section v-if="fleet.isDemo" class="panel"><header><h2>Channels</h2></header><ul><li v-for="c in fleet.server!.notifications" :key="c.channel"><label class="check"><input type="checkbox" :checked="c.enabled" @click.prevent="set(c, { enabled: !c.enabled })" /><strong>{{ NAMES[c.channel][0] }}</strong></label><label class="t">{{ NAMES[c.channel][1] }}<input class="field mono" :value="c.target" :type="c.channel === 'email' ? 'email' : 'url'" @change="set(c, { target: ($event.target as HTMLInputElement).value.trim() })" /></label><label class="t">Send<select class="field" :value="c.minSeverity" @change="set(c, { minSeverity: ($event.target as HTMLSelectElement).value as N['minSeverity'] })"><option value="critical">Critical only</option><option value="warning">Warnings and critical</option></select></label><p v-if="err === c.channel" class="critical" role="alert">Fill in “{{ NAMES[c.channel][1] }}” before turning this on.</p></li></ul></section>
  <section v-if="fleet.isDemo" class="panel"><p class="body sub">Muted and acknowledged alerts do not send. Laptops going offline never send, because leaving the network is normal for them.</p></section>
</template>
<style scoped lang="scss">li { display: grid; grid-template-columns: 130px minmax(0, 1fr) 190px; gap: 6px 16px; align-items: end; padding: 10px 12px; border-bottom: 1px solid var(--line); &:last-child { border: 0; } p { grid-column: 2 / -1; } } strong { font-weight: 500; } .t { display: grid; gap: 4px; color: var(--text-2); font-size: var(--fs-s); .field { width: 100%; } } @media (max-width: 700px) { li { grid-template-columns: 1fr; p { grid-column: auto; } } }</style>
