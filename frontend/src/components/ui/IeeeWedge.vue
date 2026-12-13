<script setup lang="ts">
defineProps<{
  variant?: 'bar' | 'panel' | 'footer'
}>()
</script>

<template>
  <!-- Official IEEE 45° / 135° Wedge Element (Q1 2025 Brand Guidelines p. 12) -->
  <svg
    v-if="variant === 'bar'"
    aria-hidden="true"
    viewBox="0 0 120 32"
    fill="none"
    preserveAspectRatio="none"
    class="h-full w-24 shrink-0"
  >
    <polygon points="32,0 120,0 120,32 0,32" fill="#00629B" />
    <line x1="0" y1="32" x2="32" y2="0" stroke="#00B5E2" stroke-width="2" />
  </svg>

  <svg
    v-else-if="variant === 'footer'"
    aria-hidden="true"
    viewBox="0 0 1200 18"
    fill="none"
    preserveAspectRatio="none"
    class="block h-3.5 w-full"
  >
    <rect width="1200" height="18" fill="#002855" />
    <polygon points="0,0 320,0 302,18 0,18" fill="#00629B" />
    <line x1="302" y1="18" x2="320" y2="0" stroke="#00B5E2" stroke-width="2.5" />
  </svg>

  <svg
    v-else
    aria-hidden="true"
    viewBox="0 0 280 140"
    fill="none"
    class="pointer-events-none select-none h-full w-full"
  >
    <polygon points="140,0 280,0 280,140 0,140" fill="#00629B" fill-opacity="0.09" />
    <polygon points="205,0 280,0 280,75 130,140" fill="#002855" fill-opacity="0.06" />
    <line x1="0" y1="140" x2="140" y2="0" stroke="#00B5E2" stroke-width="2" stroke-opacity="0.55" />
  </svg>
</template>
