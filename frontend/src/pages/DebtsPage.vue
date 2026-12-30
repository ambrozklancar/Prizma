<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import PageHeader from '../components/PageHeader.vue'
import { debtBalances as balancesByPerson, parseAmount, todayLocal } from '../finance'
import { euro, formatDate } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { debts, isReadOnlyGuest, profile } from '../store/state'
import type { DebtEntry } from '../types'

const emptyForm = (person = '') => ({ person, amount: '', note: '', date: todayLocal() })
const debtForm = ref(emptyForm())
const debtPersonFilter = ref('')
const { busy, run } = useAction()

const debtBalances = computed(() => balancesByPerson(debts.value))
const filteredDebts = computed(() => debts.value.filter((item) => !debtPersonFilter.value || item.person === debtPersonFilter.value))
const selectedDebtBalance = computed(() => debtBalances.value.find((item) => item.person === debtPersonFilter.value)?.amount ?? 0)

const saveDebt = async () => {
  const person = debtForm.value.person.trim()
  const amount = parseAmount(debtForm.value.amount)
  if (!person) { showToast('Vnesi ime osebe.'); return }
  if (!Number.isFinite(amount)) { showToast('Znesek ni jasen. Tisočice zapiši brez pike, npr. 1000,00.'); return }
  if (amount === 0) { showToast('Vnesi znesek, različen od 0.'); return }
  await run('Dolga ni bilo mogoče shraniti.', async () => {
    const saved = await api.createDebt({ person, amount, note: debtForm.value.note.trim(), date: debtForm.value.date, currency: profile.value.defaultCurrency })
    debts.value.unshift(saved)
    debtPersonFilter.value = saved.person
    debtForm.value = emptyForm(saved.person)
    showToast('Zapis dolga je shranjen.')
  })
}

const removeDebt = async (item: DebtEntry) => {
  if (busy.value || !window.confirm(t(`Izbrišem zapis za ${item.person}?`))) return
  await run('Zapisa ni bilo mogoče izbrisati.', async () => {
    await api.deleteDebt(item.id)
    debts.value = debts.value.filter((entry) => entry.id !== item.id)
    showToast('Zapis dolga je izbrisan.')
  })
}

const settleDebt = async (person: string) => {
  if (busy.value || !window.confirm(t(`Označim vse dolgove z osebo ${person} kot poravnane? Zapisi bodo izbrisani.`))) return
  await run('Poravnave ni bilo mogoče shraniti.', async () => {
    await api.settleDebt(person)
    debts.value = debts.value.filter((item) => item.person !== person)
    debtPersonFilter.value = ''
    showToast('Dolg je poravnan.')
  })
}
</script>

<template>
  <PageHeader title="Dolgovi" subtitle="Ne vpliva na prihodke, odhodke in račune." />

  <section class="debts-layout">
    <article v-if="!isReadOnlyGuest" class="panel debt-form-panel">
      <div class="panel-header"><div><span class="eyebrow">Nov zapis</span><h2>Dodaj dolg</h2></div></div>
      <form class="debt-form" @submit.prevent="saveDebt">
        <label>Oseba<input v-model="debtForm.person" list="debt-people" required placeholder="npr. Tine" /></label>
        <datalist id="debt-people"><option v-for="item in debtBalances" :key="item.person" :value="item.person" /></datalist>
        <label>Znesek<input v-model="debtForm.amount" required inputmode="decimal" placeholder="1000 ali -1000" /></label>
        <label>Datum<input v-model="debtForm.date" required type="date" /></label>
        <label class="debt-note">Opomba <span>(neobvezno)</span><input v-model="debtForm.note" placeholder="Kaj je bilo posojeno?" /></label>
        <button class="primary-button" type="submit" :disabled="busy"><AppIcon name="plus" :size="18" />Dodaj zapis</button>
      </form>
      <p class="form-hint">Pozitiven znesek pomeni, da ti oseba dolguje. Negativen pomeni, da dolguješ ti njej.</p>
    </article>
    <article class="panel debt-balances-panel">
      <div class="panel-header"><div><span class="eyebrow">Stanje po osebah</span><h2>Kdo komu dolguje</h2></div></div>
      <div v-if="debtBalances.length" class="debt-balance-list"><button v-for="item in debtBalances" :key="item.person" class="debt-balance-row" :class="{ active: debtPersonFilter === item.person }" type="button" @click="debtPersonFilter = debtPersonFilter === item.person ? '' : item.person"><span><strong>{{ item.person }}</strong><small>{{ item.amount > 0 ? 'dolguje tebi' : item.amount < 0 ? 'dolguješ ti' : 'poravnano' }}</small></span><b :class="item.amount >= 0 ? 'positive' : 'negative'">{{ euro(Math.abs(item.amount)) }}</b></button></div>
      <div v-else class="empty-state compact"><span><AppIcon name="debts" :size="28" /></span><h3>Še ni dolgov</h3><p>Dodaj prvi zapis za osebo.</p></div>
    </article>
  </section>
  <section class="panel debt-history">
    <div class="panel-header"><div><span class="eyebrow">{{ debtPersonFilter || 'Vse osebe' }}</span><h2>Zgodovina</h2></div><button v-if="debtPersonFilter && !isReadOnlyGuest" class="secondary-button settle-button" type="button" :disabled="busy" @click="settleDebt(debtPersonFilter)"><AppIcon name="check" :size="17" /><span>Poravnaj dolg</span> ({{ euro(Math.abs(selectedDebtBalance)) }})</button></div>
    <div v-if="filteredDebts.length" class="table-scroll"><table class="debt-table"><thead><tr><th>Datum</th><th>Oseba</th><th>Opomba</th><th class="align-right">Znesek</th><th><span class="sr-only">Dejanja</span></th></tr></thead><tbody><tr v-for="item in filteredDebts" :key="item.id"><td>{{ formatDate(item.date) }}</td><td><strong>{{ item.person }}</strong></td><td>{{ item.note || '—' }}</td><td class="align-right amount" :class="item.amount >= 0 ? 'positive' : 'negative'">{{ item.amount >= 0 ? '+' : '−' }}{{ euro(Math.abs(item.amount), false, item.currency) }}</td><td><button v-if="!isReadOnlyGuest" class="icon-button debt-delete" type="button" aria-label="Izbriši zapis" @click="removeDebt(item)"><AppIcon name="trash" :size="17" /></button></td></tr></tbody></table></div>
    <div v-else class="empty-state"><span><AppIcon name="search" :size="28" /></span><h3>Še ni zapisov</h3><p>Dodaj prvi zapis za osebo.</p></div>
  </section>
</template>
