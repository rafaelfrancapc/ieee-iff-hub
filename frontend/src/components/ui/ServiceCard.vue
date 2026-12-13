<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { HubService } from '@/types/hub'
import HubIcon from './HubIcon.vue'
import StatusBadge from './StatusBadge.vue'

defineProps<{
  service: HubService
}>()
</script>

<template>
  <article
    class="group flex min-w-0 flex-col justify-between rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-5 transition-colors hover:border-[var(--ieee-blue)]"
  >
    <div>
      <div class="flex items-start justify-between gap-3">
        <div class="flex items-center gap-2.5 min-w-0">
          <HubIcon :name="service.icon" size-class="h-5 w-5 shrink-0 text-[var(--ieee-blue)]" />
          <h3 class="text-base font-bold leading-snug text-[var(--ink-primary)]">
            {{ service.title }}
          </h3>
        </div>
        <StatusBadge
          v-if="service.effectiveTone === 'restricted' || !service.configured"
          :label="service.effectiveState"
          :tone="service.effectiveTone"
          class="shrink-0"
        />
      </div>

      <p class="mt-2.5 text-sm leading-relaxed text-[var(--ink-secondary)]">
        {{ service.summary }}
      </p>

      <p v-if="service.hostname" class="mt-3 text-xs text-[var(--ink-muted)] truncate">
        {{ service.hostname }}
      </p>
    </div>

    <div class="mt-4 flex items-center justify-between gap-3 border-t border-[var(--border-subtle)] pt-3">
      <a
        v-if="service.configured"
        :href="service.targetUrl"
        target="_blank"
        rel="noopener noreferrer"
        class="inline-flex items-center gap-1.5 text-sm font-semibold text-[var(--ieee-blue)] hover:text-[var(--ieee-blue-hover)] hover:underline underline-offset-4"
      >
        <span>Acessar</span>
        <HubIcon name="external" size-class="h-3.5 w-3.5" />
      </a>
      <RouterLink
        v-else
        :to="`/servicos/${service.slug}`"
        class="inline-flex items-center gap-1.5 text-sm font-semibold text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]"
      >
        <span>Orientações</span>
        <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
      </RouterLink>

      <RouterLink
        v-if="service.configured"
        :to="`/servicos/${service.slug}`"
        class="text-xs font-medium text-[var(--ink-muted)] hover:text-[var(--ink-primary)]"
      >
        Orientações
      </RouterLink>
    </div>
  </article>
</template>
