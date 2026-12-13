<script setup lang="ts">
import { useHubStore } from '@/composables/useHubStore'
import ChapterCard from '@/components/ui/ChapterCard.vue'

const { chapters } = useHubStore()
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8 space-y-6">
    <div class="border-b border-[var(--border-subtle)] pb-6">
      <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
        Capítulos estudantis
      </h1>
      <p class="mt-1 text-sm text-[var(--ink-secondary)]">
        Identificação e diretorias responsáveis pelos capítulos do Ramo Estudantil IEEE IFF Campos Centro.
      </p>
    </div>

    <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      <ChapterCard v-for="ch in chapters" :key="ch.slug" :chapter="ch" />
    </div>
  </div>
</template>
