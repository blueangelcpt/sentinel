<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Copy, Download, X } from '@lucide/vue'
import type { Os } from '@/telemetry/schema'
import type { PairingTicket } from '@/telemetry/provider'
import { clock } from '@/lib/format'
import { OS } from '@/lib/icons'
import { copy, say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import EmptyState from './EmptyState.vue'
import { osBrand } from '@/lib/brands'
import BrandIcon from './BrandIcon.vue'
const emit = defineEmits<{ paired: [] }>()
const fleet = useFleet(), os = ref<Os | null>(null), ticket = ref<PairingTicket | null>(null), err = ref('')
watch(os, async (o) => { if (!o) return; ticket.value = null; err.value = ''; try { ticket.value = await fleet.provider().startPairing(o) } catch (e) { err.value = `The server could not prepare the instructions. ${e instanceof Error ? e.message : ''}` } })
async function decide(id: string, name: string, yes: boolean) { await fleet.provider().decide(id, yes); say(yes ? `${name} approved` : `${name} rejected`); if (yes) emit('paired') }
</script>
<template>
  <div class="pf">
    <section v-if="fleet.pending.length" class="panel pend"><header><h2>Waiting for approval</h2></header><ul><li v-for="p in fleet.pending" :key="p.id"><BrandIcon :brand="osBrand(p)" :size="18"><component :is="OS[p.os].icon" :size="18" /></BrandIcon><div><strong>{{ p.name }}</strong><p class="sub">{{ p.osVersion }}, <span class="mono">{{ p.ip }}</span></p></div><div><p class="muted">Fingerprint, compare with the agent's output</p><p class="mono">{{ p.fingerprint }}</p></div><button type="button" class="btn primary" @click="decide(p.id, p.name, true)"><Check :size="14" />Approve</button><button type="button" class="btn quiet danger" @click="decide(p.id, p.name, false)"><X :size="14" />Reject</button></li></ul></section>
    <section class="panel"><header><h2>Which system does it run?</h2></header><div class="body oses" role="group" aria-label="Operating system"><button v-for="(o, k) in OS" :key="k" type="button" class="os" :aria-pressed="os === k" @click="os = k"><BrandIcon :brand="osBrand({ os: k, osVersion: '' })" :size="20"><component :is="o.icon" :size="20" /></BrandIcon>{{ o.label }}</button></div></section>
    <section v-if="os" class="panel"><header><h2>On that computer</h2><span v-if="ticket?.code && ticket.expiresAt" class="sub">Code <b class="mono">{{ ticket.code }}</b> works until <span class="mono">{{ clock(ticket.expiresAt, false) }}</span></span></header>
      <EmptyState v-if="err" title="No instructions yet" :text="err" /><p v-else-if="!ticket" class="body sub">Preparing the instructions</p>
      <ol v-else class="body steps"><li v-for="(s, i) in ticket.steps" :key="i"><span class="mono no">{{ i + 1 }}</span><div><p>{{ s.title }}</p><p v-if="s.href" class="dl"><a class="btn" :href="s.href" download><Download :size="14" />Download</a></p><p v-if="s.command" class="cmd"><code class="mono">{{ s.command }}</code><button type="button" class="btn quiet icon" :aria-label="`Copy command for step ${i + 1}`" @click="copy(s.command, 'Command')"><Copy :size="13" /></button></p><p v-if="s.note" class="muted">{{ s.note }}</p></div></li>
        <li><span class="mono no">{{ ticket.steps.length + 1 }}</span><p role="status">{{ fleet.pending.length ? 'A computer is asking to join. Approve it above.' : ticket.code ? 'Waiting for the computer to call in. It will appear here for approval.' : 'That is all. The computer appears on the overview by itself.' }}</p></li></ol></section>
  </div>
</template>
<style scoped lang="scss">.pf { display: grid; gap: 12px; } .pend { border-color: var(--accent); li { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 16px; padding: 10px 12px; > :nth-child(3) { margin-left: auto; font-size: var(--fs-s); } } } .oses { display: flex; flex-wrap: wrap; gap: 8px; } .os { display: flex; align-items: center; gap: 10px; flex: 1 1 130px; height: 44px; padding: 0 14px; border: 1px solid var(--line-strong); border-radius: var(--r-m); &:hover { background: var(--surface-2); } &[aria-pressed='true'] { border-color: var(--accent); background: var(--accent-soft); } }
.steps { display: grid; gap: 14px; li { display: grid; grid-template-columns: 22px minmax(0, 1fr); gap: 8px; } } .dl { margin: 6px 0; } .no { color: var(--text-3); } .cmd { display: flex; align-items: center; gap: 4px; margin: 5px 0; code { flex: 1; min-width: 0; padding: 7px 10px; background: var(--bg); border: 1px solid var(--line); border-radius: var(--r-s); overflow-wrap: anywhere; } }</style>
