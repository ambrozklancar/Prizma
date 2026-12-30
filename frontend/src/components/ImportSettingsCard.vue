<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { accounts, importSettings } from '../store/state'

const draft = ref({ ...importSettings.value })
watch(importSettings, (value) => { draft.value = { ...value } })

const moneyAccounts = computed(() => accounts.value.filter((item) => item.active && item.type !== 'investment'))

const { busy, run } = useAction()
const save = () => run('Nastavitev uvoza ni bilo mogoče shraniti.', async () => {
  importSettings.value = await api.updateImportSettings(draft.value)
  showToast('Nastavitve uvoza so shranjene.')
})
</script>

<template>
  <article id="import-settings" class="panel profile-form">
    <div class="panel-header"><div><span class="eyebrow">Račun in izvirniki</span><h2>Uvoz iz banke</h2></div></div>
    <form class="transaction-form" @submit.prevent="save">
      <fieldset>
        <legend>OTP</legend>
        <label><span>Račun izpiska</span><select v-model="draft.statementAccountId"><option :value="0">Ni izbran</option><option v-for="account in moneyAccounts" :key="account.id" :value="account.id">{{ account.name }}</option></select></label>
      </fieldset>
      <fieldset>
        <legend>Izvirni dokumenti</legend>
        <label><span>Kam se shranijo</span><select v-model="draft.storage"><option value="server">Arhiv na strežniku (NAS)</option><option value="none">Ne shranjuj</option></select></label>
      </fieldset>
      <button class="primary-button" type="submit" :disabled="busy">Shrani nastavitve</button>
    </form>
  </article>
</template>

<style scoped>
fieldset { display: grid; min-width: 0; gap: 14px; margin: 0; padding: 0 0 20px; border: 0; border-bottom: 1px solid var(--line); }
legend { padding: 0 0 12px; font-size: 15px; font-weight: 700; }
</style>
