<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import HubIcon from '@/components/ui/HubIcon.vue'

const { config } = useHubStore()
const open = ref(false)
const rootEl = ref<HTMLElement | null>(null)

function onDocClick(e: MouseEvent) {
  if (rootEl.value && !rootEl.value.contains(e.target as Node)) {
    open.value = false
  }
}

function onKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape') open.value = false
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeyDown)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeyDown)
})
</script>

<template>
  <div ref="rootEl" class="relative">
    <button
      type="button"
      class="inline-flex h-9 items-center gap-2 rounded-md bg-[var(--ieee-blue)] px-3.5 text-sm font-semibold text-white transition-colors hover:bg-[var(--ieee-blue-hover)]"
      :aria-expanded="open"
      aria-haspopup="menu"
      @click="open = !open"
    >
      <HubIcon name="account" size-class="h-4 w-4" />
      <span>Minha conta</span>
      <HubIcon
        name="chevron-down"
        size-class="h-3.5 w-3.5 transition-transform"
        :class="open ? 'rotate-180' : ''"
      />
    </button>

    <div
      v-if="open"
      role="menu"
      class="absolute right-0 mt-2 w-72 rounded-md border border-[var(--border-strong)] bg-[var(--surface-panel)] p-2 z-50"
    >
      <div class="rounded bg-[var(--surface-subtle)] px-3 py-2.5 border border-[var(--border-subtle)]">
        <p class="text-[11px] font-bold uppercase tracking-wider text-[var(--ink-muted)]">
          Portal de Contas
        </p>
        <p class="mt-0.5 text-xs font-medium text-[var(--ink-primary)] truncate">
          {{ config.accountHost || 'sso.ieeeiffcampos.com.br' }}
        </p>
      </div>

      <div class="mt-2 space-y-1">
        <a
          :href="config.accountUrl"
          target="_blank"
          rel="noopener noreferrer"
          role="menuitem"
          class="flex items-center justify-between rounded-md bg-[var(--ieee-blue)] px-3 py-2 text-sm font-semibold text-white transition-colors hover:bg-[var(--ieee-blue-hover)]"
          @click="open = false"
        >
          <span>Acessar Portal de Contas</span>
          <HubIcon name="external" size-class="h-4 w-4" />
        </a>

        <a
          :href="config.accountUrl"
          target="_blank"
          rel="noopener noreferrer"
          role="menuitem"
          class="flex items-center justify-between rounded-md px-3 py-2 text-sm font-medium text-[var(--ink-secondary)] transition-colors hover:bg-[var(--surface-subtle)] hover:text-[var(--ink-primary)]"
          @click="open = false"
        >
          <span>Alterar senha e perfil</span>
          <HubIcon name="external" size-class="h-3.5 w-3.5 text-[var(--ink-muted)]" />
        </a>

        <a
          :href="config.mailUrl"
          target="_blank"
          rel="noopener noreferrer"
          role="menuitem"
          class="flex items-center justify-between rounded-md px-3 py-2 text-sm font-medium text-[var(--ink-secondary)] transition-colors hover:bg-[var(--surface-subtle)] hover:text-[var(--ink-primary)]"
          @click="open = false"
        >
          <span>Webmail institucional</span>
          <HubIcon name="external" size-class="h-3.5 w-3.5 text-[var(--ink-muted)]" />
        </a>
      </div>

      <div class="my-2 border-t border-[var(--border-subtle)]" />

      <div class="space-y-1">
        <RouterLink
          to="/documentos/primeiro-acesso"
          role="menuitem"
          class="flex items-center justify-between rounded-md px-3 py-1.5 text-xs font-medium text-[var(--ink-secondary)] transition-colors hover:bg-[var(--surface-subtle)] hover:text-[var(--ink-primary)]"
          @click="open = false"
        >
          <span>Guia de primeiro acesso</span>
          <HubIcon name="arrow-right" size-class="h-3.5 w-3.5 text-[var(--ink-muted)]" />
        </RouterLink>
        <RouterLink
          to="/documentos/conta"
          role="menuitem"
          class="flex items-center justify-between rounded-md px-3 py-1.5 text-xs font-medium text-[var(--ink-secondary)] transition-colors hover:bg-[var(--surface-subtle)] hover:text-[var(--ink-primary)]"
          @click="open = false"
        >
          <span>Recuperação de acesso</span>
          <HubIcon name="arrow-right" size-class="h-3.5 w-3.5 text-[var(--ink-muted)]" />
        </RouterLink>
      </div>
    </div>
  </div>
</template>
