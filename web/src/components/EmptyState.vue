<script setup lang="ts">
import type { Component } from 'vue'
defineProps<{ title: string; text?: string; icon?: Component }>()
</script>
<template><div class="es"><component :is="icon" v-if="icon" class="i" /><div><h3>{{ title }}</h3><p v-if="text" class="sub">{{ text }}</p><div class="act"><slot /></div></div></div></template>
<style scoped lang="scss">.es { display: flex; gap: 12px; padding: 20px 16px; } .i { width: 20px; height: 20px; color: var(--text-3); stroke-width: 1.5; } .act:not(:empty) { margin-top: 12px; display: flex; gap: 8px; } p { max-width: 60ch; margin-top: 2px; }</style>
