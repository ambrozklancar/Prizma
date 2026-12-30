<script setup lang="ts">
import { computed, onDeactivated, ref, watch } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import PageHeader from '../components/PageHeader.vue'
import PeriodPicker from '../components/PeriodPicker.vue'
import SpendingChart from '../components/SpendingChart.vue'
import TransactionList from '../components/TransactionList.vue'
import { byNewest, expenseCategoryTotals, expenseInCategory, spendingMonths, sumMoney } from '../finance'
import { euro, periodTitle, recordCount } from '../format'
import { t } from '../i18n'
import { inCategory, merchantOf, merchantTotals } from '../merchants'
import { categories, profile, range, requestedPeriod, selectedMonth, spendingCategory, transactions } from '../store/state'
import type { Transaction } from '../types'

const shortMerchants = 8
const shortRecords = 30

const merchant = ref('')
const allMerchants = ref(false)
const allRecords = ref(false)
const chartPanel = ref<HTMLElement | null>(null)

const expenses = computed(() => transactions.value.filter((item) => item.type === 'expense'))
const periodExpenses = computed(() => expenses.value.filter((item) => item.date.startsWith(requestedPeriod.value.key)))

const spent = (item: Transaction) => expenseInCategory(item, spendingCategory.value)
const isShown = (item: Transaction) => inCategory(item, spendingCategory.value) && (!merchant.value || merchantOf(item.note) === merchant.value)

const categoryTotals = computed(() => expenseCategoryTotals(periodExpenses.value, categories.value))
const periodTotal = computed(() => sumMoney(categoryTotals.value.map((item) => item.amount)))
const noteTotals = computed(() => merchantTotals(periodExpenses.value, spendingCategory.value))
const merchants = computed(() => noteTotals.value.filter((item) => item.name))
const elsewhere = computed(() => noteTotals.value.find((item) => !item.name))
const shownRecords = computed(() => periodExpenses.value.filter(isShown).sort(byNewest))
const shownTotal = computed(() => sumMoney(shownRecords.value.map(spent)))
const chart = computed(() => spendingMonths(expenses.value, (item) => isShown(item) ? spent(item) : 0, requestedPeriod.value.key))

const share = (amount: number) => periodTotal.value > 0 ? amount / periodTotal.value * 100 : 0
const shareText = (amount: number) => amount > 0 && share(amount) < 1 ? '< 1 %' : `${Math.round(share(amount))} %`

// The chart is the answer to every choice, so it comes back into view when the
// choice was made further down the page.
const showChart = () => {
  if ((chartPanel.value?.getBoundingClientRect().top ?? 0) < 0) chartPanel.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
const selectCategory = (name: string) => {
  spendingCategory.value = spendingCategory.value === name ? '' : name
  showChart()
}
const selectMerchant = (name: string) => {
  merchant.value = merchant.value === name ? '' : name
  showChart()
}
const selectMonth = (month: string) => {
  selectedMonth.value = month
  range.value = 'month'
}

watch(spendingCategory, () => { merchant.value = '' })
watch([spendingCategory, merchant, () => requestedPeriod.value.key], () => { allRecords.value = false })
onDeactivated(() => { merchant.value = ''; allMerchants.value = false; allRecords.value = false })
</script>

<template>
  <PageHeader title="Poraba">
    <PeriodPicker />
  </PageHeader>

  <section class="spending-layout">
    <article ref="chartPanel" class="panel trend-panel spending-chart-panel">
      <div class="panel-header">
        <div><span class="eyebrow">{{ periodTitle(requestedPeriod.key) }}</span><h2>{{ merchant || spendingCategory || t('Vsa poraba') }}</h2></div>
        <div v-if="spendingCategory || merchant" class="spending-filters">
          <button v-if="spendingCategory" type="button" title="Odstrani izbiro" @click="spendingCategory = ''">{{ spendingCategory }}<AppIcon name="close" :size="15" /></button>
          <button v-if="merchant" type="button" title="Odstrani izbiro" @click="merchant = ''">{{ merchant }}<AppIcon name="close" :size="15" /></button>
        </div>
      </div>
      <p class="spending-total"><strong>{{ euro(shownTotal) }}</strong><span v-if="chart.average !== undefined"><i /><span>Mesečno povprečje</span> <b>{{ euro(chart.average) }}</b></span></p>
      <div v-if="!expenses.length" class="chart-empty">Graf se prikaže, ko dodaš prvi odhodek.</div>
      <SpendingChart v-else :data="chart.months" :average="chart.average" :selected="requestedPeriod.key" :currency="profile.defaultCurrency" @select="selectMonth" />
    </article>

    <article class="panel categories-panel spending-categories">
      <div class="panel-header"><div><span class="eyebrow">{{ periodTitle(requestedPeriod.key) }}</span><h2>Kategorije</h2></div></div>
      <div v-if="categoryTotals.length" class="spending-list">
        <button type="button" :class="{ active: !spendingCategory }" :aria-pressed="!spendingCategory" @click="selectCategory('')">
          <span class="legend-name">Vse kategorije</span><strong>{{ euro(periodTotal) }}</strong>
        </button>
        <button v-for="item in categoryTotals" :key="item.name" type="button" :class="{ active: spendingCategory === item.name }" :aria-pressed="spendingCategory === item.name" @click="selectCategory(item.name)">
          <span class="legend-name"><i :style="{ background: item.color }" />{{ item.name }}</span><strong>{{ euro(item.amount) }}</strong>
          <span class="spending-share"><i :style="{ width: `${Math.max(0, Math.min(100, share(item.amount)))}%`, background: item.color }" /></span><small>{{ shareText(item.amount) }}</small>
        </button>
      </div>
      <div v-else class="chart-empty">V izbranem obdobju še ni odhodkov.</div>
    </article>

    <article class="panel recent-panel spending-merchants">
      <div class="panel-header"><div><span class="eyebrow">Prepoznano po imenu v opombi</span><h2>Trgovine in lokali</h2></div><span class="status-pill inactive">poskusno</span></div>
      <div v-if="merchants.length" class="spending-list">
        <button v-for="item in allMerchants ? merchants : merchants.slice(0, shortMerchants)" :key="item.name" type="button" :class="{ active: merchant === item.name }" :aria-pressed="merchant === item.name" @click="selectMerchant(item.name)">
          <span class="legend-name">{{ item.name }}</span><strong>{{ euro(item.amount) }}</strong>
          <small class="spending-count">{{ recordCount(item.count) }}</small>
          <small v-if="merchant === item.name && item.notes.length > 1" class="spending-notes"><span>Združene opombe:</span> {{ item.notes.join(', ') }}</small>
        </button>
        <p v-if="elsewhere"><span>Vse ostalo</span><strong>{{ euro(elsewhere.amount) }}</strong><small class="spending-count">{{ recordCount(elsewhere.count) }}</small></p>
      </div>
      <div v-else class="chart-empty">Tu ni zapisov z imenom trgovine ali lokala. Vpiši ga v opombo transakcije, npr. Lidl.</div>
      <button v-if="merchants.length > shortMerchants" class="text-button" type="button" @click="allMerchants = !allMerchants">{{ allMerchants ? 'Prikaži manj' : `${t('Prikaži vse')} (${merchants.length})` }}</button>
    </article>
  </section>

  <section class="panel recent-panel">
    <div class="panel-header"><div><span class="eyebrow">{{ recordCount(shownRecords.length) }}</span><h2>Transakcije</h2></div></div>
    <TransactionList :items="allRecords ? shownRecords : shownRecords.slice(0, shortRecords)" :spent="spent" />
    <button v-if="!allRecords && shownRecords.length > shortRecords" class="text-button spending-more" type="button" @click="allRecords = true">{{ t('Prikaži vse') }} ({{ shownRecords.length }})</button>
    <div v-if="!shownRecords.length" class="empty-state empty-state--compact"><span><AppIcon name="calendar" :size="28" /></span><h3>Za to izbiro ni odhodkov</h3><p>Izberi drug mesec v grafu ali odstrani izbiro.</p></div>
  </section>
</template>
