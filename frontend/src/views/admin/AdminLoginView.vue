<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { adminApi } from '@/services/adminApi'

const route = useRoute()
const router = useRouter()

const username = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')

async function handleLogin() {
  error.value = ''
  loading.value = true
  try {
    await adminApi.login(username.value, password.value)
    const redirect = typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/admin')
      ? route.query.redirect
      : '/admin/servicos'
    await router.replace(redirect)
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Falha ao autenticar.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="mx-auto max-w-md px-4 py-14 sm:px-6">
    <div class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-6 sm:p-8">
      <div class="flex items-center gap-3 pb-4 border-b border-[var(--border-subtle)]">
        <img
          src="/assets/brand/ramo.webp"
          alt="Ramo Estudantil IEEE IFF Campos Centro"
          class="h-10 w-10 rounded-full object-contain"
        />
        <div>
          <h1 class="text-lg font-bold text-[var(--ink-primary)]">Administração do Portal</h1>
          <p class="text-xs text-[var(--ink-muted)]">Acesso restrito com credenciais do Portal de Contas</p>
        </div>
      </div>

      <form class="mt-6 space-y-4" @submit.prevent="handleLogin">
        <div
          v-if="error"
          role="alert"
          class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-3 py-2.5 text-xs font-medium text-[var(--ieee-red)]"
        >
          {{ error }}
        </div>

        <div>
          <label for="admin-username" class="block text-xs font-semibold text-[var(--ink-primary)]">
            Usuário ou e-mail institucional
          </label>
          <input
            id="admin-username"
            v-model="username"
            type="text"
            autocomplete="username"
            required
            class="mt-1.5 h-10 w-full rounded-md border border-[var(--border-strong)] bg-[var(--surface-page)] px-3 text-sm text-[var(--ink-primary)] focus:border-[var(--ieee-blue)] focus:outline-none"
          />
        </div>

        <div>
          <label for="admin-password" class="block text-xs font-semibold text-[var(--ink-primary)]">
            Senha
          </label>
          <input
            id="admin-password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            required
            class="mt-1.5 h-10 w-full rounded-md border border-[var(--border-strong)] bg-[var(--surface-page)] px-3 text-sm text-[var(--ink-primary)] focus:border-[var(--ieee-blue)] focus:outline-none"
          />
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="flex h-10 w-full items-center justify-center rounded-md bg-[var(--ieee-blue)] px-4 text-sm font-semibold text-white transition-colors hover:bg-[var(--ieee-blue-hover)] disabled:opacity-60"
        >
          {{ loading ? 'Autenticando...' : 'Entrar na administração' }}
        </button>
      </form>

      <div class="mt-6 border-t border-[var(--border-subtle)] pt-4 text-center">
        <RouterLink to="/" class="text-xs font-semibold text-[var(--ink-link)] hover:underline">
          ← Voltar para a Área de Membros
        </RouterLink>
      </div>
    </div>
  </div>
</template>
