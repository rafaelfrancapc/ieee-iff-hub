<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/adminApi'
import { useHubStore } from '@/composables/useHubStore'
import type { HubDocument } from '@/types/hub'

const { refresh } = useHubStore()

const documents = ref<HubDocument[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const feedback = ref('')

const editingSlug = ref<string | null>(null)
const isNew = ref(false)
const activePane = ref<'write' | 'preview'>('write')
const previewHtml = ref('')

const form = ref({
  slug: '',
  title: '',
  summary: '',
  category: 'Acesso',
  state: 'Guia de acesso',
  access: 'Público',
  source: '',
  contentMarkdown: '',
  sortOrder: 0,
})

async function loadList() {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.listDocuments()
    documents.value = res.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar documentos.'
  } finally {
    loading.value = false
  }
}

function startNew() {
  isNew.value = true
  editingSlug.value = '__new__'
  activePane.value = 'write'
  feedback.value = ''
  error.value = ''
  form.value = {
    slug: '',
    title: '',
    summary: '',
    category: 'Acesso',
    state: 'Guia de acesso',
    access: 'Público',
    source: '',
    contentMarkdown: '## Introdução\n\nEscreva o conteúdo do guia em Markdown.',
    sortOrder: documents.value.length + 1,
  }
}

async function startEdit(slug: string) {
  error.value = ''
  feedback.value = ''
  activePane.value = 'write'
  try {
    const res = await adminApi.getDocument(slug)
    const d = res.document
    isNew.value = false
    editingSlug.value = d.slug
    form.value = {
      slug: d.slug,
      title: d.title,
      summary: d.summary,
      category: d.category,
      state: d.state,
      access: d.access,
      source: d.source,
      contentMarkdown: d.contentMarkdown || '',
      sortOrder: d.sortOrder || 0,
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar documento.'
  }
}

async function openPreview() {
  activePane.value = 'preview'
  const res = await adminApi.previewMarkdown(form.value.contentMarkdown)
  previewHtml.value = res.html
}

async function saveForm() {
  saving.value = true
  error.value = ''
  feedback.value = ''
  try {
    if (isNew.value) {
      await adminApi.createDocument(form.value)
      feedback.value = 'Documento criado com sucesso.'
    } else if (editingSlug.value) {
      await adminApi.updateDocument(editingSlug.value, form.value)
      feedback.value = 'Documento atualizado com sucesso.'
    }
    editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao salvar documento.'
  } finally {
    saving.value = false
  }
}

async function removeDoc(slug: string, title: string) {
  if (!window.confirm(`Remover o documento "${title}"?`)) return
  error.value = ''
  try {
    await adminApi.deleteDocument(slug)
    feedback.value = `Documento "${title}" removido.`
    if (editingSlug.value === slug) editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao remover documento.'
  }
}

onMounted(() => void loadList())
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-bold text-[var(--ink-primary)]">Documentação e Guias Públicos</h2>
        <p class="text-xs text-[var(--ink-muted)]">
          Edite guias de acesso, normas e documentos de referência exibidos no portal.
        </p>
      </div>
      <button
        type="button"
        class="rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
        @click="startNew"
      >
        + Novo documento
      </button>
    </div>

    <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-4 py-2.5 text-xs font-medium text-[var(--ieee-red)]">
      {{ error }}
    </div>
    <div v-if="feedback" class="rounded-md border border-[#b6decb] bg-[#e6f4ee] px-4 py-2.5 text-xs font-medium text-[#005538]">
      {{ feedback }}
    </div>

    <!-- Markdown Editor -->
    <form
      v-if="editingSlug"
      class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] p-5 space-y-4"
      @submit.prevent="saveForm"
    >
      <div class="flex items-center justify-between border-b border-[var(--border-subtle)] pb-3">
        <h3 class="text-base font-bold text-[var(--ink-primary)]">
          {{ isNew ? 'Novo documento' : `Editando: ${form.title}` }}
        </h3>
        <button type="button" class="text-xs font-semibold text-[var(--ink-muted)] hover:text-[var(--ink-primary)]" @click="editingSlug = null">
          Cancelar
        </button>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Título *</label>
          <input v-model="form.title" required class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Slug (URL) *</label>
          <input
            v-model="form.slug"
            :disabled="!isNew"
            required
            placeholder="ex.: manual-laboratorio"
            class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm disabled:bg-[var(--surface-subtle)]"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Categoria</label>
          <input v-model="form.category" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Rótulo de estado</label>
          <input v-model="form.state" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
      </div>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Resumo *</label>
          <input v-model="form.summary" required class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Nota de rodapé / origem</label>
          <input v-model="form.source" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
      </div>

      <div>
        <div class="flex items-center gap-2 border-b border-[var(--border-subtle)] pb-2 mb-3">
          <button
            type="button"
            class="rounded-md px-3 py-1 text-xs font-semibold"
            :class="activePane === 'write' ? 'bg-[var(--ieee-blue)] text-white' : 'text-[var(--ink-secondary)] hover:bg-[var(--surface-subtle)]'"
            @click="activePane = 'write'"
          >
            Escrever (Markdown)
          </button>
          <button
            type="button"
            class="rounded-md px-3 py-1 text-xs font-semibold"
            :class="activePane === 'preview' ? 'bg-[var(--ieee-blue)] text-white' : 'text-[var(--ink-secondary)] hover:bg-[var(--surface-subtle)]'"
            @click="openPreview"
          >
            Pré-visualização
          </button>
        </div>

        <textarea
          v-if="activePane === 'write'"
          v-model="form.contentMarkdown"
          rows="14"
          class="w-full rounded-md border border-[var(--border-strong)] p-3 font-mono text-xs text-[var(--ink-primary)] focus:border-[var(--ieee-blue)] focus:outline-none"
        />
        <div v-else class="min-h-64 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-page)] p-5 prose-ieee" v-html="previewHtml" />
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
          {{ saving ? 'Salvando...' : 'Salvar documento' }}
        </button>
      </div>
    </form>

    <!-- Documents Table -->
    <div v-if="loading" class="py-8 text-center text-sm text-[var(--ink-muted)]">Carregando...</div>
    <div v-else class="overflow-x-auto rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <table class="w-full text-left text-sm">
        <thead class="bg-[var(--surface-subtle)] text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-3">Título</th>
            <th class="px-4 py-3">Categoria</th>
            <th class="px-4 py-3">Estado</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)]">
          <tr v-for="doc in documents" :key="doc.slug">
            <td class="px-4 py-3">
              <p class="font-bold text-[var(--ink-primary)]">{{ doc.title }}</p>
              <p class="text-xs text-[var(--ink-muted)]">/documentos/{{ doc.slug }}</p>
            </td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">{{ doc.category }}</td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">{{ doc.state }}</td>
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-blue)] hover:underline"
                @click="startEdit(doc.slug)"
              >
                Editar
              </button>
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-red)] hover:underline"
                @click="removeDoc(doc.slug, doc.title)"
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
