<script setup lang="ts">
import { say } from '@/lib/use'
import { usePrefs } from '@/stores/prefs'
const p = usePrefs()
</script>
<template>
  <section class="panel"><header><h2>Display</h2></header><div class="body f"><label>Overview opens as<select v-model="p.layout" class="field"><option value="grid">Cards</option><option value="table">Table</option></select></label><label>Card density<select v-model="p.density" class="field"><option value="comfortable">Comfortable</option><option value="compact">Compact</option></select></label><label>NAS disks on cards<select v-model="p.nasView" class="field"><option value="bays">Bays</option><option value="heat">Heatmap</option></select></label><label>Network speeds in<select v-model="p.bits" class="field"><option :value="true">Megabits (Mb/s)</option><option :value="false">Megabytes (MB/s)</option></select></label><label class="check"><input v-model="p.maskSerials" type="checkbox" />Mask serial numbers, copy still gives the full number</label><p class="muted">These choices are stored in this browser only.</p><button type="button" class="btn" @click="p.reset(); say('Display settings reset')">Reset display settings</button></div></section>
  <section class="panel"><header><h2>Keyboard</h2></header><dl class="facts body"><dt class="mono">/ or Ctrl K</dt><dd>Search machines, disks and sensors</dd><dt class="mono">[</dt><dd>Expand or collapse navigation</dd><dt class="mono">m</dt><dd>Open the full-screen monitor</dd><dt class="mono">Esc</dt><dd>Leave the monitor, close menus and tooltips</dd><dt class="mono">Alt ← →</dt><dd>Move the focused table column</dd></dl></section>
</template>
<style scoped lang="scss">.f { display: grid; gap: 10px; justify-items: start; label:not(.check) { display: flex; justify-content: space-between; align-items: center; gap: 16px; width: min(460px, 100%); } select { width: 190px; } }</style>
