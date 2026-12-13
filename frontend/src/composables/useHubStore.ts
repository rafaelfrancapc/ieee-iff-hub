import { computed, ref } from 'vue'
import { hubApi } from '@/services/api'
import type { HubChapter, HubDocument, HubService, PublicConfig } from '@/types/hub'

const config = ref<PublicConfig>({
  accountUrl: 'https://sso.ieeeiffcampos.com.br',
  accountHost: 'sso.ieeeiffcampos.com.br',
  nextcloudUrl: 'https://nuvem.ieeeiffcampos.com.br',
  mailUrl: 'https://mail.ieeeiffcampos.com.br',
  adminUrl: 'https://admin.ieeeiffcampos.com.br',
  monitoringUrl: 'https://monitoramento.ieeeiffcampos.com.br',
})

const services = ref<HubService[]>([])
const documents = ref<HubDocument[]>([])
const chapters = ref<HubChapter[]>([])
const loaded = ref(false)
const loading = ref(false)
const error = ref('')

let bootstrapPromise: Promise<void> | null = null

export function useHubStore() {
  async function fetchBootstrap(force = false) {
    if (loaded.value && !force) return
    if (bootstrapPromise && !force) return bootstrapPromise

    loading.value = true
    error.value = ''
    bootstrapPromise = hubApi
      .bootstrap()
      .then((data) => {
        config.value = data.config
        services.value = data.services
        documents.value = data.documents
        chapters.value = data.chapters
        loaded.value = true
      })
      .catch(() => {
        error.value = 'Não foi possível carregar o catálogo do HUB.'
      })
      .finally(() => {
        loading.value = false
        bootstrapPromise = null
      })

    return bootstrapPromise
  }

  async function ensureLoaded() {
    return fetchBootstrap(false)
  }

  async function refresh() {
    return fetchBootstrap(true)
  }

  const memberServices = computed(() => services.value.filter((s) => s.group === 'membros'))
  const infraServices = computed(() => services.value.filter((s) => s.group === 'infraestrutura'))
  const moduleServices = computed(() => services.value.filter((s) => s.group === 'modulos'))

  return {
    config,
    services,
    memberServices,
    infraServices,
    moduleServices,
    documents,
    chapters,
    loaded,
    loading,
    error,
    ensureLoaded,
    refresh,
  }
}
