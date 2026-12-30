<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import PageHeader from '../components/PageHeader.vue'
import RecurringModal from '../components/RecurringModal.vue'
import { nextRecurringDate, recurringTotals } from '../finance'
import { euro, formatLongDate, transactionIcon } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { accounts, assets, categories, isReadOnlyGuest, profile, recurring } from '../store/state'
import type { RecurringTransaction } from '../types'

type RecurringInput = Omit<RecurringTransaction, 'id' | 'lastGeneratedMonth'> & { id?: number; lastGeneratedMonth?: string }

const modalOpen = ref(false)
const editing = ref<RecurringTransaction | null>(null)
const { busy, run } = useAction()
const totals = computed(() => recurringTotals(recurring.value))

const nextEntry = (item: RecurringTransaction) => {
  const next = nextRecurringDate(item)
  if (next === 'paused') return t('Ustavljeno')
  return next === 'finished' ? t('Zaključeno') : formatLongDate(next)
}
const openModal = (item: RecurringTransaction | null) => {
  editing.value = item
  modalOpen.value = true
}

// Reading the lists makes the backend write entries that are already due, so
// everything that depends on them is loaded again.
const refreshed = ['recurring', 'transactions', 'accounts', 'dashboard'] as const

const saveRecurring = (input: RecurringInput) => run('Tekočega zapisa ni bilo mogoče shraniti.', async () => {
  if (input.id) await api.updateRecurring(input as RecurringTransaction)
  else await api.createRecurring(input)
  modalOpen.value = false
  await refreshAfterSave(input.id ? 'Tekoči zapis je posodobljen.' : 'Tekoči zapis je dodan.', ...refreshed)
})

const removeRecurring = async (item: RecurringTransaction) => {
  if (busy.value || !window.confirm(t(`Izbrišem tekoči zapis »${item.name}«? Že ustvarjene transakcije ostanejo v zgodovini.`))) return
  await run('Zapisa ni bilo mogoče izbrisati.', async () => {
    await api.deleteRecurring(item.id)
    recurring.value = recurring.value.filter((entry) => entry.id !== item.id)
    await refreshAfterSave('Tekoči zapis je izbrisan.')
  })
}
</script>

<template>
  <PageHeader title="Tekoče naročnine" subtitle="Na izbrani dan se samodejno zapišejo med transakcije.">
    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" @click="openModal(null)"><AppIcon name="plus" :size="18" />Nov tekoči zapis</button>
  </PageHeader>

  <section class="recurring-summary">
    <article class="panel recurring-stat income"><span class="transaction-icon income"><AppIcon name="arrow-down" /></span><div><small>Mesečni prilivi</small><strong>{{ euro(totals.income) }}</strong></div></article>
    <article class="panel recurring-stat expense"><span class="transaction-icon expense"><AppIcon name="arrow-up" /></span><div><small>Mesečni odlivi</small><strong>{{ euro(totals.expenses) }}</strong></div></article>
    <article class="panel recurring-stat investment"><span class="transaction-icon investment"><AppIcon name="trend" /></span><div><small>Mesečne naložbe</small><strong>{{ euro(totals.investments) }}</strong></div></article>
    <article class="panel recurring-stat net"><span class="transaction-icon transfer"><AppIcon name="calendar" /></span><div><small>Prosti denarni tok</small><strong>{{ euro(totals.net, true) }}</strong></div></article>
  </section>
  <section class="panel recurring-panel">
    <div class="panel-header"><div><span class="eyebrow">Mesečni urnik</span><h2>Tekoči prilivi in odlivi</h2></div></div>
    <div v-if="!recurring.length" class="empty-state empty-state--compact"><span><AppIcon name="calendar" :size="28" /></span><h3>Ni tekočih zapisov</h3><p>Dodaj ponavljajoč prihodek, odhodek ali naložbo.</p><button v-if="!isReadOnlyGuest" class="secondary-button" type="button" @click="openModal(null)">Dodaj tekoči zapis</button></div>
    <div v-else class="recurring-list">
      <article v-for="item in recurring" :key="item.id" class="recurring-row" :class="{ 'recurring-row--inactive': !item.active }">
        <span class="transaction-icon" :class="item.type"><AppIcon :name="transactionIcon(item.type)" /></span>
        <div class="recurring-main"><strong>{{ item.name }}</strong><small>{{ item.type === 'investment' ? `${item.asset} · ${item.fromAccount} → ${item.toAccount}` : `${item.category} · ${item.account}` }}</small></div>
        <div class="recurring-date"><small>Vsak mesec</small><strong>{{ item.dayOfMonth }}. dan</strong></div>
        <div class="recurring-date"><small>Naslednji zapis</small><strong>{{ nextEntry(item) }}</strong></div>
        <strong class="recurring-amount" :class="item.type">{{ item.type === 'income' ? '+' : '-' }}{{ euro(item.amount) }}</strong>
        <span v-if="isReadOnlyGuest" class="status-pill" :class="{ inactive: !item.active }">{{ item.active ? 'Aktivno' : 'Ustavljeno' }}</span>
        <button v-else class="status-pill status-toggle" :class="{ inactive: !item.active }" type="button" :disabled="busy" @click="saveRecurring({ ...item, active: !item.active })">{{ item.active ? 'Aktivno' : 'Ustavljeno' }}</button>
        <div v-if="!isReadOnlyGuest" class="row-actions"><button type="button" aria-label="Uredi" @click="openModal(item)"><AppIcon name="edit" :size="17" /></button><button type="button" aria-label="Izbriši" @click="removeRecurring(item)"><AppIcon name="trash" :size="17" /></button></div>
      </article>
    </div>
  </section>

  <RecurringModal :open="modalOpen" :item="editing" :currency="profile.defaultCurrency" :accounts="accounts" :categories="categories" :assets="assets" @close="modalOpen = false" @save="saveRecurring" />
</template>
