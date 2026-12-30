<script setup lang="ts">
import { computed, ref } from 'vue'
import AccountModal from '../components/AccountModal.vue'
import AccountReconcileModal from '../components/AccountReconcileModal.vue'
import AppIcon from '../components/AppIcon.vue'
import PageHeader from '../components/PageHeader.vue'
import { sumMoney } from '../finance'
import { accountTypeLabels, euro, formatDate } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { accounts, isReadOnlyGuest, profile } from '../store/state'
import type { Account } from '../types'

const accountModalOpen = ref(false)
const reconcileOpen = ref(false)
const reconcilingAccount = ref<Account | null>(null)
const { busy, run } = useAction()
const fundedAccounts = computed(() => accounts.value.filter((item) => item.balance > 0).sort((a, b) => b.balance - a.balance))
const total = computed(() => sumMoney(accounts.value.map((item) => item.balance)))

const openReconciliation = (account: Account) => {
  reconcilingAccount.value = account
  reconcileOpen.value = true
}

const saveAccount = async (input: Pick<Account, 'name' | 'type' | 'openingBalance'>) => {
  if (accounts.value.some((item) => item.name.toLowerCase() === input.name.toLowerCase())) { showToast('Račun s tem imenom že obstaja.'); return }
  await run('Računa ni bilo mogoče dodati.', async () => {
    accounts.value = [...accounts.value, await api.createAccount(input)].sort((a, b) => a.order - b.order)
    accountModalOpen.value = false
    await refreshAfterSave('Račun je dodan.', 'dashboard', 'importSettings')
  })
}

const removeAccount = async (account: Account) => {
  if (busy.value || !window.confirm(t(`Odstranim račun »${account.name}«? To je možno le, če še nima transakcij ali tekočih zapisov.`))) return
  await run('Računa ni bilo mogoče odstraniti.', async () => {
    await api.deleteAccount(account.id)
    accounts.value = accounts.value.filter((item) => item.id !== account.id)
    await refreshAfterSave('Račun je odstranjen.', 'dashboard', 'importSettings')
  })
}

const saveReconciliation = ({ account, balance, date }: { account: Account; balance: number; date: string }) => run('Stanja ni bilo mogoče uskladiti.', async () => {
  const updated = await api.reconcileAccount(account.id, balance, date)
  accounts.value = accounts.value.map((item) => item.id === updated.id ? updated : item)
  reconcileOpen.value = false
  await refreshAfterSave('Stanje računa je usklajeno.', 'dashboard')
})
</script>

<template>
  <PageHeader title="Računi">
    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" @click="accountModalOpen = true"><AppIcon name="plus" :size="18" />Dodaj račun</button>
  </PageHeader>

  <section class="hero hero--accounts">
    <div class="hero__main"><span class="hero__label">Vsa sredstva</span><strong class="hero__value">{{ euro(total) }}</strong><p class="hero__note">Skupaj na {{ accounts.length }} aktivnih računih</p></div>
    <div class="hero__shares" aria-hidden="true"><span v-for="account in fundedAccounts" :key="account.id" :style="{ flexGrow: account.balance }"><i /><small>{{ account.name }}</small></span></div>
  </section>
  <section class="accounts-grid">
    <article v-for="account in accounts" :key="account.id" class="account-card">
      <div class="account-card__top"><span class="account-logo" :class="account.type"><AppIcon :name="account.type === 'investment' ? 'trend' : account.type === 'cash' ? 'wallet' : 'accounts'" /></span><span class="status-pill">Aktiven</span></div>
      <small>{{ accountTypeLabels[account.type] }}</small><h2>{{ account.name }}</h2><strong>{{ euro(account.balance, false, account.currency) }}</strong>
      <div class="tracking-info"><AppIcon name="calendar" :size="16" /><span><small>Spremljanje od</small><b>{{ formatDate(account.trackingFrom) }}</b></span></div>
      <div class="account-card__footer"><span><span>Začetno</span> {{ euro(account.openingBalance, false, account.currency) }}</span><div v-if="!isReadOnlyGuest" class="account-card__actions"><button class="text-button" type="button" @click="openReconciliation(account)">Uskladi stanje</button><button class="text-button danger-text" type="button" @click="removeAccount(account)">Odstrani</button></div></div>
    </article>
  </section>

  <AccountModal :open="accountModalOpen" :currency="profile.defaultCurrency" @close="accountModalOpen = false" @save="saveAccount" />
  <AccountReconcileModal :open="reconcileOpen" :account="reconcilingAccount" :currency="profile.defaultCurrency" @close="reconcileOpen = false" @save="saveReconciliation" />
</template>
