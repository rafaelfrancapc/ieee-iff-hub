<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { useHubStore } from '@/composables/useHubStore'
import IeeeWedge from '@/components/ui/IeeeWedge.vue'
import HubIcon from '@/components/ui/HubIcon.vue'

const { config, services } = useHubStore()
</script>

<template>
  <footer class="mt-16 bg-[#002855] text-white">
    <IeeeWedge variant="footer" />

    <div class="mx-auto max-w-7xl px-4 py-10 sm:px-6 lg:px-8">
      <div class="grid gap-8 md:grid-cols-3">
        <div>
          <img
            src="/assets/brand/ieee-master-white.svg"
            alt="IEEE"
            class="h-8 w-auto"
          />
          <p class="mt-4 text-sm font-semibold text-white">
            Ramo Estudantil IEEE IFF Campos Centro
          </p>
          <p class="mt-2 text-xs leading-relaxed text-white/75 max-w-sm">
            Área de membros e direcionamento aos serviços internos. Este portal não solicita nem armazena senhas de acesso.
          </p>
        </div>

        <div>
          <h2 class="text-xs font-bold uppercase tracking-wider text-[#8fd9f2]">
            Serviços
          </h2>
          <ul class="mt-3 space-y-2 text-sm">
            <li v-for="svc in services.filter((s) => s.configured)" :key="svc.slug">
              <a
                :href="svc.targetUrl"
                target="_blank"
                rel="noopener noreferrer"
                class="inline-flex items-center gap-1.5 text-white/85 hover:text-white transition-colors"
              >
                <span>{{ svc.title }}</span>
                <HubIcon name="external" size-class="h-3.5 w-3.5 text-[#7fd5f2]" />
              </a>
            </li>
          </ul>
        </div>

        <div>
          <h2 class="text-xs font-bold uppercase tracking-wider text-[#8fd9f2]">
            Documentação e suporte
          </h2>
          <ul class="mt-3 space-y-2 text-sm">
            <li>
              <RouterLink to="/documentos/primeiro-acesso" class="text-white/85 hover:text-white">
                Guia de primeiro acesso
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/documentos/conta" class="text-white/85 hover:text-white">
                Conta e recuperação de acesso
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/capitulos" class="text-white/85 hover:text-white">
                Diretorias dos capítulos
              </RouterLink>
            </li>
            <li>
              <RouterLink to="/ajuda" class="text-white/85 hover:text-white">
                Ajuda de acesso
              </RouterLink>
            </li>
            <li>
              <a
                :href="`mailto:${config.supportEmail || 'suporte@ieeeiffcampos.com.br'}`"
                class="text-[#7fd5f2] hover:text-white"
              >
                {{ config.supportEmail || 'suporte@ieeeiffcampos.com.br' }}
              </a>
            </li>
          </ul>
        </div>
      </div>

      <div class="mt-8 flex flex-col gap-2 border-t border-white/15 pt-6 text-xs text-white/70 sm:flex-row sm:items-center sm:justify-between">
        <span>Ramo Estudantil IEEE IFF Campos Centro</span>
        <span>hub.ieeeiffcampos.com.br</span>
      </div>
    </div>
  </footer>
</template>
