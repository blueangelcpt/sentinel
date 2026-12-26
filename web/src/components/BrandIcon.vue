<script setup lang="ts">
import type { Brand } from '@/lib/brands'
/**
 * The logo of a maker or system, next to its name. Loaded as an image, so IDs
 * never collide. Without a logo the slot is shown, or nothing.
 */
withDefaults(defineProps<{ brand: Brand | null; /** Height of a symbol, in design px. */ size?: number }>(), { size: 14 })
</script>
<template>
  <img v-if="brand" class="brandicon" :src="brand.src" alt="" draggable="false" :style="{ height: `${(size * brand.scale) / 16}rem` }" />
  <slot v-else />
</template>
<style scoped>.brandicon { display: inline-block; flex: none; width: auto; max-width: none; vertical-align: -.14em; margin-right: 2px; }</style>
