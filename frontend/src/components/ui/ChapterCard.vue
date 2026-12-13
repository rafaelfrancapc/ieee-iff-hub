<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { HubChapter } from '@/types/hub'
import HubIcon from './HubIcon.vue'
import StatusBadge from './StatusBadge.vue'

defineProps<{
  chapter: HubChapter
}>()
</script>

<template>
  <RouterLink
    :to="`/capitulos/${chapter.slug}`"
    class="group flex min-w-0 flex-col justify-between rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-5 transition-colors hover:border-[var(--ieee-blue)]"
  >
    <div>
      <div class="flex h-20 items-center justify-center py-2">
        <img
          :src="`/assets/brand/${chapter.logo}`"
          :alt="`Logo IEEE ${chapter.acronym}`"
          class="max-h-full max-w-full object-contain"
        />
      </div>

      <div class="mt-4 flex items-center justify-between gap-2 border-t border-[var(--border-subtle)] pt-3">
        <span class="text-sm font-bold text-[var(--ink-primary)] group-hover:text-[var(--ieee-blue)]">
          IEEE {{ chapter.acronym }}
        </span>
        <StatusBadge v-if="chapter.state" :label="chapter.state" tone="planned" />
      </div>
      <p class="mt-0.5 text-xs text-[var(--ink-muted)] line-clamp-1">
        {{ chapter.name }}
      </p>
    </div>

    <div class="mt-3 flex items-center justify-between text-xs font-semibold text-[var(--ieee-blue)]">
      <span>Consultar diretoria</span>
      <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
    </div>
  </RouterLink>
</template>
