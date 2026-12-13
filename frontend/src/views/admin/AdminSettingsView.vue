<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/adminApi'
import { useHubStore } from '@/composables/useHubStore'

const { refresh } = useHubStore()

const loading = ref(true)
const saving = ref(false)
const error = ref('')
const feedback = ref('')

const form = ref({
  supportEmail: '',
  accountUrl: '',
  websiteUrl: '',
})

onMounted(async () => {
  try {
    const res = await adminApi.getSettings()
    form.value = res.settings
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao carregar configurações.'
  } finally {
    loading.value = false
  }
})

async function saveSettings() {
  saving.value = true
  error.value = ''
  feedback.value = ''
  try {
    await adminApi.updateSettings(form.value)
    feedback.value = 'Configurações salvas com sucesso.'
    await refresh()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Erro ao salvar configurações.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="max-w-2xl space-y-6">
    <div>
      <h2 class="text-lg font-bold text-[var(--ink-primary)]">Configurações Gerais</h2>
      <p class="text-xs text-[var(--ink-muted)]">
        Contatos e endereços institucionais exibidos no cabeçalho, menu Minha conta e rodapé.
      </p>
    </div>

    <div v-if="error" class="rounded-md border border-[var(--ieee-red)] bg-[#fdf2f4] px-4 py-2.5 text-xs font-medium text-[var(--ieee-red)]">
      {{ error }}
    </div>
    <div v-if="feedback" class="rounded-md border border-[#b6decb] bg-[#e6f4ee] px-4 py-2.5 text-xs font-medium text-[#005538]">
      {{ feedback }}
    </div>

    <form v-if="!loading" class="rounded-md border border-[var(--border-subtle)] bg-[var(--surface-panel)] p-6 space-y-4" @submit.prevent="saveSettings">
      <div>
        <label class="block text-xs font-semibold text-[var(--ink-primary)]">E-mail de suporte (rodapé)</label>
        <input
          v-model="form.supportEmail"
          type="email"
          placeholder="suporte@ieeeiffcampos.com.br"
          class="mt-1 h-10 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm"
        />
      </div>

      <div>
        <label class="block text-xs font-semibold text-[var(--ink-primary)]">Endereço do Portal de Contas</label>
        <input
          v-model="form.accountUrl"
          type="url"
          placeholder="https://sso.ieeeiffcampos.com.br"
          class="mt-1 h-10 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm"
        />
      </div>

      <div>
        <label class="block text-xs font-semibold text-[var(--ink-primary)]">Site institucional (opcional)</label>
        <input
          v-model="form.websiteUrl"
          type="url"
          placeholder="https://ieeeiffcampos.com.br"
          class="mt-1 h-10 w-full rounded-md border border-[var(--border-strong)] px-3 text-sm"
        />
      </div>

      <div class="pt-2 border-t border-[var(--border-subtle)] flex justify-end">
        <button
          type="submit"
          :disabled="saving"
          class="rounded-md bg-[var(--ieee-blue)] px-5 py-2 text-xs font-semibold text-white hover:bg-[var(--ieee-blue-hover)] disabled:opacity-60"
        >
          {{ saving ? 'Salvando...' : 'Salvar configurações' }}
        </button>
      </div>
    </form>
  </div>
</template>
