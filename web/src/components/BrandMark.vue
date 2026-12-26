<script setup lang="ts">
/** An open aperture with a sweep passing through its gap: an eye and a radar in one. */
defineProps<{ size?: number }>()
</script>
<template>
  <svg :style="{ width: `${(size ?? 20) / 16}rem`, height: `${(size ?? 20) / 16}rem` }" viewBox="0 0 16 16" fill="none" stroke-linecap="round" stroke-width="1.7" aria-hidden="true">
    <path d="M13.6 5.9A6 6 0 1 1 10.1 2.4" stroke="var(--text)" /><path d="M8 8l4.9-4.9" stroke="var(--accent)" /><circle cx="8" cy="8" r="1.9" fill="var(--accent)" />
  </svg>
</template>
