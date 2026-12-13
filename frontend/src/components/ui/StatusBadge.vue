<script setup lang="ts">
import type { StateTone } from '@/types/hub'

defineProps<{
  label: string
  tone?: StateTone
}>()
</script>

<template>
  <span
    class="inline-flex items-center rounded px-2 py-0.5 text-[11px] font-semibold tracking-tight border"
    :class="
      tone === 'restricted'
        ? 'bg-[var(--badge-restricted-bg)] text-[var(--badge-restricted-text)] border-[var(--badge-restricted-border)]'
        : 'bg-[var(--badge-planned-bg)] text-[var(--badge-planned-text)] border-[var(--badge-planned-border)]'
    "
  >
    {{ label }}
  </span>
</template>
