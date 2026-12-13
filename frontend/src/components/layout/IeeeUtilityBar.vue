<script setup lang="ts">
import { useHubStore } from '@/composables/useHubStore'
import IeeeWedge from '@/components/ui/IeeeWedge.vue'
import HubIcon from '@/components/ui/HubIcon.vue'

const { config } = useHubStore()
</script>

<template>
  <div class="relative bg-[#002855] text-white border-b border-[#003b73]">
    <div class="mx-auto flex h-11 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8 text-xs">
      <div class="flex items-center gap-3 min-w-0">
        <a href="https://www.ieee.org" target="_blank" rel="noopener noreferrer" class="shrink-0 py-1">
          <img
            src="/assets/brand/ieee-master-white.svg"
            alt="IEEE"
            class="h-[22px] w-auto"
          />
        </a>
        <span class="hidden sm:inline text-white/35" aria-hidden="true">|</span>
        <span class="hidden sm:inline truncate text-white/90 font-medium">
          Ramo Estudantil IFF Campos Centro
        </span>
      </div>

      <div v-if="config.websiteUrl" class="flex items-center gap-4 shrink-0">
        <a
          :href="config.websiteUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex items-center gap-1 text-white/85 hover:text-white transition-colors"
        >
          <span>Site institucional</span>
          <HubIcon name="external" size-class="h-3 w-3" />
        </a>
      </div>
    </div>

    <div class="pointer-events-none absolute inset-y-0 right-0 hidden lg:block">
      <IeeeWedge variant="bar" />
    </div>
  </div>
</template>
