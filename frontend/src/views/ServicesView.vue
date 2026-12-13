<script setup lang="ts">
import { computed, ref } from 'vue'
import { useHubStore } from '@/composables/useHubStore'
import ServiceCard from '@/components/ui/ServiceCard.vue'
import HubIcon from '@/components/ui/HubIcon.vue'

const { services } = useHubStore()
const query = ref('')
const selectedGroup = ref<string>('todos')

const groups = [
  { key: 'todos', label: 'Todos' },
  { key: 'membros', label: 'Serviços do membro' },
  { key: 'infraestrutura', label: 'Infraestrutura' },
  { key: 'modulos', label: 'Módulos adicionais' },
]

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return services.value.filter((svc) => {
    if (selectedGroup.value !== 'todos' && svc.group !== selectedGroup.value) return false
    if (!q) return true
    return (
      svc.title.toLowerCase().includes(q) ||
      svc.software.toLowerCase().includes(q) ||
      svc.hostname.toLowerCase().includes(q) ||
      svc.summary.toLowerCase().includes(q) ||
      svc.category.toLowerCase().includes(q)
    )
  })
})
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8 space-y-6">
    <div class="flex flex-col gap-4 border-b border-[var(--border-subtle)] pb-6 md:flex-row md:items-end md:justify-between">
      <div>
        <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
          Serviços
        </h1>
        <p class="mt-1 text-sm text-[var(--ink-secondary)]">
          Catálogo de serviços e recursos internos disponíveis para membros do Ramo.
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
          aria-label="Filtrar serviços"
          placeholder="Filtrar por nome ou endereço..."
          class="h-10 w-full rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] pl-9 pr-3 text-sm text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:border-[var(--ieee-blue)] focus:outline-none"
        />
      </div>
    </div>

    <div class="flex flex-wrap gap-2" role="group" aria-label="Filtrar por grupo">
      <button
        v-for="g in groups"
        :key="g.key"
        type="button"
        class="rounded-md border px-3 py-1.5 text-xs font-semibold transition-colors"
        :class="
          selectedGroup === g.key
            ? 'border-[var(--ieee-blue)] bg-[var(--ieee-blue)] text-white'
            : 'border-[var(--border-subtle)] bg-[var(--surface-panel)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]'
        "
        @click="selectedGroup = g.key"
      >
        {{ g.label }}
      </button>
    </div>

    <div v-if="filtered.length === 0" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-8 text-center text-sm text-[var(--ink-muted)]">
      Nenhum serviço encontrado para os filtros aplicados.
    </div>

    <div v-else class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      <ServiceCard v-for="svc in filtered" :key="svc.slug" :service="svc" />
    </div>
  </div>
</template>
