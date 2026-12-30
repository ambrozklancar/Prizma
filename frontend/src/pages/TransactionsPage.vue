<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import BankImportModal from '../components/BankImportModal.vue'
import DonutChart from '../components/DonutChart.vue'
import ExportTransactionsModal from '../components/ExportTransactionsModal.vue'
import ImportTransactionsModal from '../components/ImportTransactionsModal.vue'
import PageHeader from '../components/PageHeader.vue'
import StatCard from '../components/StatCard.vue'
import TrendChart from '../components/TrendChart.vue'
import { downloadCSV, transactionsCSV } from '../csvExport'
import { actualExpense, byNewest, currentYear, expenseCategoryTotals, filterTransactions, transactionTotals, transactionTrend, transactionYears, todayLocal } from '../finance'
import { euro, formatDate, importSummary, investmentSourceLabels, monthOptions, recordCount, shortMonths, transactionPrefix, transactionRoute, typeLabels } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { accounts, categories, isReadOnlyGuest, page, profile, transactions } from '../store/state'
import { openEdit, openNew, removeTransaction } from '../store/transactions'
import type { Transaction, TransactionImportResult, TransactionType } from '../types'

const search = ref('')
const transactionYear = ref(currentYear())
const transactionMonth = ref('')
const categoryFilter = ref('')
const typeFilter = ref<'' | TransactionType>('')
const accountFilter = ref('')

const years = computed(() => transactionYears(transactions.value, transactionYear.value))
const filteredTransactions = computed(() => filterTransactions(transactions.value, {
  year: transactionYear.value, month: transactionMonth.value, category: categoryFilter.value,
  type: typeFilter.value, account: accountFilter.value, search: search.value,
}))
const filteredTotals = computed(() => transactionTotals(filteredTransactions.value, categoryFilter.value))
const filteredTrend = computed(() => transactionTrend(
  filteredTransactions.value,
  transactionMonth.value
    ? Array.from({ length: 5 }, (_, index) => ({ key: `week-${index + 1}`, label: t(`${index + 1}. teden`) }))
    : shortMonths.value.map((label, index) => ({ key: `${transactionYear.value}-${String(index + 1).padStart(2, '0')}`, label })),
  !!transactionMonth.value,
  categoryFilter.value,
))
const filteredExpenseCategories = computed(() => expenseCategoryTotals(filteredTransactions.value, categories.value, categoryFilter.value))
const activeCategories = computed(() => categories.value.filter((item) => item.active))

const rowDetail = (item: Transaction) => {
  if (item.type === 'investment') return `${item.asset ?? ''} · ${investmentSourceLabels.value[item.investmentSource ?? 'manual']}`
  const category = item.categorySplits?.length
    ? item.categorySplits.map((part) => `${part.category} ${euro(part.amount, false, item.currency)}`).join(' · ')
    : item.category
  return item.sharedExpense ? `${category} · ${t('deljeno, tvoj delež')} ${euro(actualExpense(item), false, item.currency)}` : category
}

const exportOpen = ref(false)
const exportTransactions = (scope: 'shown' | 'all') => {
  const items = scope === 'shown' ? filteredTransactions.value : [...transactions.value].sort(byNewest)
  downloadCSV(`prizma-${scope === 'shown' ? 'izbor' : 'transakcije'}-${todayLocal()}.csv`, transactionsCSV(items))
  exportOpen.value = false
  showToast('Izvoz je pripravljen.')
}

const importOpen = ref(false)
const bankImportOpen = ref(false)
const bankResult = ref<TransactionImportResult | null>(null)
const { busy: importBusy, run } = useAction()

const openBankImport = () => { bankResult.value = null; bankImportOpen.value = true }

const importTransactionFile = (rows: Omit<Transaction, 'id'>[]) => run('Uvoz ni uspel.', async () => {
  const result = await api.importTransactions(rows)
  importOpen.value = false
  const issue = result.issues?.[0]?.message
  await refreshAfterSave(issue ? `${importSummary(result)} — ${t(issue)}` : importSummary(result), 'transactions', 'assets', 'accounts', 'dashboard')
})

const uploadBankFile = (file: File) => run('Uvoz ni uspel.', async () => {
  const result = await api.importOTPPDF(file)
  // Skipped rows have to be entered by hand, so they stay on screen.
  if (result.issues?.length) bankResult.value = result
  else bankImportOpen.value = false
  await refreshAfterSave(importSummary(result), 'transactions', 'assets', 'accounts', 'dashboard')
})

const openImportSettings = async () => {
  bankImportOpen.value = false
  page.value = 'profile'
  await nextTick()
  document.getElementById('import-settings')?.scrollIntoView({ block: 'start' })
}
</script>

<template>
  <PageHeader title="Transakcije">
    <template v-if="!isReadOnlyGuest">
      <button v-if="profile.isAdmin" class="secondary-button" type="button" @click="openBankImport"><AppIcon name="upload" :size="18" />Uvozi banko</button>
      <button class="secondary-button" type="button" @click="importOpen = true"><AppIcon name="upload" :size="18" />Uvozi CSV</button>
      <button class="primary-button" type="button" @click="openNew()"><AppIcon name="plus" :size="18" />Nova transakcija</button>
    </template>
  </PageHeader>

  <section class="panel filters-panel">
    <label class="search-box"><AppIcon name="search" :size="18" /><input v-model="search" type="search" placeholder="Išči po opombi, kategoriji ali računu" /></label>
    <select v-model="transactionYear" aria-label="Leto transakcij"><option v-for="year in years" :key="year" :value="year">{{ year }}</option></select>
    <select v-model="transactionMonth" aria-label="Mesec transakcij"><option value="">Vsi meseci</option><option v-for="month in monthOptions" :key="month.value" :value="month.value">{{ month.label }}</option></select>
    <select v-model="categoryFilter" aria-label="Kategorija"><option value="">Vse kategorije</option><option v-for="category in activeCategories" :key="category.id" :value="category.name">{{ category.name }}</option></select>
    <select v-model="typeFilter" aria-label="Vrsta transakcije"><option value="">Vse vrste</option><option value="income">Prihodki</option><option value="expense">Odhodki</option><option value="investment">Naložbe</option><option value="transfer">Prenosi</option></select>
    <select v-model="accountFilter" aria-label="Račun"><option value="">Vsi računi</option><option v-for="account in accounts" :key="account.id">{{ account.name }}</option></select>
    <span class="result-count">{{ recordCount(filteredTransactions.length) }}</span>
    <button class="text-button export-button" type="button" :disabled="!transactions.length" @click="exportOpen = true"><AppIcon name="download" :size="17" />Izvozi</button>
  </section>
  <section class="summary-grid transaction-summary">
    <StatCard label="Prihodki" :value="euro(filteredTotals.income)" :detail="recordCount(filteredTotals.incomeCount)" tone="green" icon="arrow-down" />
    <StatCard label="Odhodki" :value="euro(filteredTotals.expenses)" :detail="recordCount(filteredTotals.expenseCount)" tone="orange" icon="arrow-up" />
    <StatCard label="Naložbe" :value="euro(filteredTotals.investments)" detail="ločeno od porabe" tone="blue" icon="trend" />
    <StatCard label="Prihodki − odhodki" :value="euro(filteredTotals.net, true)" detail="prenosi niso vključeni" tone="violet" icon="wallet" />
  </section>
  <section class="panel table-panel transactions-table">
    <div class="table-scroll"><table><thead><tr><th>Datum</th><th>Transakcija</th><th>Vrsta</th><th>Račun / pot</th><th class="align-right">Znesek</th><th><span class="sr-only">Dejanja</span></th></tr></thead><tbody>
      <tr v-for="item in filteredTransactions" :key="item.id"><td>{{ formatDate(item.date) }}</td><td><div class="table-transaction"><span class="category-dot" :style="{ background: categories.find((c) => c.name === item.category)?.color ?? '#94a3b8' }" /><span><strong>{{ item.note || item.category }}</strong><small>{{ rowDetail(item) }}</small></span></div></td><td><span class="type-badge" :class="item.type">{{ typeLabels[item.type] }}</span></td><td><span class="account-route">{{ transactionRoute(item) }}</span></td><td class="align-right amount" :class="[item.type, { positive: item.investmentSource === 'saveback' }]">{{ transactionPrefix(item) }}{{ euro(item.amount, false, item.currency) }}</td><td><div v-if="!isReadOnlyGuest" class="row-actions"><button type="button" aria-label="Uredi" @click="openEdit(item)"><AppIcon name="edit" :size="17" /></button><button type="button" aria-label="Izbriši" @click="removeTransaction(item)"><AppIcon name="trash" :size="17" /></button></div></td></tr>
    </tbody></table></div>
    <div v-if="!filteredTransactions.length" class="empty-state"><span><AppIcon name="search" :size="28" /></span><h3>{{ transactions.length ? 'Za izbrane filtre ni zapisov' : 'Še ni transakcij' }}</h3><p>{{ transactions.length ? 'Izberi drugo leto, mesec ali spremeni ostale filtre.' : 'Dodaj prvi zapis in začni spremljati svoje finance.' }}</p><button v-if="!transactions.length && !isReadOnlyGuest" class="secondary-button" type="button" @click="openNew()">Dodaj prvo transakcijo</button></div>
  </section>
  <section class="dashboard-grid transaction-insights">
    <article class="panel trend-panel">
      <div class="panel-header"><div><span class="eyebrow">{{ transactionMonth ? 'Po tednih' : 'Po mesecih' }}</span><h2>Prihodki in odhodki</h2></div><div class="chart-key"><span><i class="green-dot" />Prihodki</span><span><i class="orange-dot" />Odhodki</span></div></div>
      <TrendChart :data="filteredTrend" :currency="profile.defaultCurrency" />
    </article>
    <article class="panel categories-panel">
      <div class="panel-header"><div><span class="eyebrow">Izbrano obdobje</span><h2>Poraba po kategorijah</h2></div></div>
      <DonutChart :data="filteredExpenseCategories" :currency="profile.defaultCurrency" />
    </article>
  </section>

  <ExportTransactionsModal :open="exportOpen" :shown="filteredTransactions.length" :all="transactions.length" @close="exportOpen = false" @export="exportTransactions" />
  <ImportTransactionsModal :open="importOpen" :busy="importBusy" :existing-transactions="transactions" :accounts="accounts" :categories="categories" :currency="profile.defaultCurrency" @close="importOpen = false" @import="importTransactionFile" />
  <BankImportModal v-if="profile.isAdmin" :open="bankImportOpen" :busy="importBusy" :result="bankResult" @close="bankImportOpen = false" @settings="openImportSettings" @upload="uploadBankFile" />
</template>
