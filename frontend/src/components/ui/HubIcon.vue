<script setup lang="ts">
defineProps<{
  name: string
  sizeClass?: string
}>()
</script>

<template>
  <svg
    aria-hidden="true"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    :class="sizeClass || 'h-5 w-5'"
  >
    <!-- Cloud / Nextcloud -->
    <path v-if="name === 'cloud'" d="M17.5 19H9a5 5 0 1 1 .9-9.92A6 6 0 0 1 21 11.5a4 4 0 0 1-3.5 7.5Z" />
    <!-- Mail / Roundcube -->
    <template v-else-if="name === 'mail'">
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="m3 7 9 6 9-6" />
    </template>
    <!-- Account / LLDAP -->
    <template v-else-if="name === 'account'">
      <circle cx="12" cy="8" r="4" />
      <path d="M5 20a7 7 0 0 1 14 0" />
    </template>
    <!-- Monitoring / Grafana -->
    <template v-else-if="name === 'monitoring'">
      <path d="M3 3v18h18" />
      <path d="m7 15 4-4 3 3 5-6" />
    </template>
    <!-- Server / Proxmox -->
    <template v-else-if="name === 'server'">
      <rect x="3" y="4" width="18" height="6" rx="1.5" />
      <rect x="3" y="14" width="18" height="6" rx="1.5" />
      <path d="M7 7h.01M7 17h.01M11 7h6M11 17h6" />
    </template>
    <!-- Inventory -->
    <template v-else-if="name === 'inventory'">
      <path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z" />
      <path d="m3.3 7 8.7 5 8.7-5M12 22V12" />
    </template>
    <!-- Code / Repositories -->
    <template v-else-if="name === 'code'">
      <path d="m8 9-4 3 4 3M16 9l4 3-4 3M13.5 6l-3 12" />
    </template>
    <!-- Docs -->
    <template v-else-if="name === 'docs'">
      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8Z" />
      <path d="M14 2v6h6M8 13h8M8 17h6" />
    </template>
    <!-- Search -->
    <template v-else-if="name === 'search'">
      <circle cx="11" cy="11" r="7" />
      <path d="m20 20-3.5-3.5" />
    </template>
    <!-- External link -->
    <template v-else-if="name === 'external'">
      <path d="M14 4h6v6M10 14 20 4M20 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V5a1 1 0 0 1 1-1h5" />
    </template>
    <!-- Arrow right -->
    <path v-else-if="name === 'arrow-right'" d="M5 12h14m-5-5 5 5-5 5" />
    <!-- Chevron down -->
    <path v-else-if="name === 'chevron-down'" d="m6 9 6 6 6-6" />
    <!-- Copy -->
    <template v-else-if="name === 'copy'">
      <rect x="9" y="9" width="11" height="11" rx="2" />
      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
    </template>
    <!-- Check -->
    <path v-else-if="name === 'check'" d="m5 12 5 5L20 7" />
    <!-- Sun -->
    <template v-else-if="name === 'sun'">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2m0 16v2M4.93 4.93l1.41 1.41m11.32 11.32 1.41 1.41M2 12h2m16 0h2M4.93 19.07l1.41-1.41m11.32-11.32 1.41-1.41" />
    </template>
    <!-- Moon -->
    <path v-else-if="name === 'moon'" d="M20 14.5A8.5 8.5 0 0 1 9.5 4a8.5 8.5 0 1 0 10.5 10.5Z" />
    <!-- Monitor / System theme -->
    <template v-else-if="name === 'monitor'">
      <rect x="2" y="4" width="20" height="14" rx="2" />
      <path d="M8 21h8M12 18v3" />
    </template>
    <!-- Menu / Hamburger -->
    <path v-else-if="name === 'menu'" d="M4 7h16M4 12h16M4 17h16" />
    <!-- Close -->
    <path v-else-if="name === 'close'" d="M18 6 6 18M6 6l12 12" />
    <!-- Shield / Security -->
    <path v-else-if="name === 'shield'" d="M12 3 4 6v6c0 5 3.5 8.5 8 10 4.5-1.5 8-5 8-10V6l-8-3Z" />
    <!-- Help -->
    <template v-else-if="name === 'help'">
      <circle cx="12" cy="12" r="9" />
      <path d="M9.5 9a2.5 2.5 0 0 1 5 1c0 1.5-2.5 2-2.5 3.5M12 17h.01" />
    </template>
    <!-- Fallback -->
    <circle v-else cx="12" cy="12" r="4" />
  </svg>
</template>
