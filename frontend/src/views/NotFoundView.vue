<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="mx-auto max-w-3xl px-4 py-16 text-center">
    <p class="text-xs font-bold uppercase tracking-widest text-[var(--ieee-blue)]">
      Erro 404
    </p>
    <h1 class="mt-2 text-2xl font-bold text-[var(--ink-primary)] sm:text-3xl">
      Página não encontrada
    </h1>
    <p class="mt-2 text-sm text-[var(--ink-secondary)]">
      O endereço acessado não existe na Área de Membros.
    </p>
    <div class="mt-6 flex items-center justify-center gap-3">
      <RouterLink
        to="/"
        class="rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-sm font-semibold text-white hover:bg-[var(--ieee-blue-hover)]"
      >
        Voltar ao início
      </RouterLink>
      <RouterLink
        to="/servicos"
        class="rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] px-4 py-2 text-sm font-semibold text-[var(--ink-primary)] hover:bg-[var(--surface-subtle)]"
      >
        Ver serviços
      </RouterLink>
    </div>
  </div>
</template>
