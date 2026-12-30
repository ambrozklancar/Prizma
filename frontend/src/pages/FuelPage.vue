<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import FuelPriceChart from '../components/FuelPriceChart.vue'
import PageHeader from '../components/PageHeader.vue'
import StatCard from '../components/StatCard.vue'
import { byNewest, currentMonth, fuelExpense, fuelKind, fuelPriceOn, parseDecimal, sumMoney, todayLocal } from '../finance'
import { decimal, euro, formatDate, priceCount, recognizedCount, refuellingCount } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { fuelPrices, isReadOnlyGuest, transactions } from '../store/state'
import type { FuelPrice, Transaction } from '../types'

const emptyForm = () => ({ date: todayLocal(), petrol95: '', diesel: '' })
const fuelForm = ref(emptyForm())
const fuelFilterMode = ref<'all' | 'month' | 'range'>('all')
const fuelMonth = ref(currentMonth())
const fuelFrom = ref('')
const fuelTo = ref('')
const { busy, run } = useAction()

const matchesFuelPeriod = (date: string) => {
  if (fuelFilterMode.value === 'month') return date.startsWith(fuelMonth.value)
  if (fuelFilterMode.value === 'range') return (!fuelFrom.value || date >= fuelFrom.value) && (!fuelTo.value || date <= fuelTo.value)
  return true
}
const sortedFuelPrices = computed(() => [...fuelPrices.value].sort((a, b) => b.date.localeCompare(a.date)))
const filteredFuelPrices = computed(() => sortedFuelPrices.value.filter((item) => matchesFuelPeriod(item.date)))
const tankings = computed(() => transactions.value
  .filter((item) => matchesFuelPeriod(item.date))
  .map((item) => ({ item, paid: fuelExpense(item) }))
  .filter((entry): entry is { item: Transaction; paid: number } => entry.paid !== undefined)
  .sort((a, b) => byNewest(a.item, b.item)))
const spent = computed(() => sumMoney(tankings.value.map((entry) => entry.paid)))
const officialFuelPriceCount = computed(() => fuelPrices.value.filter((item) => item.source === 'gov.si').length)

const latestPrice = (kind: 'petrol95' | 'diesel') => {
  const latest = sortedFuelPrices.value.find((item) => item.date <= todayLocal() && item[kind] > 0)
  return latest
    ? { value: `${decimal(latest[kind], 3)} €/l`, detail: `${t('velja od')} ${formatDate(latest.date)}` }
    : { value: '—', detail: 'Dodaj prvo ceno' }
}
const latestPetrol = computed(() => latestPrice('petrol95'))
const latestDiesel = computed(() => latestPrice('diesel'))
const referencePrice = (item: Transaction) => {
  const price = fuelPriceOn(sortedFuelPrices.value, item.date, fuelKind(item))
  return price === undefined ? '—' : `${decimal(price, 3)} €/l`
}

const saveFuelPrice = async () => {
  // An empty field means that this price is not known.
  const price = (value: string) => value.trim() ? parseDecimal(value) : 0
  const petrol95 = price(fuelForm.value.petrol95)
  const diesel = price(fuelForm.value.diesel)
  if (!(petrol95 >= 0 && diesel >= 0)) { showToast('Cena ni veljavna. Vnesi jo npr. kot 1,439.'); return }
  if (!petrol95 && !diesel) { showToast('Vnesi vsaj eno veljavno ceno.'); return }
  await run('Cene ni bilo mogoče shraniti.', async () => {
    await api.createFuelPrice({ date: fuelForm.value.date, petrol95, diesel, source: 'manual' })
    fuelForm.value = emptyForm()
    // The backend merges the user's overrides with the shared GOV.SI feed.
    await refreshAfterSave('Tvoja cena goriva je shranjena.', 'fuelPrices')
  })
}

const removeFuelPrice = async (item: FuelPrice) => {
  if (busy.value || !window.confirm(t(`Izbrišem tvojo ročno ceno za ${formatDate(item.date)}?`))) return
  await run('Cene ni bilo mogoče izbrisati.', async () => {
    await api.deleteFuelPrice(item.id)
    await refreshAfterSave('Tvoja cena goriva je izbrisana.', 'fuelPrices')
  })
}
</script>

<template>
  <PageHeader title="Gorivo" />

  <section class="panel fuel-filters">
    <div class="segmented fuel-filter-mode">
      <button type="button" :class="{ active: fuelFilterMode === 'all' }" @click="fuelFilterMode = 'all'">Vse</button>
      <button type="button" :class="{ active: fuelFilterMode === 'month' }" @click="fuelFilterMode = 'month'">Mesec</button>
      <button type="button" :class="{ active: fuelFilterMode === 'range' }" @click="fuelFilterMode = 'range'">Obdobje</button>
    </div>
    <label v-if="fuelFilterMode === 'month'" class="fuel-date-filter"><span>Mesec</span><input v-model="fuelMonth" type="month" /></label>
    <template v-else-if="fuelFilterMode === 'range'">
      <label class="fuel-date-filter"><span>Od</span><input v-model="fuelFrom" type="date" /></label>
      <label class="fuel-date-filter"><span>Do</span><input v-model="fuelTo" type="date" /></label>
    </template>
    <span class="fuel-filter-result">{{ priceCount(filteredFuelPrices.length) }} · {{ refuellingCount(tankings.length) }}</span>
  </section>
  <section class="summary-grid fuel-summary">
    <StatCard label="NMB 95" :value="latestPetrol.value" :detail="latestPetrol.detail" tone="orange" icon="fuel" />
    <StatCard label="Dizel" :value="latestDiesel.value" :detail="latestDiesel.detail" tone="blue" icon="fuel" />
    <StatCard label="Tvoja tankanja" :value="euro(spent)" :detail="recognizedCount(tankings.length)" tone="violet" icon="transactions" />
    <StatCard label="Uradne cene" :value="String(officialFuelPriceCount)" detail="samodejna osvežitev z GOV.SI" tone="green" icon="calendar" />
  </section>
  <section class="panel fuel-chart-panel">
    <div class="panel-header"><div><span class="eyebrow">Gibanje cen</span><h2>NMB 95 in dizel</h2></div><div class="chart-key"><span><i class="orange-dot" />NMB 95</span><span><i class="blue-dot" />Dizel</span></div></div>
    <FuelPriceChart :data="filteredFuelPrices" />
  </section>
  <section class="dashboard-grid fuel-layout">
    <article v-if="!isReadOnlyGuest" class="panel fuel-form-panel"><div class="panel-header"><div><span class="eyebrow">Ročni zajem</span><h2>Dodaj referenčno ceno</h2></div></div>
      <form class="fuel-form" @submit.prevent="saveFuelPrice"><label>Datum<input v-model="fuelForm.date" type="date" required /></label><label>NMB 95 · €/l<input v-model="fuelForm.petrol95" inputmode="decimal" placeholder="1,439" /></label><label>Dizel · €/l<input v-model="fuelForm.diesel" inputmode="decimal" placeholder="1,499" /></label><button class="primary-button" type="submit" :disabled="busy">Shrani ceno</button></form>
      <p class="form-hint">Za izbrani datum zamenja uradno ceno. Vidna je samo tebi.</p>
    </article>
    <article class="panel fuel-history"><div class="panel-header"><div><span class="eyebrow">Zgodovina</span><h2>Referenčne cene</h2></div><span class="panel-note">€/l</span></div>
      <div v-if="filteredFuelPrices.length" class="fuel-price-list"><div v-for="item in filteredFuelPrices" :key="item.id"><strong><span>{{ formatDate(item.date) }} <small>{{ item.source === 'manual' ? 'Tvoja cena' : 'GOV.SI' }}</small></span><button v-if="item.source === 'manual' && !isReadOnlyGuest" class="icon-button fuel-delete" type="button" aria-label="Izbriši mojo ceno" @click="removeFuelPrice(item)"><AppIcon name="trash" :size="16" /></button></strong><span>NMB 95 <b>{{ item.petrol95 ? `${decimal(item.petrol95, 3)} €` : '—' }}</b></span><span>Dizel <b>{{ item.diesel ? `${decimal(item.diesel, 3)} €` : '—' }}</b></span></div></div>
      <div v-else class="empty-state empty-state--compact"><span><AppIcon name="fuel" :size="28" /></span><h3>Še ni cen</h3><p>Dodaj prvo ceno, da začneš graditi zgodovino.</p></div>
    </article>
  </section>
  <section class="panel table-panel fuel-tankings"><div class="panel-header"><div><span class="eyebrow">Poraba</span><h2>Tvoja tankanja</h2></div></div>
    <div class="table-scroll"><table><thead><tr><th>Datum</th><th>Zapis</th><th>Račun</th><th>Referenčna cena na datum</th><th class="align-right">Plačano</th></tr></thead><tbody><tr v-for="{ item, paid } in tankings" :key="item.id"><td>{{ formatDate(item.date) }}</td><td><strong>{{ item.note || item.category }}</strong></td><td>{{ item.account }}</td><td>{{ referencePrice(item) }}</td><td class="align-right amount expense">-{{ euro(paid, false, item.currency) }}</td></tr></tbody></table></div>
    <div v-if="!tankings.length" class="empty-state"><span><AppIcon name="fuel" :size="28" /></span><h3>Tankanj še ne prepoznamo</h3><p>V opombo ali kategorijo transakcije napiši npr. »Gorivo Petrol«, »Bencin« ali »Dizel«.</p></div>
  </section>
</template>
