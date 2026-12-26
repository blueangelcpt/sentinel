<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Disk } from '@/telemetry/schema'
import { maskSerial } from '@/lib/format'
import { DISK } from '@/lib/icons'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import { usePrefs } from '@/stores/prefs'
import DriveRack from '@/components/DriveRack.vue'
import { diskBrand } from '@/lib/brands'
import BrandIcon from '@/components/BrandIcon.vue'
const fleet = useFleet(), prefs = usePrefs(), id = ref(fleet.ordered.find((m) => m.role === 'nas')?.id ?? fleet.ordered[0]?.id ?? '')
const m = computed(() => fleet.byId.get(id.value))
const label = async (d: Disk, e: Event) => { const el = e.target as HTMLInputElement, v = el.value.trim(); if (!v) { el.value = d.label; return } await fleet.provider().updateDisk(id.value, d.id, { label: v }); say('Label saved') }
async function bay(d: Disk, e: Event) {
  const el = e.target as HTMLInputElement, n = el.value === '' ? null : Number(el.value), x = m.value!
  if (n !== null && (n < 1 || n > 60 || x.disks.some((o) => o.id !== d.id && o.bay === n))) { say(n < 1 || n > 60 ? 'Bays run from 1 to 60' : `Bay ${n} is taken. Swap them below instead.`); el.value = d.bay === null ? '' : String(d.bay); return }
  await fleet.provider().updateDisk(x.id, d.id, { bay: n })
  const count = Math.max(x.bays?.count ?? 0, ...x.disks.map((o) => (o.id === d.id ? n : o.bay) ?? 0)), lay = Array.from({ length: count }, (_, i) => x.disks.find((o) => (o.id === d.id ? n : o.bay) === i + 1)?.id ?? null)
  await fleet.provider().updateMachine(x.id, { bays: count ? { count, columns: x.bays?.columns ?? 1 } : null, bayLayout: lay }); say('Bay saved')
}
</script>
<template>
  <section class="panel"><header><h2>Labels and bay numbers</h2><select v-model="id" class="field" aria-label="Machine"><option v-for="x in fleet.ordered" :key="x.id" :value="x.id">{{ x.name }}</option></select></header>
    <div class="sc" tabindex="0"><table v-if="m"><thead><tr><th>Bay</th><th>Label</th><th>Drive</th><th>Serial number</th></tr></thead><tbody><tr v-for="d in m.disks" :key="d.id"><td><input class="field mono b" type="number" min="1" max="60" :value="d.bay ?? ''" :aria-label="`Bay of ${d.label}`" @change="bay(d, $event)" /></td><td><input class="field" maxlength="24" :value="d.label" :aria-label="`Label of ${d.model}`" @change="label(d, $event)" /></td><td><component :is="DISK[d.kind].icon" :size="13" class="i" /> <BrandIcon :brand="diskBrand(d)" /> {{ d.vendor }} {{ d.model }}</td><td class="mono sub">{{ prefs.maskSerials ? maskSerial(d.serial) : d.serial }}</td></tr></tbody></table></div></section>
  <section v-if="m?.bays" class="panel"><header><h2>Physical layout</h2></header><div class="body"><DriveRack :key="m.id" :machine="m" editable /></div></section>
</template>
<style scoped lang="scss">.sc { position: relative; overflow-x: auto; } table { width: 100%; border-collapse: collapse; } th, td { text-align: left; padding: 5px 12px; border-bottom: 1px solid var(--line); font-weight: 400; white-space: nowrap; } th { color: var(--text-3); font-size: var(--fs-s); } .b { width: 64px; } .i { display: inline; vertical-align: -2px; color: var(--text-3); }</style>
