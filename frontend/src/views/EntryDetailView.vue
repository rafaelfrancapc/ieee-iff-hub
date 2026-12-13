<script setup lang="ts">
import { ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { hubApi } from '@/services/api'
import type { HubDocument, HubService } from '@/types/hub'
import HubIcon from '@/components/ui/HubIcon.vue'
import StatusBadge from '@/components/ui/StatusBadge.vue'

const props = defineProps<{
  collection: 'servicos' | 'documentos'
}>()

const route = useRoute()
const loading = ref(true)
const notFound = ref(false)
const service = ref<HubService | null>(null)
const documentEntry = ref<HubDocument | null>(null)
const bodyHtml = ref('')

async function loadEntry() {
  const slug = String(route.params.slug || '')
  loading.value = true
  notFound.value = false
  service.value = null
  documentEntry.value = null
  bodyHtml.value = ''

  try {
    if (props.collection === 'servicos') {
      const res = await hubApi.getService(slug)
      service.value = res.service
      bodyHtml.value = res.bodyHtml
    } else {
      const res = await hubApi.getDocument(slug)
      documentEntry.value = res.document
      bodyHtml.value = res.bodyHtml
    }
  } catch {
    notFound.value = true
  } finally {
    loading.value = false
  }
}

watch(() => [props.collection, route.params.slug], () => void loadEntry(), { immediate: true })
</script>

<template>
  <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
    <nav aria-label="Breadcrumb" class="mb-6 flex items-center gap-2 text-xs text-[var(--ink-muted)]">
      <RouterLink to="/" class="hover:text-[var(--ink-primary)]">Início</RouterLink>
      <span aria-hidden="true">/</span>
      <RouterLink
        :to="collection === 'servicos' ? '/servicos' : '/documentos'"
        class="hover:text-[var(--ink-primary)]"
      >
        {{ collection === 'servicos' ? 'Serviços' : 'Documentação' }}
      </RouterLink>
      <span aria-hidden="true">/</span>
      <span class="font-semibold text-[var(--ink-primary)]">
        {{ service?.title || documentEntry?.title || 'Detalhes' }}
      </span>
    </nav>

    <div v-if="loading" class="py-12 text-center text-sm text-[var(--ink-muted)]">
      Carregando conteúdo...
    </div>

    <div v-else-if="notFound" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-8 text-center">
      <h1 class="text-xl font-bold text-[var(--ink-primary)]">Item não encontrado</h1>
      <p class="mt-2 text-sm text-[var(--ink-secondary)]">
        O endereço solicitado não corresponde a nenhum serviço ou documento cadastrado.
      </p>
      <RouterLink
        :to="collection === 'servicos' ? '/servicos' : '/documentos'"
        class="mt-4 inline-flex items-center gap-2 rounded-md bg-[var(--ieee-blue)] px-4 py-2 text-sm font-semibold text-white"
      >
        Voltar ao catálogo
      </RouterLink>
    </div>

    <div v-else class="grid gap-8 lg:grid-cols-12 items-start">
      <aside class="lg:col-span-4 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-5 space-y-4">
        <div>
          <StatusBadge
            v-if="(service && (service.effectiveTone === 'restricted' || !service.configured)) || documentEntry"
            :label="service ? service.effectiveState : documentEntry!.state"
            :tone="service ? service.effectiveTone : 'public'"
          />
          <h1 class="mt-2 text-xl font-bold text-[var(--ink-primary)]">
            {{ service?.title || documentEntry?.title }}
          </h1>
          <p class="mt-1.5 text-sm text-[var(--ink-secondary)]">
            {{ service?.summary || documentEntry?.summary }}
          </p>
        </div>

        <dl class="divide-y divide-[var(--border-subtle)] border-t border-[var(--border-subtle)] text-xs">
          <div v-if="service?.hostname" class="flex justify-between gap-2 py-2.5">
            <dt class="text-[var(--ink-muted)]">Endereço</dt>
            <dd class="font-semibold text-[var(--ink-link)]">{{ service.hostname }}</dd>
          </div>
          <div class="flex justify-between gap-2 py-2.5">
            <dt class="text-[var(--ink-muted)]">Categoria</dt>
            <dd class="font-semibold text-[var(--ink-primary)]">
              {{ service?.category || documentEntry?.category }}
            </dd>
          </div>
          <div class="flex justify-between gap-2 py-2.5">
            <dt class="text-[var(--ink-muted)]">Acesso</dt>
            <dd class="font-semibold text-[var(--ink-primary)]">
              {{ service?.access || documentEntry?.access }}
            </dd>
          </div>
        </dl>

        <a
          v-if="service?.configured"
          :href="service.targetUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="flex w-full items-center justify-center gap-2 rounded-md bg-[var(--ieee-blue)] px-4 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-[var(--ieee-blue-hover)]"
        >
          <span>Acessar {{ service.title }}</span>
          <HubIcon name="external" size-class="h-4 w-4" />
        </a>

        <p class="text-xs text-[var(--ink-muted)] leading-relaxed">
          {{ service?.source || documentEntry?.source }}
        </p>
      </aside>

      <article class="lg:col-span-8 rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-6 sm:p-8">
        <div class="prose-ieee" v-html="bodyHtml" />
      </article>
    </div>
  </div>
</template>
