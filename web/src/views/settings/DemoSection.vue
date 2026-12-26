<script setup lang="ts">
import { useRouter } from 'vue-router'
import { say } from '@/lib/use'
import { useFleet } from '@/stores/fleet'
const fleet = useFleet(), router = useRouter()
async function load(n: 0 | 1 | 7 | 30) { fleet.provider().demo?.setFleet(n); await fleet.reload(); await router.push({ name: n ? 'overview' : 'welcome' }); if (n) say(`Loaded ${n} ${n === 1 ? 'machine' : 'machines'}`) }
</script>
<template>
  <section class="panel"><header><h2>Demo data</h2></header><div class="body d"><p class="sub">Every machine, serial number and reading here is invented. Production builds do not contain this data.</p><div class="bar"><button type="button" class="btn" @click="load(0)">Empty, first run</button><button type="button" class="btn" @click="load(1)">1 machine</button><button type="button" class="btn" @click="load(7)">7 machines</button><button type="button" class="btn" @click="load(30)">30 machines, every state</button></div><div class="bar"><button type="button" class="btn" @click="fleet.provider().demo?.setConnected(fleet.link === 'lost')">{{ fleet.link === 'lost' ? 'Reconnect the server' : 'Disconnect the server' }}</button></div></div></section>
</template>
<style scoped>.d { display: grid; gap: 12px; }</style>
