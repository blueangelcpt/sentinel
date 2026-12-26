<script setup lang="ts">
import flat from '@/assets/brand/Tray.svg?url'
import fold from '@/assets/brand/Fold.svg?url'
import horizontal from '@/assets/brand/Horizontal-Dark.svg?url'
/**
 * The Prismatic Fold. Loaded as images, so gradient IDs never collide.
 * `mark` switches to the flat drawing at 24px and below, where the glass
 * detail closes up. `horizontal` must be at least 160px wide.
 */
const props = withDefaults(defineProps<{ variant?: 'mark' | 'horizontal'; /** Height for the mark, width for the lockups, in design px. */ size?: number }>(), { variant: 'mark', size: 24 })
const src = () => (props.variant === 'horizontal' ? horizontal : props.size <= 24 ? flat : fold)
</script>
<template>
  <img class="brandmark" :src="src()" alt="" draggable="false" :style="{ [variant === 'mark' ? 'height' : 'width']: `${size / 16}rem` }" />
</template>
<style scoped>.brandmark { display: block; flex: none; width: auto; height: auto; }</style>
