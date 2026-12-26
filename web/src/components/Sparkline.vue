<script setup lang="ts">
import { computed } from 'vue'
/** Last ten minutes. Always on a fixed scale, so sparklines compare across machines. */
const props = withDefaults(defineProps<{ points: (number | null)[]; max?: number; label: string }>(), { max: 100 })
const paths = computed(() => {
  const n = props.points.length
  if (n < 2) return null
  let line = '', area = '', start = -1
  const y = (v: number) => (100 - Math.min(100, (v / props.max) * 100)).toFixed(1)
  props.points.forEach((v, i) => {
    if (v === null) { if (start >= 0) area += `L${i - 1} 100Z`; start = -1; return }
    if (start < 0) { start = i; line += `M${i} ${y(v)}`; area += `M${i} 100L${i} ${y(v)}` } else { line += `L${i} ${y(v)}`; area += `L${i} ${y(v)}` }
    if (i === n - 1) area += `L${i} 100Z`
  })
  return { line, area, w: n - 1 }
})
</script>
<template>
  <svg class="sp" preserveAspectRatio="none" :viewBox="`0 -4 ${paths?.w ?? 1} 108`" role="img" :aria-label="`${label}, last 10 minutes`">
    <template v-if="paths"><path :d="paths.area" class="a" /><path :d="paths.line" class="l" /></template>
  </svg>
</template>
<style scoped>.sp { width: 100%; height: 100%; min-width: 0; } .a { fill: var(--accent); opacity: .12; } .l { fill: none; stroke: var(--accent); stroke-width: 1.2; vector-effect: non-scaling-stroke; }</style>
