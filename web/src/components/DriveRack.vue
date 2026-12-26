<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowLeftRight } from '@lucide/vue'
import type { Machine } from '@/telemetry/schema'
import { bayName } from '@/lib/format'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
import DiskBay from './DiskBay.vue'

/** Bays drawn the way they sit in the case. Arrange mode moves drives by drag, or by choosing two bays. */
const props = defineProps<{ machine: Machine; editable?: boolean }>()
const fleet = useFleet()
const arranging = ref(false), picked = ref<number | null>(null), over = ref<number | null>(null)
const layout = computed(() => (props.machine.bays ? props.machine.bayLayout : props.machine.disks.map((d) => d.id)))
const columns = computed(() => props.machine.bays?.columns ?? 1)
const rows = computed(() => Math.ceil(layout.value.length / columns.value))
const loose = computed(() => props.machine.disks.filter((d) => !layout.value.includes(d.id)))
const disk = (id: string | null) => props.machine.disks.find((d) => d.id === id) ?? null
watch(arranging, () => (picked.value = null))

async function swap(a: number, b: number) {
  const next = [...layout.value]
  ;[next[a], next[b]] = [next[b]!, next[a]!]
  await fleet.provider().updateMachine(props.machine.id, { bayLayout: next })
  // The bay number belongs to the position, so it moves with the swap.
  for (const i of [a, b]) { const id = next[i]; if (id) await fleet.provider().updateDisk(props.machine.id, id, { bay: i + 1 }) }
  say(`Swapped ${bayName(a + 1)} and ${bayName(b + 1)}`)
}
function pick(i: number) {
  if (picked.value === null) picked.value = i
  else { if (picked.value !== i) void swap(picked.value, i); picked.value = null }
}
async function resize(count: number, cols: number) {
  const last = layout.value.findLastIndex((x) => x !== null)
  const n = Math.max(last + 1, 1, count)
  await fleet.provider().updateMachine(props.machine.id, { bays: { count: n, columns: Math.min(Math.max(1, cols), 6) }, bayLayout: Array.from({ length: n }, (_, i) => layout.value[i] ?? null) })
}
const num = (e: Event) => Number((e.target as HTMLInputElement).value) || 1
</script>
<template>
  <div class="rack">
    <div v-if="editable" class="bar tools">
      <button type="button" class="btn" :aria-pressed="arranging" @click="arranging = !arranging"><ArrowLeftRight :size="14" />{{ arranging ? 'Done arranging' : 'Arrange bays' }}</button>
      <template v-if="arranging">
        <label class="bar">Bays <input class="field n mono" type="number" min="1" max="60" :value="layout.length" @change="resize(num($event), columns)" /></label>
        <label class="bar">Columns <input class="field n mono" type="number" min="1" max="6" :value="columns" @change="resize(layout.length, num($event))" /></label>
        <span class="sub">{{ picked === null ? 'Drag a drive onto another bay, or select two bays to swap them.' : `${bayName(picked + 1)} selected. Now choose where it goes.` }}</span>
      </template>
    </div>
    <ol class="grid" :style="{ '--c': columns, '--r': rows }">
      <li v-for="(id, i) in layout" :key="i" :class="{ over: over === i, picked: picked === i }"
        :draggable="arranging && id !== null" @dragstart="picked = i" @dragover.prevent="arranging && (over = i)" @dragleave="over = null" @dragend="over = null; picked = null" @drop.prevent="over = null; arranging && pick(i)">
        <button v-if="arranging" type="button" class="pick" :aria-pressed="picked === i" :aria-label="`${bayName(i + 1)}, ${disk(id)?.label ?? 'empty'}`" @click="pick(i)"><DiskBay :machine="machine" :disk="disk(id)" :slot-no="i + 1" variant="full" static /></button>
        <DiskBay v-else :machine="machine" :disk="disk(id)" :slot-no="machine.bays ? i + 1 : 0" variant="full" />
      </li>
    </ol>
    <template v-if="loose.length"><p class="muted loose">Not in a bay</p><ol class="grid" :style="{ '--c': columns, '--r': Math.ceil(loose.length / columns) }"><li v-for="d in loose" :key="d.id"><DiskBay :machine="machine" :disk="d" :slot-no="0" variant="full" /></li></ol></template>
  </div>
</template>
<style scoped lang="scss">
.rack { display: grid; gap: 8px; container-type: inline-size; }
.grid { display: grid; grid-template-columns: repeat(var(--c), minmax(0, 1fr)); grid-template-rows: repeat(var(--r), auto); grid-auto-flow: column; gap: 4px 8px; }
.pick { display: block; width: 100%; cursor: grab; } .picked { outline: 2px solid var(--accent); border-radius: var(--r-s); } .over { outline: 2px dashed var(--accent); border-radius: var(--r-s); }
.n { width: 60px; } .loose { font-size: var(--fs-s); }
@container (max-width: 760px) { .grid { grid-template-columns: minmax(0, 1fr); grid-template-rows: none; grid-auto-flow: row; } }
</style>
<style lang="scss">@container (max-width: 420px) { .rack .bay.full { grid-template-columns: 40px minmax(60px, 1fr) 52px 12px 62px; .io { display: none; } } }</style>
