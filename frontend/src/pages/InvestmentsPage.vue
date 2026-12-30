<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import AssetModal from '../components/AssetModal.vue'
import InvestmentProjectionChart from '../components/InvestmentProjectionChart.vue'
import PageHeader from '../components/PageHeader.vue'
import { assetFacts, averageMonthlyInvestment, byNewest, portfolioAssets, portfolioSummary, projectedValue, sumMoney } from '../finance'
import { decimal, euro, formatDate, investmentSourceLabels, transactionPrefix, transactionSubtitle } from '../format'
import { t } from '../i18n'
import { api } from '../services/api'
import { useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { accounts, assets, dashboard, isReadOnlyGuest, profile, recurring, transactions } from '../store/state'
import { openEdit, openNew } from '../store/transactions'
import type { Asset, InvestmentSource } from '../types'

const investmentTransactions = computed(() => transactions.value.filter((item) => item.type === 'investment').sort(byNewest))
const portfolio = computed(() => portfolioAssets(assets.value, investmentTransactions.value).map((asset) => ({ asset, facts: assetFacts(asset, investmentTransactions.value) })))
const summary = computed(() => portfolioSummary(portfolio.value.map((item) => item.facts), dashboard.value.investedValue))
const valuationNote = computed(() => ({
  complete: 'Ročno potrjena vrednost portfolia',
  partial: 'Delno potrjena vrednost: instrumenti brez vrednosti štejejo z vloženim zneskom',
  none: 'Zabeleženo stanje naložbenih računov; vrednosti instrumentov še niso potrjene',
})[summary.value.valuation])
const investmentFees = computed(() => sumMoney(investmentTransactions.value.map((item) => item.fee ?? 0)))
const accountTitle = computed(() => accounts.value.filter((item) => item.active && item.type === 'investment').map((item) => item.name).join(' · ') || t('Naložbeni račun'))

const sources = computed(() => (['monthly_plan', 'round_up', 'saveback', 'manual'] as InvestmentSource[]).map((key) => {
  const items = investmentTransactions.value.filter((item) => item.investmentSource === key)
  const example = items.find((item) => item.toAccount)
  const target = example?.toAccount || accountTitle.value
  return {
    key,
    route: key === 'saveback' ? `${t('Neposreden priliv v')} ${target}` : `${example?.fromAccount || t('Denarni račun')} → ${target}`,
    total: sumMoney(items.map((item) => item.amount)),
  }
}))

const projectionInflationAdjusted = ref(false)
const monthlyInvestment = computed(() => averageMonthlyInvestment(investmentTransactions.value))
const projection = (years: number) => projectedValue(summary.value.value, monthlyInvestment.value, years, 0.07, projectionInflationAdjusted.value)

const editingAsset = ref<Asset | null>(null)
const assetLinked = computed(() => {
  const name = editingAsset.value?.name
  return !!name && (investmentTransactions.value.some((item) => item.asset === name) || recurring.value.some((item) => item.asset === name))
})
const { busy: assetBusy, run } = useAction()
const finishAssetChange = async (message: string) => {
  editingAsset.value = null
  await refreshAfterSave(message, 'assets', 'transactions', 'recurring', 'accounts', 'dashboard')
}

const saveAsset = (asset: Asset) => run('Instrumenta ni bilo mogoče shraniti.', async () => {
  if (asset.id > 0) await api.updateAsset(asset)
  else {
    const { id: _id, ...input } = asset
    await api.createAsset(input)
  }
  await finishAssetChange('Instrument je shranjen.')
})
const removeAsset = async (asset: Asset) => {
  if (assetBusy.value || !window.confirm(t(`Odstranim instrument »${asset.name}«?`))) return
  await run('Instrumenta ni bilo mogoče odstraniti.', async () => {
    await api.deleteAsset(asset.id)
    await finishAssetChange('Instrument je odstranjen.')
  })
}
const mergeAsset = async (source: Asset, targetId: number) => {
  const target = assets.value.find((item) => item.id === targetId)
  if (!target || assetBusy.value || !window.confirm(t(`Združim »${source.name}« v »${target.name}«? Povezani zapisi se prenesejo na ciljni instrument.`))) return
  await run('Instrumentov ni bilo mogoče združiti.', async () => {
    await api.mergeAssets(source, targetId)
    await finishAssetChange('Instrumenta sta združena.')
  })
}
</script>

<template>
  <PageHeader title="Naložbe">
    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" @click="openNew('investment')"><AppIcon name="plus" :size="18" />Dodaj naložbo</button>
  </PageHeader>

  <section class="hero">
    <div class="hero__main"><span class="hero__label">{{ accountTitle }}</span><strong class="hero__value">{{ euro(summary.value) }}</strong><p v-if="portfolio.length || summary.value" class="hero__note">{{ valuationNote }}</p></div>
    <div class="hero__facts"><span><small>Nakupna vrednost</small><strong>{{ euro(summary.cost) }}</strong></span><span><small>Ocenjeni donos</small><strong :title="summary.gain === undefined ? 'Za izračun potrebujemo vrednost in nakupno vrednost vseh instrumentov.' : undefined" :class="summary.gain === undefined ? '' : summary.gain >= 0 ? 'gain-positive' : 'gain-negative'">{{ summary.gain === undefined ? '—' : euro(summary.gain, true) }}</strong></span><span><small>Stroški nakupov</small><strong>{{ euro(investmentFees) }}</strong></span><span><small>Instrumenti v portfoliu</small><strong>{{ portfolio.length }}</strong></span></div>
  </section>
  <section class="investment-layout">
    <article class="panel investment-assets">
      <div class="panel-header"><div><span class="eyebrow">Instrumenti</span><h2>Kam investiraš</h2></div></div>
      <div class="asset-list">
        <div v-for="{ asset, facts } in portfolio" :key="asset.id" class="asset-row asset-row--detailed">
          <span class="asset-mark"><AppIcon name="trend" /></span>
          <div class="asset-description"><strong>{{ asset.name }}</strong><small>{{ [asset.provider, asset.symbol, asset.isin].filter(Boolean).join(' · ') || 'Podatki instrumenta še niso dodani' }}</small><details class="asset-details"><summary>Podrobnosti instrumenta</summary><p>{{ [asset.assetClass, asset.market, asset.distributionPolicy, asset.currency].filter(Boolean).join(' · ') }}</p><p>TER: {{ asset.expenseRatio == null ? '—' : `${decimal(asset.expenseRatio, 2)} %` }} · <span>Tveganje</span>: {{ asset.riskLevel ? `${asset.riskLevel}/7` : '—' }}</p></details><button v-if="!isReadOnlyGuest && !asset.shared" class="text-button asset-edit" type="button" @click="editingAsset = asset">Uredi / odstrani</button></div>
          <div class="asset-purchase-facts">
            <span><small>Nakupna vrednost</small><b>{{ euro(facts.invested, false, asset.currency) }}</b></span>
            <span><small>Kupljene enote</small><b>{{ decimal(facts.units, 2, 4) }}</b></span>
            <span><small>Povp. nakupna cena</small><b>{{ euro(facts.averagePrice, false, asset.currency) }}</b></span>
            <span v-if="facts.value !== undefined"><small>Trenutna vrednost</small><b>{{ euro(facts.value, false, asset.currency) }}</b></span>
            <span v-if="facts.gain !== undefined"><small>Ocenjeni donos</small><b :class="facts.gain >= 0 ? 'gain-positive' : 'gain-negative'">{{ euro(facts.gain, true, asset.currency) }}</b></span>
            <span v-if="asset.valuationDate"><small>Vrednotenje</small><b>{{ formatDate(asset.valuationDate) }}</b></span>
          </div>
        </div>
      </div>
      <div v-if="!portfolio.length" class="chart-empty">Instrumenti se prikažejo, ko dodaš prvo naložbo.</div>
      <p v-else-if="summary.valuation !== 'complete'" class="investment-explainer">Donos se izračuna, ko pri instrumentu vneseš trenutno vrednost.</p>
    </article>
    <article class="panel investment-sources"><div class="panel-header"><div><span class="eyebrow">Avtomatizacija</span><h2>Viri naložb</h2></div></div><div class="source-list"><div v-for="source in sources" :key="source.key"><span class="source-icon" :class="source.key"><AppIcon :name="source.key === 'saveback' ? 'arrow-down' : 'transactions'" :size="18" /></span><span><strong>{{ investmentSourceLabels[source.key] }}</strong><small>{{ source.route }}</small></span><strong>{{ euro(source.total) }}</strong></div></div></article>
  </section>
  <section v-if="summary.value || monthlyInvestment" class="panel projection-panel">
    <div class="panel-header projection-header"><div><span class="eyebrow">Obrestno-obrestni učinek</span><h2>Ocena čez 5, 10 in 15 let</h2></div><label class="inflation-toggle"><input v-model="projectionInflationAdjusted" type="checkbox" /><span>Prikaži v današnji kupni moči</span></label></div>
    <div class="projection-kpis">
      <span><small>Ocenjeni mesečni vložek</small><strong>{{ euro(monthlyInvestment) }}</strong><em>povprečje zadnjih 6 mesecev</em></span>
      <span><small>Čez 5 let · 7 %</small><strong>{{ euro(projection(5)) }}</strong></span>
      <span><small>Čez 10 let · 7 %</small><strong>{{ euro(projection(10)) }}</strong></span>
      <span><small>Čez 15 let · 7 %</small><strong>{{ euro(projection(15)) }}</strong></span>
    </div>
    <InvestmentProjectionChart :starting-value="summary.value" :monthly-contribution="monthlyInvestment" :inflation-adjusted="projectionInflationAdjusted" :currency="profile.defaultCurrency" />
    <p class="projection-note">Ocena pri 4 %, 7 % in 9 % letno, brez davkov. Ni napoved donosa.</p>
  </section>
  <section class="panel recent-panel"><div class="panel-header"><div><span class="eyebrow">Zgodovina</span><h2>Zadnje naložbe</h2></div><button v-if="!isReadOnlyGuest" class="text-button" type="button" @click="openNew('investment')">Dodaj naložbo</button></div><div class="transaction-list"><button v-for="item in investmentTransactions" :key="item.id" type="button" class="transaction-row" :disabled="isReadOnlyGuest" @click="openEdit(item)"><span class="transaction-icon investment"><AppIcon name="trend" /></span><span class="transaction-main"><strong>{{ item.asset }}</strong><small>{{ transactionSubtitle(item) }}</small></span><span class="transaction-date">{{ formatDate(item.date) }}</span><strong class="transaction-amount investment" :class="{ positive: item.investmentSource === 'saveback' }">{{ transactionPrefix(item) }}{{ euro(item.amount, false, item.currency) }}</strong></button></div><div v-if="!investmentTransactions.length" class="chart-empty">Še ni naložb.</div></section>

  <AssetModal :open="!!editingAsset" :asset="editingAsset" :assets="assets" :linked="assetLinked" :busy="assetBusy" @close="editingAsset = null" @save="saveAsset" @remove="removeAsset" @merge="mergeAsset" />
</template>
