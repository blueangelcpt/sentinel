<script setup lang="ts">
import { computed } from 'vue'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
const fleet = useFleet(), s = computed(() => fleet.server!)
const n = (e: Event) => Number((e.target as HTMLSelectElement).value)
const save = async (p: Parameters<typeof fleet.saveServer>[0]) => { await fleet.saveServer(p); say('Saved') }
</script>
<template>
  <section class="panel"><header><h2>Sampling</h2></header><div class="body f"><label>Live readings every<select class="field" :value="s.sampleSeconds" @change="save({ sampleSeconds: n($event) })"><option v-for="x in [1, 2, 5, 10, 30]" :key="x" :value="x">{{ x }} {{ x === 1 ? 'second' : 'seconds' }}</option></select></label><label>Disk SMART data every<select class="field" :value="s.smartMinutes" @change="save({ smartMinutes: n($event) })"><option v-for="x in [10, 30, 60, 360]" :key="x" :value="x">{{ x < 60 ? `${x} minutes` : x === 60 ? 'hour' : '6 hours' }}</option></select></label><p class="muted">Reading SMART data too often can stop idle disks from spinning down.</p></div></section>
  <section class="panel"><header><h2>Retention</h2></header><div class="body f"><label>{{ fleet.isDemo ? 'Keep every reading for' : 'Keep ten-second summaries for' }}<select class="field" :value="s.retention.rawDays" @change="save({ retention: { ...s.retention, rawDays: n($event) } })"><option v-for="x in [1, 3, 7, 14, 30]" :key="x" :value="x">{{ x }} {{ x === 1 ? 'day' : 'days' }}</option></select></label><label>Keep one-minute summaries for<select class="field" :value="s.retention.minuteDays" @change="save({ retention: { ...s.retention, minuteDays: n($event) } })"><option v-for="x in [14, 30, 60, 90]" :key="x" :value="x">{{ x }} days</option></select></label><label>{{ fleet.isDemo ? 'Keep hourly summaries for' : 'Keep 15-minute summaries for' }}<select class="field" :value="s.retention.hourDays" @change="save({ retention: { ...s.retention, hourDays: n($event) } })"><option v-for="x in [90, 180, 365, 1825]" :key="x" :value="x">{{ x < 365 ? `${x} days` : x === 365 ? '1 year' : '5 years' }}</option></select></label><p class="muted">Summaries keep the minimum and maximum, so short spikes survive.</p></div></section>
</template>
<style scoped lang="scss">.f { display: grid; gap: 10px; label { display: flex; justify-content: space-between; align-items: center; gap: 16px; max-width: 460px; } .field { width: 150px; } }</style>
