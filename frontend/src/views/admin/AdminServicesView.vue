<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/adminApi'
import { useHubStore } from '@/composables/useHubStore'
import type { HubService, ServiceGroup, StateTone } from '@/types/hub'

const { refresh } = useHubStore()

const services = ref<HubService[]>([])
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const feedback = ref('')

const editingSlug = ref<string | null>(null)
const isNew = ref(false)
const showPreview = ref(false)
const previewHtml = ref('')

const form = ref<{
  slug: string
  title: string
  summary: string
  category: string
  group: ServiceGroup
  software: string
  icon: string
  state: string
  stateTone: StateTone
  access: string
  source: string
  targetUrl: string
  contentMarkdown: string
  sortOrder: number
  visible: boolean
}>({
  slug: '',
  title: '',
  summary: '',
  category: 'Serviços',
  group: 'membros',
  software: '',
  icon: 'docs',
  state: 'Ativo',
  stateTone: 'active',
  access: 'Conta do Ramo',
  source: '',
  targetUrl: '',
  contentMarkdown: '',
  sortOrder: 0,
  visible: true,
})

const iconOptions = [
  { value: 'cloud', label: 'Nuvem' },
  { value: 'mail', label: 'E-mail' },
  { value: 'account', label: 'Conta / Usuário' },
  { value: 'monitoring', label: 'Gráfico / Monitoramento' },
  { value: 'server', label: 'Servidor' },
  { value: 'inventory', label: 'Patrimônio / Caixa' },
  { value: 'code', label: 'Código / Repositórios' },
  { value: 'docs', label: 'Documentação' },
]

async function loadList() {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.listServices()
    services.value = res.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar serviços.'
  } finally {
    loading.value = false
  }
}

function startNew() {
  isNew.value = true
  editingSlug.value = '__new__'
  showPreview.value = false
  feedback.value = ''
  error.value = ''
  form.value = {
    slug: '',
    title: '',
    summary: '',
    category: 'Serviços',
    group: 'membros',
    software: '',
    icon: 'docs',
    state: 'Ativo',
    stateTone: 'active',
    access: 'Conta do Ramo',
    source: '',
    targetUrl: '',
    contentMarkdown: '## Orientações\n\nDescreva aqui como acessar e utilizar este serviço.',
    sortOrder: services.value.length + 1,
    visible: true,
  }
}

async function startEdit(slug: string) {
  error.value = ''
  feedback.value = ''
  showPreview.value = false
  try {
    const res = await adminApi.getService(slug)
    const s = res.service
    isNew.value = false
    editingSlug.value = s.slug
    form.value = {
      slug: s.slug,
      title: s.title,
      summary: s.summary,
      category: s.category,
      group: s.group,
      software: s.software || '',
      icon: s.icon || 'docs',
      state: s.state || 'Ativo',
      stateTone: s.stateTone || 'active',
      access: s.access || 'Conta do Ramo',
      source: s.source || '',
      targetUrl: s.targetUrl || '',
      contentMarkdown: s.contentMarkdown || '',
      sortOrder: s.sortOrder || 0,
      visible: s.visible !== false,
    }
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao abrir serviço.'
  }
}

async function togglePreview() {
  if (!showPreview.value) {
    const res = await adminApi.previewMarkdown(form.value.contentMarkdown)
    previewHtml.value = res.html
  }
  showPreview.value = !showPreview.value
}

async function saveForm() {
  saving.value = true
  error.value = ''
  feedback.value = ''
  try {
    if (isNew.value) {
      await adminApi.createService(form.value)
      feedback.value = 'Serviço criado com sucesso.'
    } else if (editingSlug.value) {
      await adminApi.updateService(editingSlug.value, form.value)
      feedback.value = 'Serviço atualizado com sucesso.'
    }
    editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao salvar serviço.'
  } finally {
    saving.value = false
  }
}

async function removeService(slug: string, title: string) {
  if (!window.confirm(`Remover o serviço "${title}"?`)) return
  error.value = ''
  try {
    await adminApi.deleteService(slug)
    feedback.value = `Serviço "${title}" removido.`
    if (editingSlug.value === slug) editingSlug.value = null
    await loadList()
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao remover serviço.'
  }
}

async function moveService(index: number, delta: number) {
  const target = index + delta
  if (target < 0 || target >= services.value.length) return
  const list = [...services.value]
  const [moved] = list.splice(index, 1)
  list.splice(target, 0, moved)
  services.value = list
  try {
    await adminApi.reorderServices(list.map((s) => s.slug))
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao reordenar.'
  }
}

onMounted(() => void loadList())
</script>

<template>
  <div class="space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div>
        <h2 class="text-lg font-bold text-[var(--ink-primary)]">Cartões de Serviços e Redirecionamento</h2>
        <p class="text-xs text-[var(--ink-muted)]">
          Adicione, edite, reordene ou oculte os redirecionamentos exibidos na Área de Membros.
        </p>
      </div>
      <button
        type="button"
        class="rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
        @click="startNew"
      >
        + Novo serviço
      </button>
    </div>

    <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-4 py-2.5 text-xs font-medium text-[var(--ieee-red)]">
      {{ error }}
    </div>
    <div v-if="feedback" class="rounded-md border border-[#b6decb] bg-[#e6f4ee] px-4 py-2.5 text-xs font-medium text-[#005538]">
      {{ feedback }}
    </div>

    <!-- Editor Form -->
    <form
      v-if="editingSlug"
      class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] p-5 space-y-4"
      @submit.prevent="saveForm"
    >
      <div class="flex items-center justify-between border-b border-[var(--border-subtle)] pb-3">
        <h3 class="text-base font-bold text-[var(--ink-primary)]">
          {{ isNew ? 'Novo serviço' : `Editando: ${form.title}` }}
        </h3>
        <button type="button" class="text-xs font-semibold text-[var(--ink-muted)] hover:text-[var(--ink-primary)]" @click="editingSlug = null">
          Cancelar
        </button>
      </div>

      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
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
            placeholder="ex.: biblioteca-ieee"
            class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm disabled:bg-[var(--surface-subtle)]"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Endereço (URL externa)</label>
          <input
            v-model="form.targetUrl"
            type="url"
            placeholder="https://..."
            class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm"
          />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Grupo na página inicial</label>
          <select v-model="form.group" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] bg-white px-3 text-sm">
            <option value="membros">Serviços do membro</option>
            <option value="infraestrutura">Infraestrutura e monitoramento</option>
            <option value="modulos">Módulos adicionais</option>
          </select>
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Categoria</label>
          <input v-model="form.category" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Acesso</label>
          <input v-model="form.access" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Ícone</label>
          <select v-model="form.icon" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] bg-white px-3 text-sm">
            <option v-for="opt in iconOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
          </select>
        </div>
        <div>
          <label class="block text-xs font-semibold text-[var(--ink-primary)]">Situação</label>
          <select v-model="form.stateTone" class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] bg-white px-3 text-sm">
            <option value="active">Ativo (normal)</option>
            <option value="restricted">Acesso restrito</option>
            <option value="planned">Em breve</option>
          </select>
        </div>
        <div class="flex items-end pb-1.5">
          <label class="inline-flex items-center gap-2 text-xs font-semibold text-[var(--ink-primary)] cursor-pointer">
            <input v-model="form.visible" type="checkbox" class="h-4 w-4 accent-[var(--ieee-blue)]" />
            <span>Visível na Área de Membros</span>
          </label>
        </div>
      </div>

      <div>
        <label class="block text-xs font-semibold text-[var(--ink-primary)]">Descrição curta *</label>
        <input v-model="form.summary" required class="mt-1 h-9 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm" />
      </div>

      <div>
        <div class="flex items-center justify-between mb-1">
          <label class="text-xs font-semibold text-[var(--ink-primary)]">Guia de orientações (Markdown)</label>
          <button type="button" class="text-xs font-semibold text-[var(--ieee-blue)] hover:underline" @click="togglePreview">
            {{ showPreview ? 'Editar texto' : 'Pré-visualizar' }}
          </button>
        </div>
        <textarea
          v-if="!showPreview"
          v-model="form.contentMarkdown"
          rows="8"
          class="w-full rounded-md border border-[var(--border-strong)] p-3 font-mono text-xs text-[var(--ink-primary)] focus:border-[var(--ieee-blue)] focus:outline-none"
        />
        <div v-else class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-page)] p-4 prose-ieee" v-html="previewHtml" />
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
          {{ saving ? 'Salvando...' : 'Salvar serviço' }}
        </button>
      </div>
    </form>

    <!-- Services Table -->
    <div v-if="loading" class="py-8 text-center text-sm text-[var(--ink-muted)]">Carregando...</div>
    <div v-else class="overflow-x-auto rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <table class="w-full text-left text-sm">
        <thead class="bg-[var(--surface-subtle)] text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-3">Ordem</th>
            <th class="px-4 py-3">Serviço</th>
            <th class="px-4 py-3">Endereço</th>
            <th class="px-4 py-3">Grupo</th>
            <th class="px-4 py-3">Visível</th>
            <th class="px-4 py-3 text-right">Ações</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)]">
          <tr v-for="(svc, idx) in services" :key="svc.slug">
            <td class="px-4 py-3 whitespace-nowrap">
              <div class="inline-flex items-center gap-1">
                <button
                  type="button"
                  :disabled="idx === 0"
                  class="rounded border border-[var(--border-subtle)] px-1.5 py-0.5 text-xs disabled:opacity-30"
                  title="Mover para cima"
                  @click="moveService(idx, -1)"
                >
                  ↑
                </button>
                <button
                  type="button"
                  :disabled="idx === services.length - 1"
                  class="rounded border border-[var(--border-subtle)] px-1.5 py-0.5 text-xs disabled:opacity-30"
                  title="Mover para baixo"
                  @click="moveService(idx, 1)"
                >
                  ↓
                </button>
              </div>
            </td>
            <td class="px-4 py-3">
              <p class="font-bold text-[var(--ink-primary)]">{{ svc.title }}</p>
              <p class="text-xs text-[var(--ink-muted)]">/{{ svc.slug }}</p>
            </td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">
              {{ svc.hostname || '—' }}
            </td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)] capitalize">
              {{ svc.group }}
            </td>
            <td class="px-4 py-3 text-xs">
              <span :class="svc.visible ? 'text-[#005538] font-semibold' : 'text-[var(--ink-muted)]'">
                {{ svc.visible ? 'Sim' : 'Oculto' }}
              </span>
            </td>
            <td class="px-4 py-3 text-right whitespace-nowrap space-x-2">
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-blue)] hover:underline"
                @click="startEdit(svc.slug)"
              >
                Editar
              </button>
              <button
                type="button"
                class="text-xs font-semibold text-[var(--ieee-red)] hover:underline"
                @click="removeService(svc.slug, svc.title)"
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
