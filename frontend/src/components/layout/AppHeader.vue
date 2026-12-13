<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import HubIcon from '@/components/ui/HubIcon.vue'
import AccountMenu from './AccountMenu.vue'
import CommandSearchModal from './CommandSearchModal.vue'

const route = useRoute()
const { config } = useHubStore()

const mobileOpen = ref(false)
const searchOpen = ref(false)

const navItems = [
  { to: '/', label: 'Início' },
  { to: '/servicos', label: 'Serviços' },
  { to: '/documentos', label: 'Documentação' },
  { to: '/capitulos', label: 'Capítulos' },
  { to: '/ajuda', label: 'Ajuda' },
]

function isActive(path: string): boolean {
  if (path === '/') return route.path === '/'
  return route.path === path || route.path.startsWith(path + '/')
}

function onGlobalKeyDown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  const isInput =
    target &&
    (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)
  if (!isInput && e.key === '/') {
    e.preventDefault()
    searchOpen.value = true
  }
}

watch(
  () => route.fullPath,
  () => {
    mobileOpen.value = false
  },
)

onMounted(() => document.addEventListener('keydown', onGlobalKeyDown))
onBeforeUnmount(() => document.removeEventListener('keydown', onGlobalKeyDown))
</script>

<template>
  <header class="sticky top-0 z-40 border-b border-[var(--border-subtle)] bg-[var(--surface-panel)]">
    <div class="mx-auto flex h-16 max-w-7xl items-center justify-between gap-4 px-4 sm:px-6 lg:px-8">
      <!-- Authentic Student Branch Lockup -->
      <RouterLink to="/" class="flex items-center gap-3 min-w-0">
        <img
          src="/assets/brand/ramo.webp"
          alt="Ramo Estudantil IEEE IFF Campos Centro"
          class="h-10 w-10 shrink-0 rounded-full object-contain"
        />
        <div class="hidden sm:block h-7 w-px bg-[var(--border-subtle)]" aria-hidden="true" />
        <div class="min-w-0 leading-tight">
          <span class="block text-sm font-bold tracking-tight text-[var(--ink-primary)] truncate">
            IFF Campos Centro
          </span>
          <span class="block text-xs font-semibold text-[var(--ieee-blue)] truncate">
            Área de Membros
          </span>
        </div>
      </RouterLink>

      <!-- Desktop Navigation -->
      <nav aria-label="Navegação principal" class="hidden md:flex h-full items-center gap-6">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="inline-flex h-full items-center border-b-2 text-sm font-semibold transition-colors"
          :class="
            isActive(item.to)
              ? 'border-[var(--ieee-blue)] text-[var(--ieee-blue)]'
              : 'border-transparent text-[var(--ink-secondary)] hover:text-[var(--ink-primary)]'
          "
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <!-- Right Controls -->
      <div class="flex items-center gap-2.5">
        <button
          type="button"
          class="hidden sm:inline-flex h-9 items-center gap-2 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-page)] px-3 text-xs font-medium text-[var(--ink-muted)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--ink-primary)]"
          @click="searchOpen = true"
        >
          <HubIcon name="search" size-class="h-3.5 w-3.5" />
          <span>Buscar</span>
        </button>

        <div class="hidden sm:block">
          <AccountMenu />
        </div>

        <button
          type="button"
          class="inline-flex h-9 w-9 items-center justify-center rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] text-[var(--ink-primary)] md:hidden"
          :aria-expanded="mobileOpen"
          aria-label="Abrir menu"
          @click="mobileOpen = !mobileOpen"
        >
          <HubIcon :name="mobileOpen ? 'close' : 'menu'" size-class="h-5 w-5" />
        </button>
      </div>
    </div>

    <!-- Mobile Navigation Drawer -->
    <div
      v-if="mobileOpen"
      class="border-t border-[var(--border-subtle)] bg-[var(--surface-panel)] px-4 py-4 md:hidden"
    >
      <nav aria-label="Navegação móvel" class="flex flex-col gap-1">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="rounded-md px-3 py-2 text-sm font-semibold"
          :class="
            isActive(item.to)
              ? 'bg-[var(--surface-subtle)] text-[var(--ieee-blue)]'
              : 'text-[var(--ink-secondary)] hover:bg-[var(--surface-subtle)]'
          "
        >
          {{ item.label }}
        </RouterLink>
      </nav>

      <div class="mt-4 flex flex-col gap-2 border-t border-[var(--border-subtle)] pt-4">
        <button
          type="button"
          class="flex w-full items-center justify-center gap-2 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-subtle)] px-3 py-2 text-sm font-semibold text-[var(--ink-primary)]"
          @click="
            mobileOpen = false;
            searchOpen = true
          "
        >
          <HubIcon name="search" size-class="h-4 w-4" />
          <span>Buscar serviços e guias</span>
        </button>

        <a
          :href="config.accountUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="flex w-full items-center justify-center gap-2 rounded-md bg-[var(--ieee-blue)] px-3 py-2.5 text-sm font-semibold text-white"
        >
          <HubIcon name="account" size-class="h-4 w-4" />
          <span>Minha conta</span>
          <HubIcon name="external" size-class="h-3.5 w-3.5" />
        </a>
      </div>
    </div>

    <CommandSearchModal :open="searchOpen" @close="searchOpen = false" />
  </header>
</template>
