<script setup lang="ts">
import { ref } from 'vue'
import { ChevronDown, ChevronRight } from '@lucide/vue'
import type { Machine, Role } from '@/telemetry/schema'
import { ROLE } from '@/lib/icons'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import CapabilityList from '@/components/CapabilityList.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
const fleet = useFleet(), open = ref<string | null>(null), confirm = ref<string | null>(null)
const save = async (m: Machine, p: Parameters<ReturnType<typeof fleet.provider>['updateMachine']>[1]) => { await fleet.provider().updateMachine(m.id, p); say('Saved') }
const str = (e: Event) => (e.target as HTMLInputElement).value.trim()
const rename = (m: Machine, e: Event) => { const v = str(e); if (v && v !== m.name) void save(m, { name: v }); else (e.target as HTMLInputElement).value = m.name }
const revoke = async (m: Machine) => { await fleet.provider().revoke(m.id); confirm.value = null; say(`${m.name} removed`) }
const issues = (m: Machine) => m.capabilities.filter((c) => c.state !== 'ok' && c.state !== 'unsupported').length
</script>
<template>
  <section class="panel"><header><h2>Enrolled computers</h2><RouterLink class="btn" :to="{ name: 'settings', params: { section: 'add' } }">Add a computer</RouterLink></header>
    <ul><li v-for="m in fleet.ordered" :key="m.id">
      <button type="button" class="row" :aria-expanded="open === m.id" @click="open = open === m.id ? null : m.id"><component :is="open === m.id ? ChevronDown : ChevronRight" :size="14" class="muted" /><component :is="ROLE[m.icon ?? m.role].icon" :size="16" /><strong>{{ m.name }}</strong><StatusIndicator :connectivity="m.connectivity" label /><span class="sub gr">{{ m.group }}</span><span class="mono muted ip">{{ m.ip }}</span><span class="mono muted">{{ m.agentVersion }}</span><span class="iss" :class="{ warning: issues(m) }">{{ issues(m) ? `${issues(m)} to fix` : '' }}</span></button>
      <div v-if="open === m.id" class="ed"><div class="form"><label>Name<input class="field" :value="m.name" maxlength="40" @change="rename(m, $event)" /></label><label>Role<select class="field" :value="m.role" @change="save(m, { role: str($event) as Role })"><option v-for="(r, k) in ROLE" :key="k" :value="k">{{ r.label }}</option></select></label><label>Group<input class="field" list="groups" :value="m.group" @change="str($event) && save(m, { group: str($event) })" /></label>
        <fieldset><legend>Icon</legend><span class="ics"><button v-for="(r, k) in ROLE" :key="k" type="button" class="btn quiet icon" :aria-pressed="(m.icon ?? m.role) === k" :aria-label="r.label" @click="save(m, { icon: k })"><component :is="r.icon" :size="16" /></button></span></fieldset></div>
        <div class="panel"><header><h3>Agent {{ m.agentVersion }}</h3></header><CapabilityList :machine="m" /></div>
        <div class="bar"><template v-if="confirm === m.id"><span>Revoke this agent's credentials and remove {{ m.name }}? It must be paired again to return.</span><button type="button" class="btn danger" @click="revoke(m)">Revoke and remove</button><button type="button" class="btn quiet" @click="confirm = null">Keep</button></template><button v-else type="button" class="btn danger" @click="confirm = m.id">Revoke credentials</button></div></div></li></ul><datalist id="groups"><option v-for="g in fleet.groups" :key="g" :value="g" /></datalist></section>
</template>
<style scoped lang="scss">li { border-bottom: 1px solid var(--line); &:last-child { border: 0; } } .row { display: grid; grid-template-columns: 14px 16px minmax(100px, 1fr) 100px 110px 110px 50px 64px; align-items: center; gap: 10px; width: 100%; min-height: 38px; padding: 0 12px; &:hover { background: var(--surface-2); } strong { font-weight: 500; } } .ed { display: grid; gap: 12px; padding: 4px 12px 14px 38px; } .form { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 10px; label { display: grid; gap: 4px; color: var(--text-2); .field { width: 100%; } } fieldset { border: 0; margin: 0; padding: 0; legend { color: var(--text-2); padding: 0; margin-bottom: 4px; } } } .ics { display: flex; } @media (max-width: 700px) { .row { grid-template-columns: 14px 16px 1fr auto; > .gr, > .mono, > .iss { display: none; } } .ed { padding-left: 12px; } }</style>
