<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { hubApi } from '@/services/api'
import type { SearchResult } from '@/types/hub'
import HubIcon from '@/components/ui/HubIcon.vue'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const router = useRouter()
const query = ref('')
const results = ref<SearchResult[]>([])
const loading = ref(false)
const inputEl = ref<HTMLInputElement | null>(null)
let debounceId: number | undefined

async function runSearch(q: string) {
  loading.value = true
  try {
    const res = await hubApi.search(q)
    results.value = res.results.slice(0, 8)
  } catch {
    results.value = []
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (isOpen) {
      query.value = ''
      await runSearch('')
      await nextTick()
      inputEl.value?.focus()
    }
  },
)

watch(query, (val) => {
  window.clearTimeout(debounceId)
  debounceId = window.setTimeout(() => {
    void runSearch(val)
  }, 140)
})

function openItem(item: SearchResult) {
  emit('close')
  if (item.targetUrl) {
    window.open(item.targetUrl, '_blank', 'noopener,noreferrer')
    return
  }
  void router.push(item.route)
}

function submitFullSearch() {
  const q = query.value.trim()
  emit('close')
  void router.push({ path: '/busca', query: q ? { q } : undefined })
}

function onKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => document.addEventListener('keydown', onKeyDown))
onBeforeUnmount(() => document.removeEventListener('keydown', onKeyDown))
</script>

<template>
  <div
    v-if="open"
    role="dialog"
    aria-modal="true"
    aria-label="Busca rápida no HUB"
    class="fixed inset-0 z-50 flex items-start justify-center bg-[#002855]/55 px-4 pt-20"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-xl overflow-hidden rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)]">
      <form class="flex items-center gap-2 border-b border-[var(--border-subtle)] px-4 py-3" @submit.prevent="submitFullSearch">
        <HubIcon name="search" size-class="h-4 w-4 shrink-0 text-[var(--ink-muted)]" />
        <input
          ref="inputEl"
          v-model="query"
          type="search"
          placeholder="Buscar serviços, endereços, guias ou capítulos..."
          class="w-full bg-transparent text-sm text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:outline-none"
        />
        <button
          type="button"
          class="rounded border border-[var(--border-subtle)] px-2 py-0.5 text-xs font-medium text-[var(--ink-muted)] hover:text-[var(--ink-primary)]"
          @click="emit('close')"
        >
          ESC
        </button>
      </form>

      <div class="max-h-80 overflow-y-auto p-2">
        <p v-if="loading" class="px-3 py-6 text-center text-xs text-[var(--ink-muted)]">
          Buscando no catálogo...
        </p>
        <p v-else-if="results.length === 0" class="px-3 py-6 text-center text-sm text-[var(--ink-muted)]">
          Nenhum resultado encontrado para "{{ query }}".
        </p>
        <button
          v-for="item in results"
          :key="item.route"
          type="button"
          class="flex w-full items-center justify-between gap-3 rounded-lg px-3 py-2.5 text-left transition-colors hover:bg-[var(--surface-subtle)]"
          @click="openItem(item)"
        >
          <div class="min-w-0">
            <div class="flex items-center gap-2">
              <span class="text-sm font-semibold text-[var(--ink-primary)] truncate">{{ item.title }}</span>
              <span class="rounded border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-1.5 py-0.5 text-[11px] font-medium text-[var(--ink-muted)]">
                {{ item.kindLabel }}
              </span>
            </div>
            <p class="mt-0.5 text-xs text-[var(--ink-muted)] truncate">
              <span v-if="item.hostname" class="font-mono-host text-[var(--ink-link)]">{{ item.hostname }} · </span>
              {{ item.summary }}
            </p>
          </div>
          <HubIcon :name="item.targetUrl ? 'external' : 'arrow-right'" size-class="h-4 w-4 shrink-0 text-[var(--ink-muted)]" />
        </button>
      </div>

      <div class="flex items-center justify-between border-t border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-4 py-2 text-xs text-[var(--ink-muted)]">
        <span>Pressione Enter para ver todos os resultados</span>
        <button type="button" class="font-semibold text-[var(--ink-link)] hover:underline" @click="submitFullSearch">
          Busca completa →
        </button>
      </div>
    </div>
  </div>
</template>
