<script setup lang="ts">
import { onMounted } from 'vue'
import { RouterView } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import IeeeUtilityBar from '@/components/layout/IeeeUtilityBar.vue'
import AppHeader from '@/components/layout/AppHeader.vue'
import AppFooter from '@/components/layout/AppFooter.vue'

const { ensureLoaded } = useHubStore()

onMounted(() => {
  void ensureLoaded()
})
</script>

<template>
  <div class="flex min-h-screen flex-col bg-[var(--surface-page)] text-[var(--ink-primary)]">
    <a
      href="#conteudo-principal"
      class="sr-only focus:not-sr-only focus:fixed focus:left-4 focus:top-4 focus:z-50 focus:rounded-md focus:bg-[var(--ieee-blue)] focus:px-4 focus:py-2 focus:text-sm focus:font-semibold focus:text-white"
    >
      Pular para o conteúdo principal
    </a>

    <IeeeUtilityBar />
    <AppHeader />

    <main id="conteudo-principal" class="flex-1">
      <RouterView />
    </main>

    <AppFooter />
  </div>
</template>
