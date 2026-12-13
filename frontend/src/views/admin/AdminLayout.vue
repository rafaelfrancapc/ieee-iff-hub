<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { adminApi } from '@/services/adminApi'
import type { AdminUser } from '@/types/hub'

const route = useRoute()
const router = useRouter()

const checking = ref(true)
const user = ref<AdminUser | null>(null)

const tabs = [
  { to: '/admin/servicos', label: 'Serviços' },
  { to: '/admin/documentos', label: 'Documentação' },
  { to: '/admin/capitulos', label: 'Capítulos e Diretorias' },
  { to: '/admin/configuracoes', label: 'Configurações' },
  { to: '/admin/historico', label: 'Histórico' },
]

onMounted(async () => {
  try {
    const res = await adminApi.me()
    user.value = res.user
  } catch {
    await router.replace({ path: '/admin/entrar', query: { redirect: route.fullPath } })
  } finally {
    checking.value = false
  }
})

async function handleLogout() {
  await adminApi.logout()
  await router.replace('/admin/entrar')
}
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
    <div v-if="checking" class="py-16 text-center text-sm text-[var(--ink-muted)]">
      Verificando sessão administrativa...
    </div>

    <template v-else-if="user">
      <div class="flex flex-col gap-4 border-b border-[var(--border-subtle)] pb-5 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <p class="text-xs font-bold uppercase tracking-wider text-[var(--ieee-blue)]">
            Administração do Portal
          </p>
          <h1 class="mt-0.5 text-2xl font-bold text-[var(--ink-primary)]">
            Gerenciamento de Conteúdo
          </h1>
        </div>

        <div class="flex flex-wrap items-center gap-3">
          <span class="text-xs text-[var(--ink-secondary)]">
            Conectado como <strong class="text-[var(--ink-primary)]">{{ user.displayName }}</strong>
          </span>
          <RouterLink
            to="/"
            class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] px-3 py-1.5 text-xs font-semibold text-[var(--ink-secondary)] hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
          >
            Ver portal
          </RouterLink>
          <button
            type="button"
            class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] px-3 py-1.5 text-xs font-semibold text-[var(--ink-primary)] hover:bg-[var(--surface-subtle)]"
            @click="handleLogout"
          >
            Sair
          </button>
        </div>
      </div>

      <nav aria-label="Seções administrativas" class="mt-4 flex flex-wrap gap-2 border-b border-[var(--border-subtle)] pb-4">
        <RouterLink
          v-for="tab in tabs"
          :key="tab.to"
          :to="tab.to"
          class="rounded-md border px-3.5 py-1.5 text-xs font-semibold transition-colors"
          :class="
            route.path.startsWith(tab.to)
              ? 'border-[var(--ieee-blue)] bg-[var(--ieee-blue)] text-white'
              : 'border-[var(--border-subtle)] bg-[var(--surface-panel)] text-[var(--ink-secondary)] hover:border-[var(--border-strong)]'
          "
        >
          {{ tab.label }}
        </RouterLink>
      </nav>

      <div class="mt-6">
        <RouterView />
      </div>
    </template>
  </div>
</template>
