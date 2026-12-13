<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { hubApi } from '@/services/api'
import type { HubChapter } from '@/types/hub'
import StatusBadge from '@/components/ui/StatusBadge.vue'

const route = useRoute()
const loading = ref(true)
const notFound = ref(false)
const chapter = ref<HubChapter | null>(null)

async function loadChapter() {
  const slug = String(route.params.slug || '')
  loading.value = true
  notFound.value = false
  try {
    const res = await hubApi.getChapter(slug)
    chapter.value = res.chapter
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => route.params.slug, () => void loadChapter(), { immediate: true })
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
    <nav aria-label="Breadcrumb" class="mb-6 flex items-center gap-2 text-xs text-[var(--ink-muted)]">
      <RouterLink to="/" class="hover:text-[var(--ink-primary)]">Início</RouterLink>
      <span aria-hidden="true">/</span>
      <RouterLink to="/capitulos" class="hover:text-[var(--ink-primary)]">Capítulos</RouterLink>
      <span aria-hidden="true">/</span>
      <span class="font-semibold text-[var(--ink-primary)]">{{ chapter?.acronym || 'Capítulo' }}</span>
    </nav>

    <div v-if="loading" class="py-12 text-center text-sm text-[var(--ink-muted)]">
      Carregando diretoria...
    </div>

    <div v-else-if="notFound || !chapter" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-8 text-center">
      <h1 class="text-xl font-bold text-[var(--ink-primary)]">Capítulo não encontrado</h1>
      <RouterLink to="/capitulos" class="mt-4 inline-flex rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-sm font-semibold text-white">
        Voltar para capítulos
      </RouterLink>
    </div>

    <div v-else class="grid gap-8 lg:grid-cols-12 items-start">
      <aside class="lg:col-span-4 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-5 space-y-4">
        <div class="flex h-36 items-center justify-center rounded bg-white p-4">
          <img
            :src="`/assets/brand/${chapter.logo}`"
            :alt="`Logo IEEE ${chapter.acronym}`"
            class="max-h-full max-w-full object-contain"
          />
        </div>

        <div>
          <div class="flex items-center justify-between gap-2">
            <h1 class="text-xl font-bold text-[var(--ink-primary)]">IEEE {{ chapter.acronym }}</h1>
            <StatusBadge v-if="chapter.state" :label="chapter.state" tone="planned" />
          </div>
          <p class="mt-1 text-sm text-[var(--ink-secondary)]">{{ chapter.name }}</p>
        </div>
      </aside>

      <section class="lg:col-span-8 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-6">
        <h2 class="text-lg font-bold text-[var(--ink-primary)]">Diretoria atual</h2>
        <p class="mt-1 text-xs text-[var(--ink-muted)]">
          Responsáveis informados para coordenação e liberação de acessos do capítulo.
        </p>

        <div class="mt-4 overflow-hidden rounded-md border border-[var(--border-subtle)]">
          <table class="w-full text-left text-sm">
            <thead class="bg-[var(--surface-subtle)] text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
              <tr>
                <th class="px-4 py-3">Cargo</th>
                <th class="px-4 py-3">Responsável</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-[var(--border-subtle)]">
              <tr v-for="off in chapter.officers" :key="`${off.role}-${off.name}`">
                <td class="px-4 py-3 font-semibold text-[var(--ink-primary)]">{{ off.role }}</td>
                <td class="px-4 py-3 text-[var(--ink-secondary)]">{{ off.name }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  </div>
</template>
