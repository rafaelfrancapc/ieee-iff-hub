<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import HubIcon from '@/components/ui/HubIcon.vue'

const { config } = useHubStore()

const faqs = [
  {
    q: 'A minha conta da Área de Membros é a mesma do site internacional do IEEE?',
    a: 'Não. A conta do Ramo Estudantil é gerenciada no Portal de Contas em sso.ieeeiffcampos.com.br e é independente da sua conta global do IEEE.',
  },
  {
    q: 'Como altero minha senha ou atualizo meus dados cadastrais?',
    a: 'Utilize o menu "Minha conta" no topo da página ou acesse diretamente sso.ieeeiffcampos.com.br. Este portal nunca solicita nem armazena senhas.',
  },
  {
    q: 'Quais serviços utilizam a conta institucional do Ramo?',
    a: 'A Nuvem (nuvem.ieeeiffcampos.com.br), o Webmail institucional (mail.ieeeiffcampos.com.br) e os demais serviços integrados ao Portal de Contas.',
  },
  {
    q: 'Quem possui acesso ao painel de Administração (admin.ieeeiffcampos.com.br)?',
    a: 'O painel administrativo é restrito aos responsáveis pela infraestrutura do Ramo, designados pela diretoria.',
  },
  {
    q: 'Para que serve o painel de Monitoramento (monitoramento.ieeeiffcampos.com.br)?',
    a: 'Permite acompanhar a disponibilidade e o desempenho dos serviços internos. Caso algum serviço apresente instabilidade, consulte o painel antes de acionar o suporte.',
  },
]
</script>

<template>
  <div class="mx-auto max-w-5xl px-4 py-8 sm:px-6 lg:px-8 space-y-8">
    <div class="border-b border-[var(--border-subtle)] pb-6">
      <h1 class="text-2xl font-bold tracking-tight text-[var(--ink-primary)] sm:text-3xl">
        Ajuda de acesso
      </h1>
      <p class="mt-1 text-sm text-[var(--ink-secondary)]">
        Perguntas frequentes sobre o Portal de Contas, os serviços internos e o suporte técnico do Ramo.
      </p>
    </div>

    <div class="grid gap-4 sm:grid-cols-2">
      <a
        :href="config.accountUrl"
        target="_blank"
        rel="noopener noreferrer"
        class="flex items-center justify-between rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-4 hover:border-[var(--ieee-blue)]"
      >
        <div>
          <p class="text-sm font-bold text-[var(--ink-primary)]">Portal de Contas</p>
          <p class="mt-0.5 text-xs text-[var(--ink-link)]">{{ config.accountHost }}</p>
        </div>
        <HubIcon name="external" size-class="h-4 w-4 text-[var(--ink-link)]" />
      </a>

      <RouterLink
        to="/documentos/primeiro-acesso"
        class="flex items-center justify-between rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-4 hover:border-[var(--ieee-blue)]"
      >
        <div>
          <p class="text-sm font-bold text-[var(--ink-primary)]">Guia de primeiro acesso</p>
          <p class="mt-0.5 text-xs text-[var(--ink-muted)]">Como solicitar liberação com a diretoria</p>
        </div>
        <HubIcon name="arrow-right" size-class="h-4 w-4 text-[var(--ink-link)]" />
      </RouterLink>
    </div>

    <section class="divide-y divide-[var(--border-subtle)] rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)]">
      <div v-for="item in faqs" :key="item.q" class="p-5">
        <h2 class="text-base font-bold text-[var(--ink-primary)]">{{ item.q }}</h2>
        <p class="mt-2 text-sm leading-relaxed text-[var(--ink-secondary)]">{{ item.a }}</p>
      </div>
    </section>
  </div>
</template>
