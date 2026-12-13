<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/adminApi'
import type { AuditLog } from '@/types/hub'

const logs = ref<AuditLog[]>([])
const loading = ref(true)
const error = ref('')

function formatDate(iso: string): string {
  if (!iso) return '—'
  try {
    return new Intl.DateTimeFormat('pt-BR', {
      dateStyle: 'short',
      timeStyle: 'short',
    }).format(new Date(iso))
  } catch {
    return iso
  }
}

onMounted(async () => {
  try {
    const res = await adminApi.listAuditLogs()
    logs.value = res.items
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar histórico.'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="space-y-6">
    <div>
      <h2 class="text-lg font-bold text-[var(--ink-primary)]">Histórico de Alterações</h2>
      <p class="text-xs text-[var(--ink-muted)]">
        Registro das últimas alterações realizadas no painel administrativo.
      </p>
    </div>

    <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-4 py-2.5 text-xs font-medium text-[var(--ieee-red)]">
      {{ error }}
    </div>

    <div v-if="loading" class="py-8 text-center text-sm text-[var(--ink-muted)]">Carregando...</div>
    <div v-else-if="logs.length === 0" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-8 text-center text-sm text-[var(--ink-muted)]">
      Nenhuma alteração registrada ainda.
    </div>
    <div v-else class="overflow-x-auto rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <table class="w-full text-left text-sm">
        <thead class="bg-[var(--surface-subtle)] text-xs font-bold uppercase tracking-wider text-[var(--ink-muted)]">
          <tr>
            <th class="px-4 py-3">Data</th>
            <th class="px-4 py-3">Usuário</th>
            <th class="px-4 py-3">Ação</th>
            <th class="px-4 py-3">Resumo</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--border-subtle)]">
          <tr v-for="item in logs" :key="item.id">
            <td class="px-4 py-3 text-xs text-[var(--ink-muted)] whitespace-nowrap">{{ formatDate(item.createdAt) }}</td>
            <td class="px-4 py-3 text-xs font-semibold text-[var(--ink-primary)]">{{ item.username }}</td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">{{ item.entityType }} · {{ item.action }}</td>
            <td class="px-4 py-3 text-xs text-[var(--ink-secondary)]">{{ item.summary }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
