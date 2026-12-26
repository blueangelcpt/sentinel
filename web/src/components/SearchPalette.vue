<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue'
import { useRouter, type RouteLocationRaw } from 'vue-router'
import { Search } from '@lucide/vue'
import { bayName } from '@/lib/format'
import { COMPONENT, DISK, ROLE } from '@/lib/icons'
import { useFleet } from '@/stores/fleet'
const fleet = useFleet(), router = useRouter()
const dlg = ref<HTMLDialogElement | null>(null), q = ref(''), at = ref(0)
interface Hit { id: string; icon: Component; title: string; sub: string; to: RouteLocationRaw }
const hits = computed<Hit[]>(() => {
  const words = q.value.toLowerCase().split(/\s+/).filter(Boolean)
  const ok = (...s: (string | null)[]) => { const t = s.join(' ').toLowerCase(); return words.every((w) => t.includes(w)) }
  const out: Hit[] = []
  for (const m of fleet.ordered) if (ok(m.name, m.ip, m.cpu.model, m.osVersion, m.group)) out.push({ id: m.id, icon: ROLE[m.icon ?? m.role].icon, title: m.name, sub: `${m.cpu.short}, ${m.ip}`, to: { name: 'machine', params: { machine: m.id } } })
  if (!words.length) return out
  for (const m of fleet.ordered) for (const d of m.disks) if (ok(m.name, d.label, d.model, d.serial, d.vendor, bayName(d.bay), d.device)) out.push({ id: `${m.id}/${d.id}`, icon: DISK[d.kind].icon, title: `${d.bay ? bayName(d.bay) + ', ' : ''}${d.label}`, sub: `${m.name}, ${d.model}, ${d.serial}`, to: { name: 'disk', params: { machine: m.id, disk: d.id } } })
  for (const m of fleet.ordered) for (const s of Object.values(m.sensors)) if (!s.key.startsWith('core.') && ok(m.name, s.label)) out.push({ id: `${m.id}/${s.key}`, icon: COMPONENT[s.component].icon, title: s.label, sub: `${m.name}, sensor`, to: { name: 'machine', params: { machine: m.id, tab: 'sensors' }, query: { sensor: s.key } } })
  return out.slice(0, 40)
})
watch(q, () => (at.value = 0))
async function open() { q.value = ''; at.value = 0; dlg.value?.showModal(); await nextTick() }
function go(h: Hit | undefined) { if (!h) return; dlg.value?.close(); void router.push(h.to) }
function move(d: number) { const n = hits.value.length; if (n) at.value = (at.value + d + n) % n; void nextTick(() => document.getElementById(`hit-${at.value}`)?.scrollIntoView({ block: 'nearest' })) }
function key(e: KeyboardEvent) {
  const typing = (e.target as HTMLElement).closest?.('input,textarea,select,[contenteditable]')
  if (((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') || (e.key === '/' && !typing)) { e.preventDefault(); void open() }
}
onMounted(() => addEventListener('keydown', key)); onBeforeUnmount(() => removeEventListener('keydown', key))
defineExpose({ open })
</script>
<template>
  <button type="button" class="btn trig" aria-label="Search" @click="open"><Search :size="14" /><span class="w">Search</span><kbd class="w mono" aria-hidden="true">/</kbd></button>
  <dialog ref="dlg" class="pal" aria-label="Search" @click="($event.target === dlg) && dlg?.close()">
    <div class="in"><Search :size="16" /><input v-model="q" autofocus role="combobox" aria-expanded="true" aria-controls="hits" :aria-activedescendant="`hit-${at}`" aria-label="Machine, disk, serial number or sensor" placeholder="Machine, disk, serial number or sensor" @keydown.down.prevent="move(1)" @keydown.up.prevent="move(-1)" @keydown.enter.prevent="go(hits[at])" /></div>
    <ul id="hits" role="listbox" aria-label="Results">
      <li v-for="(h, i) in hits" :id="`hit-${i}`" :key="h.id" role="option" :aria-selected="i === at" :class="{ at: i === at }" @pointermove="at = i" @click="go(h)"><component :is="h.icon" :size="15" class="ic" /><span>{{ h.title }}</span><span class="muted clip">{{ h.sub }}</span></li>
      <li v-if="!hits.length" class="muted none">Nothing matches “{{ q }}”. Try part of a serial number or a bay, such as “bay 07”.</li>
    </ul>
  </dialog>
</template>
<style scoped lang="scss">
.trig { color: var(--text-2); background: var(--surface); kbd { padding: 0 5px; border: 1px solid var(--line-strong); border-radius: 3px; font-size: var(--fs-xs); margin-left: 24px; } }
.pal { width: min(560px, calc(100vw - 24px)); margin: 12vh auto auto; padding: 0; border: 1px solid #3a485a; border-radius: var(--r-l); background: var(--surface-2); color: inherit; &::backdrop { background: rgb(5 8 12 / 65%); } }
.in { display: flex; align-items: center; gap: 10px; padding: 0 14px; height: 44px; border-bottom: 1px solid var(--line); color: var(--text-3); input { flex: 1; min-width: 0; height: 100%; border: 0; background: none; outline: 0; color: var(--text); font-size: 16px; &::placeholder { color: var(--text-3); } } }
ul { max-height: 50vh; overflow: auto; padding: 4px; } li { display: flex; align-items: center; gap: 10px; min-height: 32px; padding: 4px 10px; border-radius: var(--r-s); cursor: pointer; white-space: nowrap; .ic { color: var(--text-3); } } .at { background: #2b3949; } .none { white-space: normal; cursor: default; }
@media (max-width: 1100px) { .w { display: none; } }
</style>
