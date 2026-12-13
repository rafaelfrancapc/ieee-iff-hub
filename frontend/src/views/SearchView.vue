<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { hubApi } from '@/services/api'
import type { SearchResult } from '@/types/hub'
import HubIcon from '@/components/ui/HubIcon.vue'

const route = useRoute()
const router = useRouter()

const query = ref(String(route.query.q || ''))
const tipo = ref(String(route.query.tipo || ''))
const results = ref<SearchResult[]>([])
const loading = ref(false)

const tabs = [
  { key: '', label: 'Tudo' },
  { key: 'servicos', label: 'Serviços' },
  { key: 'documentos', label: 'Documentos' },
  { key: 'capitulos', label: 'Capítulos' },
]

async function fetchResults() {
  loading.value = true
  try {
    const res = await hubApi.search(query.value, tipo.value)
    results.value = res.results
  } catch {
    results.value = []
  } finally {
    loading.value = false
  }
}

function updateUrl() {
  const q: Record<string, string> = {}
  if (query.value.trim()) q.q = query.value.trim()
  if (tipo.value) q.tipo = tipo.value
  void router.replace({ path: '/busca', query: q })
}

watch(
  () => [route.query.q, route.query.tipo],
  ([newQ, newTipo]) => {
    query.value = String(newQ || '')
    tipo.value = String(newTipo || '')
    void fetchResults()
  },
  { immediate: true },
)
</script>

<template>
  <div class="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:px-8 space-y-6">
    <div class="border-b border-[var(--border-subtle)] pb-6">
      <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
        Busca
      </h1>
      <p class="mt-1 text-sm text-[var(--ink-secondary)]">
        Pesquise serviços, endereços, guias de acesso, capítulos e membros da diretoria.
      </p>

      <form class="mt-4 flex gap-2" @submit.prevent="updateUrl">
        <div class="relative flex-1">
          <HubIcon
            name="search"
            size-class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-[var(--ink-muted)]"
          />
          <input
            v-model="query"
            type="search"
            aria-label="Termo de busca"
            placeholder="Ex.: nuvem, webmail, portal de contas, monitoramento, regimento..."
            class="h-10 w-full rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] pl-9 pr-3 text-sm text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:border-[var(--ieee-blue)] focus:outline-none"
          />
        </div>
        <button
          type="submit"
          class="inline-flex h-10 items-center justify-center rounded-md bg-[var(--ieee-blue)] px-5 text-sm font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
        >
          Buscar
        </button>
      </form>
    </div>

    <div class="flex flex-wrap gap-2">
      <button
        v-for="tab in tabs"
        :key="tab.key"
        type="button"
        class="rounded-md border px-3 py-1.5 text-xs font-semibold transition-colors"
        :class="
          tipo === tab.key
            ? 'border-[var(--ieee-blue)] bg-[var(--ieee-blue)] text-white'
            : 'border-[var(--border-subtle)] bg-[var(--surface-panel)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]'
        "
        @click="
          tipo = tab.key;
          updateUrl()
        "
      >
        {{ tab.label }}
      </button>
    </div>

    <div v-if="loading" class="py-8 text-center text-sm text-[var(--ink-muted)]">
      Buscando...
    </div>

    <div v-else-if="results.length === 0" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-8 text-center text-sm text-[var(--ink-muted)]">
      Nenhum resultado encontrado.
    </div>

    <div v-else class="divide-y divide-[var(--border-subtle)] rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <div
        v-for="item in results"
        :key="item.route"
        class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between"
      >
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <span class="rounded border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-2 py-0.5 text-[11px] font-semibold text-[var(--ink-muted)]">
              {{ item.kindLabel }}
            </span>
            <RouterLink :to="item.route" class="text-base font-bold text-[var(--ink-primary)] hover:text-[var(--ink-link)]">
              {{ item.title }}
            </RouterLink>
          </div>
          <p class="mt-1 text-sm text-[var(--ink-secondary)]">{{ item.summary }}</p>
          <p v-if="item.hostname" class="mt-1 text-xs text-[var(--ink-link)]">
            {{ item.hostname }}
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <a
            v-if="item.targetUrl"
            :href="item.targetUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1.5 rounded-md bg-[var(--ieee-blue)] px-3 py-1.5 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
          >
            <span>Acessar</span>
            <HubIcon name="external" size-class="h-3.5 w-3.5" />
          </a>
          <RouterLink
            :to="item.route"
            class="inline-flex items-center gap-1 rounded-md border border-[var(--border-subtle)] px-3 py-1.5 text-xs font-semibold text-[var(--ink-secondary)] hover:bg-[var(--surface-subtle)]"
          >
            <span>Orientações</span>
            <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
          </RouterLink>
        </div>
      </div>
    </div>
  </div>
</template>
