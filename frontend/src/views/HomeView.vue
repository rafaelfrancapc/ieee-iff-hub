<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import IeeeWedge from '@/components/ui/IeeeWedge.vue'
import HubIcon from '@/components/ui/HubIcon.vue'
import ServiceCard from '@/components/ui/ServiceCard.vue'
import ChapterCard from '@/components/ui/ChapterCard.vue'

const router = useRouter()
const {
  config,
  memberServices,
  infraServices,
  moduleServices,
  documents,
  chapters,
  loading,
  error,
} = useHubStore()

const searchQuery = ref('')

function submitSearch() {
  const q = searchQuery.value.trim()
  void router.push({ path: '/busca', query: q ? { q } : undefined })
}
</script>

<template>
  <div>
    <!-- Full-width Calm Corporate Header Band -->
    <section class="relative overflow-hidden border-b border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <div class="pointer-events-none absolute inset-y-0 right-0 hidden lg:block w-72">
        <IeeeWedge variant="panel" />
      </div>

      <div class="relative z-10 mx-auto max-w-7xl px-4 py-8 sm:px-6 sm:py-10 lg:px-8">
        <div class="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
          <div class="max-w-2xl">
            <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
              Área de Membros
            </h1>
            <p class="mt-2 text-sm sm:text-base text-[var(--ink-secondary)] leading-relaxed">
              Acesso aos serviços internos, gerenciamento de conta, documentação e diretorias do Ramo Estudantil IEEE IFF Campos Centro.
            </p>
          </div>

          <form class="flex w-full max-w-md items-center gap-2" @submit.prevent="submitSearch">
            <div class="relative flex-1">
              <HubIcon
                name="search"
                size-class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-[var(--ink-muted)]"
              />
              <input
                v-model="searchQuery"
                type="search"
                aria-label="Buscar serviços, guias ou capítulos"
                placeholder="Buscar serviços, guias ou diretorias..."
                class="h-10 w-full rounded-md border border-[var(--border-strong)] bg-[var(--surface-page)] pl-9 pr-3 text-sm text-[var(--ink-primary)] placeholder:text-[var(--ink-muted)] focus:border-[var(--ieee-blue)] focus:outline-none"
              />
            </div>
            <button
              type="submit"
              class="inline-flex h-10 shrink-0 items-center justify-center rounded-md bg-[var(--ieee-blue)] px-4 text-sm font-semibold text-white transition-colors hover:bg-[var(--ieee-blue-hover)]"
            >
              Buscar
            </button>
          </form>
        </div>
      </div>
    </section>

    <div class="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8 space-y-10">
      <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[var(--surface-panel)] p-4 text-sm text-[var(--ieee-red)]">
        {{ error }}
      </div>

      <div v-if="loading && memberServices.length === 0" class="py-12 text-center text-sm text-[var(--ink-muted)]">
        Carregando serviços do Ramo...
      </div>

      <template v-else>
        <!-- Section 1: Core Member Services -->
        <section aria-labelledby="heading-member-services">
          <div class="flex items-center justify-between gap-4 mb-4">
            <div>
              <h2 id="heading-member-services" class="text-lg font-bold text-[var(--ink-primary)]">
                Serviços do membro
              </h2>
              <p class="text-xs text-[var(--ink-muted)]">
                Ferramentas de uso diário autenticadas com a conta institucional do Ramo.
              </p>
            </div>
            <RouterLink
              to="/servicos"
              class="inline-flex items-center gap-1 text-xs font-semibold text-[var(--ink-link)] hover:text-[var(--ink-link-hover)]"
            >
              <span>Todos os serviços</span>
              <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
            </RouterLink>
          </div>

          <div class="grid gap-4 md:grid-cols-3">
            <ServiceCard v-for="svc in memberServices" :key="svc.slug" :service="svc" />
          </div>
        </section>

        <!-- Section 2: Infrastructure & Monitoring -->
        <section aria-labelledby="heading-infra-services">
          <div class="mb-4">
            <h2 id="heading-infra-services" class="text-lg font-bold text-[var(--ink-primary)]">
              Infraestrutura e monitoramento
            </h2>
            <p class="text-xs text-[var(--ink-muted)]">
              Acompanhamento de disponibilidade dos serviços e administração de servidores.
            </p>
          </div>

          <div class="grid gap-4 md:grid-cols-2">
            <ServiceCard v-for="svc in infraServices" :key="svc.slug" :service="svc" />
          </div>
        </section>

        <!-- Section 3: Additional Modules as a Quiet Editorial Panel -->
        <section v-if="moduleServices.length > 0" aria-labelledby="heading-module-services">
          <div class="mb-3">
            <h2 id="heading-module-services" class="text-sm font-bold text-[var(--ink-muted)] uppercase tracking-wider">
              Módulos adicionais
            </h2>
          </div>

          <div class="grid md:grid-cols-3 divide-y md:divide-y-0 md:divide-x divide-[var(--border-subtle)] rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
            <div v-for="svc in moduleServices" :key="svc.slug" class="p-5 flex flex-col justify-between">
              <div>
                <div class="flex items-center justify-between gap-2">
                  <h3 class="text-sm font-bold text-[var(--ink-primary)]">{{ svc.title }}</h3>
                  <span class="text-[11px] font-medium text-[var(--ink-muted)]">{{ svc.effectiveState }}</span>
                </div>
                <p class="mt-1.5 text-xs leading-relaxed text-[var(--ink-secondary)]">
                  {{ svc.summary }}
                </p>
              </div>
              <div class="mt-3">
                <a
                  v-if="svc.configured"
                  :href="svc.targetUrl"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="inline-flex items-center gap-1 text-xs font-semibold text-[var(--ieee-blue)] hover:underline"
                >
                  <span>Acessar</span>
                  <HubIcon name="external" size-class="h-3 w-3" />
                </a>
                <RouterLink
                  v-else
                  :to="`/servicos/${svc.slug}`"
                  class="inline-flex items-center gap-1 text-xs font-semibold text-[var(--ieee-blue)] hover:underline"
                >
                  <span>Orientações</span>
                  <HubIcon name="arrow-right" size-class="h-3 w-3" />
                </RouterLink>
              </div>
            </div>
          </div>
        </section>

        <!-- Section 4: Asymmetric Band - Chapters & Operational Docs -->
        <section class="grid gap-8 lg:grid-cols-12 items-start">
          <div class="lg:col-span-7">
            <div class="flex items-center justify-between gap-4 mb-4">
              <div>
                <h2 class="text-lg font-bold text-[var(--ink-primary)]">
                  Diretorias dos capítulos
                </h2>
                <p class="text-xs text-[var(--ink-muted)]">
                  Capítulos técnicos estudantis e responsáveis atuais.
                </p>
              </div>
              <RouterLink
                to="/capitulos"
                class="inline-flex items-center gap-1 text-xs font-semibold text-[var(--ink-link)] hover:text-[var(--ink-link-hover)]"
              >
                <span>Consultar diretorias</span>
                <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
              </RouterLink>
            </div>

            <div class="grid gap-4 sm:grid-cols-2">
              <ChapterCard v-for="ch in chapters" :key="ch.slug" :chapter="ch" />
            </div>
          </div>

          <aside class="lg:col-span-5 space-y-4">
            <div class="flex items-center justify-between gap-4">
              <div>
                <h2 class="text-lg font-bold text-[var(--ink-primary)]">
                  Documentação
                </h2>
                <p class="text-xs text-[var(--ink-muted)]">
                  Guias públicos de acesso e normas do Ramo.
                </p>
              </div>
              <RouterLink
                to="/documentos"
                class="inline-flex items-center gap-1 text-xs font-semibold text-[var(--ink-link)] hover:text-[var(--ink-link-hover)]"
              >
                <span>Ver todos</span>
                <HubIcon name="arrow-right" size-class="h-3.5 w-3.5" />
              </RouterLink>
            </div>

            <div class="divide-y divide-[var(--border-subtle)] rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
              <RouterLink
                v-for="doc in documents"
                :key="doc.slug"
                :to="`/documentos/${doc.slug}`"
                class="flex items-center justify-between gap-3 px-4 py-3.5 transition-colors hover:bg-[var(--surface-subtle)]"
              >
                <div class="min-w-0">
                  <p class="text-sm font-semibold text-[var(--ink-primary)] truncate">
                    {{ doc.title }}
                  </p>
                  <p class="mt-0.5 text-xs text-[var(--ink-muted)] truncate">
                    {{ doc.category }} · {{ doc.state }}
                  </p>
                </div>
                <HubIcon name="arrow-right" size-class="h-4 w-4 shrink-0 text-[var(--ink-muted)]" />
              </RouterLink>
            </div>

            <div class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-4 text-xs leading-relaxed text-[var(--ink-secondary)]">
              <p class="font-bold text-[var(--ink-primary)]">Autenticação e segurança</p>
              <p class="mt-1">
                Este portal não solicita nem armazena senhas. Gerencie sua senha exclusivamente no
                <a :href="config.accountUrl" target="_blank" rel="noopener noreferrer" class="font-semibold text-[var(--ink-link)] underline">
                  Portal de Contas
                </a>
                ou consulte a
                <RouterLink to="/ajuda" class="font-semibold text-[var(--ink-link)] underline">
                  página de ajuda
                </RouterLink>.
              </p>
            </div>
          </aside>
        </section>
      </template>
    </div>
  </div>
</template>
