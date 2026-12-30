<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import DonutChart from '../components/DonutChart.vue'
import NetWorthChart from '../components/NetWorthChart.vue'
import PageHeader from '../components/PageHeader.vue'
import PeriodPicker from '../components/PeriodPicker.vue'
import StatCard from '../components/StatCard.vue'
import TransactionList from '../components/TransactionList.vue'
import TrendChart from '../components/TrendChart.vue'
import { byNewest, netWorthHistory, spendingComparison } from '../finance'
import { decimal, euro, periodTitle } from '../format'
import { t } from '../i18n'
import { changePeriod } from '../store/data'
import { accounts, dashboard, dashboardFailed, dashboardPeriod, isReadOnlyGuest, page, profile, spendingCategory, transactions } from '../store/state'
import { openNew } from '../store/transactions'

// Titles name the period of the shown numbers, not the one still loading.
const shownPeriod = computed(() => periodTitle(dashboardPeriod.value.key))
const latestTransactions = computed(() => transactions.value.filter((item) => item.date.startsWith(dashboardPeriod.value.key)).sort(byNewest).slice(0, 6))
const comparison = computed(() => spendingComparison(transactions.value, dashboardPeriod.value.key))
const netWorth = computed(() => netWorthHistory(accounts.value, transactions.value))

const showSpending = (category: string) => {
  spendingCategory.value = category
  page.value = 'spending'
}
</script>

<template>
  <PageHeader title="Pregled">
    <PeriodPicker />

    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" @click="openNew()"><AppIcon name="plus" :size="18" />Nova transakcija</button>
  </PageHeader>

  <div v-if="dashboardFailed" class="notice" role="alert">
    <AppIcon name="warning" :size="18" />
    <p><span>Številk ni bilo mogoče osvežiti. Prikazano obdobje:</span> <strong>{{ shownPeriod }}</strong></p>
    <button class="text-button" type="button" @click="changePeriod">Poskusi znova</button>
  </div>

  <h2 class="sr-only">Stanje računov</h2>
  <section class="hero">
    <div class="hero__main"><span class="hero__label">Skupno premoženje</span><strong class="hero__value">{{ euro(dashboard.netWorth) }}</strong><p class="hero__note">{{ shownPeriod }}</p></div>
    <div class="hero__facts hero__facts--three">
      <span><i><AppIcon name="wallet" :size="17" /></i><small>Gotovina</small><strong>{{ euro(dashboard.cashBalance) }}</strong></span>
      <span><i><AppIcon name="accounts" :size="17" /></i><small>Bančni računi</small><strong>{{ euro(dashboard.bankBalance) }}</strong></span>
      <span><i><AppIcon name="trend" :size="17" /></i><small>Naložbe</small><strong>{{ euro(dashboard.investedValue) }}</strong></span>
    </div>
  </section>

  <h2 class="sr-only">Denarni tok</h2>
  <section class="summary-grid">
    <StatCard label="Prihodki" :value="euro(dashboard.income)" tone="green" icon="arrow-down" />
    <StatCard label="Odhodki" :value="euro(dashboard.expenses)" tone="orange" icon="arrow-up" />
    <StatCard label="Naloženo" :value="euro(dashboard.investments)" detail="prispevki" tone="blue" icon="trend" />
    <StatCard label="Denarni tok" :value="euro(dashboard.netCashFlow, true)" :detail="`${decimal(dashboard.savingsRate, 1)} % ${t('stopnja varčevanja')}`" tone="violet" icon="wallet" />
  </section>

  <section class="dashboard-grid">
    <article class="panel trend-panel">
      <div class="panel-header"><div><span class="eyebrow">{{ dashboardPeriod.key.length > 4 ? 'Seštevek od začetka meseca' : 'Po mesecih' }}</span><h2>Prihodki in odhodki</h2></div><div class="chart-key"><span><i class="green-dot" />Prihodki</span><span><i class="orange-dot" />Odhodki</span></div></div>
      <TrendChart :data="dashboard.monthly" :currency="profile.defaultCurrency" />
    </article>
    <article class="panel categories-panel">
      <div class="panel-header"><div><span class="eyebrow">{{ shownPeriod }}</span><h2>Poraba po kategorijah</h2></div><button class="text-button" type="button" @click="showSpending('')">Vse</button></div>
      <DonutChart :data="dashboard.categories" :currency="profile.defaultCurrency" :comparison="comparison" selectable @select="showSpending" />
    </article>
  </section>

  <section class="panel net-worth-panel"><NetWorthChart :data="netWorth" :currency="profile.defaultCurrency" /></section>

  <section class="panel recent-panel">
    <div class="panel-header"><div><span class="eyebrow">Zadnji zapisi</span><h2>Nedavne transakcije</h2></div><button class="text-button" type="button" @click="page = 'transactions'">Prikaži vse</button></div>
    <TransactionList :items="latestTransactions" />
    <div v-if="!latestTransactions.length" class="empty-state empty-state--compact"><span><AppIcon name="calendar" :size="28" /></span><h3>V tem obdobju ni zapisov</h3><p>Izberi drugo obdobje ali dodaj prvi zapis.</p><button v-if="!isReadOnlyGuest" class="secondary-button" type="button" @click="openNew()">Dodaj transakcijo</button></div>
  </section>
</template>
