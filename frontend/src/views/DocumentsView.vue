<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import HubIcon from '@/components/ui/HubIcon.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'

const { documents } = useHubStore()
const query = ref('')
const selectedCat = ref('todas')

const categories = computed(() => {
  const set = new Set(documents.value.map((d) => d.category))
  return ['todas', ...Array.from(set)]
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return documents.value.filter((doc) => {
    if (selectedCat.value !== 'todas' && doc.category !== selectedCat.value) return false
    if (!q) return true
    return (
      doc.title.toLowerCase().includes(q) ||
      doc.summary.toLowerCase().includes(q) ||
      doc.category.toLowerCase().includes(q)
    )
  })
})
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8 space-y-6">
    <div class="flex flex-col gap-4 border-b border-[var(--border-subtle)] pb-6 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
          Documentação pública
        </h1>
        <p class="mt-1 text-sm text-[var(--ink-secondary)]">
          Guias de acesso, organização de arquivos e documentos de referência do Ramo.
        </p>
      </div>

      <div class="relative w-full md:w-80">
        <HubIcon
          name="search"
          size-class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-[var(--ink-muted)]"
        />
        <input
          v-model="query"
          type="search"
          aria-label="Filtrar documentos"
          placeholder="Filtrar documentos..."
          class="h-10 w-full rounded-lg border border-[var(--border-strong)] bg-[var(--surface-panel)] pl-9 pr-3 text-sm text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:border-[var(--ieee-blue)] focus:outline-none"
        />
      </div>
    </div>

    <div class="flex flex-wrap gap-2">
      <button
        v-for="cat in categories"
        :key="cat"
        type="button"
        class="rounded-lg border px-3 py-1.5 text-xs font-semibold transition-colors capitalize"
        :class="
          selectedCat === cat
            ? 'border-[var(--ieee-blue)] bg-[var(--ieee-blue)] text-white'
            : 'border-[var(--border-subtle)] bg-[var(--surface-panel)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]'
        "
        @click="selectedCat = cat"
      >
        {{ cat === 'todas' ? 'Todas as categorias' : cat }}
      </button>
    </div>

    <div class="grid gap-4 md:grid-cols-2">
      <RouterLink
        v-for="doc in filtered"
        :key="doc.slug"
        :to="`/documentos/${doc.slug}`"
        class="group flex flex-col justify-between rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-5 transition-colors hover:border-[var(--ieee-blue)]"
      >
        <div>
          <div class="flex items-start justify-between gap-3">
            <h2 class="text-base font-bold text-[var(--ink-primary)] group-hover:text-[var(--ink-link)]">
              {{ doc.title }}
            </h2>
            <StatusBadge :label="doc.state" tone="public" class="shrink-0" />
          </div>
          <p class="mt-2 text-sm text-[var(--ink-secondary)] leading-relaxed">
            {{ doc.summary }}
          </p>
        </div>

        <div class="mt-4 flex items-center justify-between border-t border-[var(--border-subtle)] pt-3 text-xs">
          <span class="font-medium text-[var(--ink-muted)]">{{ doc.category }} · {{ doc.access }}</span>
          <span class="inline-flex items-center gap-1 font-semibold text-[var(--ink-link)]">
            <span>Ler guia</span>
            <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
          </span>
        </div>
      </RouterLink>
    </div>
  </div>
</template>
