<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeft, ChevronRight, ZoomIn, ZoomOut } from '@lucide/vue'
import { preset, RANGES, type Range } from '@/lib/ranges'
import { stamp } from '@/lib/format'
import { vTip } from '@/lib/tip'
const range = defineModel<Range>({ required: true })
defineProps<{ compact?: boolean }>()
const custom = ref(false)
const local = (t: number) => new Date(t - new Date(t).getTimezoneOffset() * 60_000).toISOString().slice(0, 16)
const a = ref(''), b = ref(''), err = ref('')
const openCustom = () => { a.value = local(range.value.from); b.value = local(range.value.to); err.value = ''; custom.value = !custom.value }
function apply() {
  const from = new Date(a.value).getTime(), to = Math.min(new Date(b.value).getTime(), Date.now())
  if (!(to - from >= 60_000)) { err.value = 'The end must be at least a minute after the start.'; return }
  range.value = { id: 'custom', from, to, live: false }; custom.value = false
}
const span = computed(() => range.value.to - range.value.from)
const set = (from: number, to: number) => { const now = Date.now(); if (to > now) { from -= to - now; to = now } range.value = { id: 'custom', from, to, live: false } }
const pan = (d: number) => set(range.value.from + d * span.value * 0.5, range.value.to + d * span.value * 0.5)
const zoom = (f: number) => { const mid = (range.value.from + range.value.to) / 2, half = Math.max(30_000, (span.value * f) / 2); set(mid - half, mid + half) }
</script>
<template>
  <div class="bar tr">
    <select v-if="compact" class="field" aria-label="Time range" :value="range.id" @change="range = preset(($event.target as HTMLSelectElement).value)"><option v-for="r in RANGES" :key="r.id" :value="r.id">{{ r.label }}</option><option v-if="range.id === 'custom'" value="custom">Custom</option></select>
    <div v-else class="seg" role="group" aria-label="Time range"><button v-for="r in RANGES" :key="r.id" type="button" :aria-pressed="range.id === r.id" :aria-label="`${r.short}, ${r.label.toLowerCase()}`" @click="range = preset(r.id)">{{ r.short }}</button><button type="button" :aria-pressed="range.id === 'custom'" :aria-expanded="custom" @click="openCustom">Custom</button></div>
    <span class="bar tight"><button type="button" class="btn quiet icon" aria-label="Earlier" v-tip="'Earlier'" @click="pan(-1)"><ChevronLeft :size="15" /></button><button type="button" class="btn quiet icon" aria-label="Later" v-tip="'Later'" :disabled="range.live" @click="pan(1)"><ChevronRight :size="15" /></button>
      <button type="button" class="btn quiet icon" aria-label="Zoom in" v-tip="'Zoom in. You can also drag across a chart.'" @click="zoom(0.5)"><ZoomIn :size="15" /></button><button type="button" class="btn quiet icon" aria-label="Zoom out" v-tip="'Zoom out'" @click="zoom(2)"><ZoomOut :size="15" /></button></span>
    <span v-if="!range.live" class="mono sub">{{ stamp(range.from) }} to {{ stamp(range.to) }}</span>
    <form v-if="custom" class="bar cust" @submit.prevent="apply"><label>From <input v-model="a" class="field" type="datetime-local" required /></label><label>To <input v-model="b" class="field" type="datetime-local" required /></label><button class="btn primary">Show range</button><span v-if="err" class="critical" role="alert">{{ err }}</span></form>
  </div>
</template>
<style scoped lang="scss">.tight { gap: 0; } .cust { flex-basis: 100%; } .seg { overflow-x: auto; max-width: 100%; }</style>
