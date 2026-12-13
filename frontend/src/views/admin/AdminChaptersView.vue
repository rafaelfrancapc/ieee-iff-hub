<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/adminApi'
import { useHubStore } from '@/composables/useHubStore'
import type { ChapterOfficer, HubChapter } from '@/types/hub'

const { refresh } = useHubStore()

const chapters = ref<HubChapter[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const feedback = ref('')

const editingSlug = ref<string | null>(null)
const isNew = ref(false)

const form = ref<{
  slug: string
  acronym: string
  name: string
  state: string
  logo: string
  sortOrder: number
  officers: ChapterOfficer[]
}>({
  slug: '',
  acronym: '',
  name: '',
  state: '',
  logo: 'pes.png',
  sortOrder: 0,
  officers: [],
})

const availableLogos = [
  { value: 'pes.png', label: 'PES (pes.png)' },
  { value: 'ras.webp', label: 'RAS (ras.webp)' },
  { value: 'cs.png', label: 'CS (cs.png)' },
  { value: 'embs.png', label: 'EMBS (embs.png)' },
  { value: 'ramo.webp', label: 'Ramo Estudantil (ramo.webp)' },
]

async function loadList() {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.listChapters()
    chapters.value = res.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar capítulos.'
  } finally {
    loading.value = false
  }
}

function startNew() {
  isNew.value = true
  editingSlug.value = '__new__'
  feedback.value = ''
  error.value = ''
  form.value = {
    slug: '',
    acronym: '',
    name: '',
    state: '',
    logo: 'ramo.webp',
    sortOrder: chapters.value.length + 1,
    officers: [{ role: 'Chair', name: '' }],
  }
}

function startEdit(ch: HubChapter) {
  isNew.value = false
  editingSlug.value = ch.slug
  feedback.value = ''
  error.value = ''
  form.value = {
    slug: ch.slug,
    acronym: ch.acronym,
    name: ch.name,
    state: ch.state || '',
    logo: ch.logo,
    sortOrder: ch.sortOrder || 0,
    officers: ch.officers.map((o) => ({ ...o })),
  }
}

function addOfficer() {
  form.value.officers.push({ role: '', name: '' })
}

function removeOfficer(idx: number) {
  form.value.officers.splice(idx, 1)
}

function moveOfficer(idx: number, delta: number) {
  const target = idx + delta
  if (target < 0 || target >= form.value.officers.length) return
  const list = form.value.officers
  const [moved] = list.splice(idx, 1)
  list.splice(target, 0, moved)
}

async function saveForm() {
  saving.value = true
  error.value = ''
  feedback.value = ''
  try {
    if (isNew.value) {
      await adminApi.createChapter(form.value)
      feedback.value = 'Capítulo criado com sucesso.'
    } else if (editingSlug.value) {
      await adminApi.updateChapter(editingSlug.value, form.value)
      feedback.value = 'Capítulo e diretoria atualizados com sucesso.'
    }
    editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao salvar capítulo.'
  } finally {
    saving.value = false
  }
}

async function removeChapter(slug: string, acronym: string) {
  if (!window.confirm(`Remover o capítulo "IEEE ${acronym}"?`)) return
  error.value = ''
  try {
    await adminApi.deleteChapter(slug)
    feedback.value = `Capítulo "IEEE ${acronym}" removido.`
    if (editingSlug.value === slug) editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao remover capítulo.'
  }
}

onMounted(() => void loadList())
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-bold text-[var(--ink-primary)]">Capítulos e Diretorias</h2>
        <p class="text-xs text-[var(--ink-muted)]">
          Atualize as informações dos capítulos e a relação de responsáveis em cada gestão.
        </p>
      </div>
      <button
        type="button"
        class="rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
        @click="startNew"
      >
        + Novo capítulo
      </button>
    </div>

    <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-4 py-2.5 text-xs font-medium text-[var(--ieee-red)]">
      {{ error }}
    </div>
    <div v-if="feedback" class="rounded-md border border-[#b6decb] bg-[#e6f4ee] px-4 py-2.5 text-xs font-medium text-[#005538]">
      {{ feedback }}
    </div>

    <!-- Chapter & Officers Form -->
    <form
      v-if="editingSlug"
      class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] p-5 space-y-5"
      @submit.prevent="saveForm"
    >
      <div class="flex items-center justify-between border-b border-[var(--border-subtle)] pb-3">
        <h3 class="text-base font-bold text-[var(--ink-primary)]">
          {{ isNew ? 'Novo capítulo' : `Editando: IEEE ${form.acronym}` }}
        </h3>
        <button type="button" class="text-xs font-semibold text-[var(--ink-muted)] hover:text-[var(--ink-primary)]" @click="editingSlug = null">
          Cancelar
        </button>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Sigla *</label>
          <input v-model="form.acronym" required placeholder="Ex.: CS" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Slug (URL) *</label>
          <input
            v-model="form.slug"
            :disabled="!isNew"
            required
            placeholder="ex.: cs"
            class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm disabled:bg-[var(--surface-subtle)]"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Estado (opcional)</label>
          <input v-model="form.state" placeholder="Ex.: Em fundação" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Logo</label>
          <select v-model="form.logo" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] bg-white px-3 text-sm">
            <option v-for="l in availableLogos" :key="l.value" :value="l.value">{{ l.label }}</option>
          </select>
        </div>
      </div>

      <div>
        <label class="block text-xs font-semibold text-[var(--ink-primary)]">Nome completo *</label>
        <input v-model="form.name" required placeholder="Ex.: Computer Society" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
      </div>

      <div class="space-y-3 border-t border-[var(--border-subtle)] pt-4">
        <div class="flex items-center justify-between">
          <h4 class="text-sm font-bold text-[var(--ink-primary)]">Diretoria</h4>
          <button
            type="button"
            class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-subtle)] px-3 py-1 text-xs font-semibold text-[var(--ink-primary)] hover:bg-[var(--surface-muted)]"
            @click="addOfficer"
          >
            + Adicionar membro
          </button>
        </div>

        <div
          v-for="(off, idx) in form.officers"
          :key="idx"
          class="flex flex-col gap-2 sm:flex-row sm:items-center"
        >
          <input
            v-model="off.role"
            placeholder="Cargo (ex.: Chair)"
            class="h-9 flex-1 rounded-md border border-[var(--border-strong)] px-3 text-sm"
          />
          <input
            v-model="off.name"
            placeholder="Nome completo"
            class="h-9 flex-[2] rounded-md border border-[var(--border-strong)] px-3 text-sm"
          />
          <div class="flex items-center gap-1">
            <button
              type="button"
              :disabled="idx === 0"
              class="h-9 rounded-md border border-[var(--border-subtle)] px-2 text-xs disabled:opacity-30"
              @click="moveOfficer(idx, -1)"
            >
              ↑
            </button>
            <button
              type="button"
              :disabled="idx === form.officers.length - 1"
              class="h-9 rounded-md border border-[var(--border-subtle)] px-2 text-xs disabled:opacity-30"
              @click="moveOfficer(idx, 1)"
            >
              ↓
            </button>
            <button
              type="button"
              class="h-9 rounded-md border border-[var(--border-subtle)] px-2.5 text-xs font-semibold text-[var(--ieee-red)] hover:bg-[#fdf2f4]"
              @click="removeOfficer(idx)"
            >
              Remover
            </button>
          </div>
        </div>
      </div>

      <div class="flex justify-end gap-2 pt-2 border-t border-[var(--border-subtle)]">
        <button type="button" class="rounded-md border border-[var(--border-strong)] px-4 py-2 text-xs font-semibold" @click="editingSlug = null">
          Cancelar
        </button>
        <button
          type="submit"
          :disabled="saving"
          class="rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)] disabled:opacity-60"
        >
          {{ saving ? 'Salvando...' : 'Salvar capítulo' }}
        </button>
      </div>
    </form>

    <!-- Chapters Table -->
    <div v-if="loading" class="py-8 text-center text-sm text-[var(--ink-muted)]">Carregando...</div>
    <div v-else class="overflow-x-auto rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <table class="w-full text-left text-sm">
        <thead class="bg-[var(--surface-subtle)] text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-3">Capítulo</th>
            <th class="px-4 py-3">Nome</th>
            <th class="px-4 py-3">Membros listados</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)]">
          <tr v-for="ch in chapters" :key="ch.slug">
            <td class="px-4 py-3 font-bold text-[var(--ink-primary)]">IEEE {{ ch.acronym }}</td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">
              {{ ch.name }}
              <span v-if="ch.state" class="ml-1 text-[var(--ink-muted)]">({{ ch.state }})</span>
            </td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">
              {{ ch.officers.map((o) => o.name).join(', ') || '—' }}
            </td>
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-blue)] hover:underline"
                @click="startEdit(ch)"
              >
                Editar
              </button>
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-red)] hover:underline"
                @click="removeChapter(ch.slug, ch.acronym)"
              >
                Excluir
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
