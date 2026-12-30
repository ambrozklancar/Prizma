<script setup lang="ts">
import { nextTick, ref, watch, type Component } from 'vue'
import AppIcon from './components/AppIcon.vue'
import LoginScreen from './components/LoginScreen.vue'
import TransactionModal from './components/TransactionModal.vue'
import AccountsPage from './pages/AccountsPage.vue'
import CategoriesPage from './pages/CategoriesPage.vue'
import DashboardPage from './pages/DashboardPage.vue'
import DebtsPage from './pages/DebtsPage.vue'
import FuelPage from './pages/FuelPage.vue'
import InvestmentsPage from './pages/InvestmentsPage.vue'
import ProfilePage from './pages/ProfilePage.vue'
import RecurringPage from './pages/RecurringPage.vue'
import SpendingPage from './pages/SpendingPage.vue'
import TransactionsPage from './pages/TransactionsPage.vue'
import { connected } from './services/api'
import { toast } from './store/action'
import { changePeriod, reload, reloadBusy } from './store/data'
import { authState, signOut, start } from './store/session'
import { accounts, assets, authOptions, categories, page, profile, requestedPeriod } from './store/state'
import { closeTransactionModal, saveTransactionFromModal, transactionModal } from './store/transactions'
import type { PageKey } from './types'
import { appVersion } from './version'

const pages: Record<PageKey, Component> = {
  dashboard: DashboardPage,
  transactions: TransactionsPage,
  spending: SpendingPage,
  debts: DebtsPage,
  fuel: FuelPage,
  investments: InvestmentsPage,
  accounts: AccountsPage,
  recurring: RecurringPage,
  categories: CategoriesPage,
  profile: ProfilePage,
}
const navItems: { key: PageKey; label: string; icon: string }[] = [
  { key: 'dashboard', label: 'Pregled', icon: 'dashboard' },
  { key: 'transactions', label: 'Transakcije', icon: 'transactions' },
  { key: 'spending', label: 'Poraba', icon: 'spending' },
  { key: 'debts', label: 'Dolgovi', icon: 'people' },
  { key: 'fuel', label: 'Gorivo', icon: 'fuel' },
  { key: 'investments', label: 'Naložbe', icon: 'trend' },
  { key: 'accounts', label: 'Računi', icon: 'accounts' },
  { key: 'recurring', label: 'Tekoče naročnine', icon: 'repeat' },
  { key: 'categories', label: 'Kategorije', icon: 'categories' },
]
// Phone tab bar: the most used pages; the rest is in the menu.
const tabItems = (['dashboard', 'transactions', 'accounts', 'investments'] as const).map((key) => navItems.find((item) => item.key === key)!)

const menuOpen = ref(false)
const menuButton = ref<HTMLButtonElement | null>(null)
const sidebarElement = ref<HTMLElement | null>(null)

const closeMenu = () => {
  if (!menuOpen.value) return
  menuOpen.value = false
  void nextTick(() => menuButton.value?.focus())
}

const toggleMenu = () => {
  if (menuOpen.value) { closeMenu(); return }
  menuOpen.value = true
  void nextTick(() => sidebarElement.value?.querySelector<HTMLButtonElement>('.sidebar-close')?.focus())
}

const trapMenuFocus = (event: KeyboardEvent) => {
  if (!menuOpen.value || !sidebarElement.value) return
  const controls = Array.from(sidebarElement.value.querySelectorAll<HTMLButtonElement>('button:not(:disabled)'))
  const first = controls[0]
  const last = controls[controls.length - 1]
  if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last?.focus() }
  else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first?.focus() }
}

const selectPage = (key: PageKey) => {
  page.value = key
  closeMenu()
}

// The key also changes when the state is cleared at sign-out; nothing is loaded then.
watch(() => requestedPeriod.value.key, () => { if (authState.value === 'ready') void changePeriod() })
watch(authState, () => { menuOpen.value = false })
watch(page, () => window.scrollTo(0, 0))

void start()
</script>

<template>
  <LoginScreen v-if="authState !== 'ready'" />
  <div v-else class="app-shell">
    <aside id="main-navigation" ref="sidebarElement" class="sidebar" :class="{ 'sidebar--open': menuOpen }" @keydown.esc="closeMenu" @keydown.tab="trapMenuFocus">
      <div class="brand">
        <span class="brand-mark"><span />P</span>
        <div><strong>Prizma</strong><small>osebne finance</small></div>
        <button class="sidebar-close" type="button" aria-label="Zapri meni" @click="closeMenu"><AppIcon name="close" :size="20" /></button>
      </div>

      <nav aria-label="Glavna navigacija">
        <button v-for="item in navItems" :key="item.key" :class="{ active: page === item.key }" :aria-current="page === item.key ? 'page' : undefined" type="button" @click="selectPage(item.key)">
          <AppIcon :name="item.icon" /><span>{{ item.label }}</span>
        </button>
      </nav>

      <div class="sidebar-spacer" />
      <div v-if="!connected" class="data-status data-status--lost" role="status">
        <span />
        <div><strong>Povezava je prekinjena</strong><small>Prikazani so zadnji naloženi podatki</small><button type="button" :disabled="reloadBusy" @click="reload">Poskusi znova</button></div>
      </div>
      <div class="sidebar-user">
        <button class="profile" :class="{ active: page === 'profile' }" type="button" @click="selectPage('profile')"><span class="avatar">{{ profile.initials }}</span><div><strong>{{ profile.displayName }}</strong><small>@{{ profile.username }}</small></div><AppIcon name="more" :size="18" /></button>
        <button v-if="authOptions.login" class="sidebar-logout" type="button" title="Odjavi se" aria-label="Odjavi se" @click="signOut"><AppIcon name="logout" :size="19" /></button>
      </div>
      <small class="sidebar-version">{{ appVersion }}</small>
    </aside>
    <button v-if="menuOpen" class="sidebar-backdrop" type="button" tabindex="-1" aria-label="Zapri meni" @click="closeMenu" />

    <main class="main-content">
      <header class="mobile-header">
        <div class="brand"><span class="brand-mark"><span />P</span><strong>Prizma</strong></div>
        <button class="mobile-header__profile" type="button" aria-label="Profil" @click="selectPage('profile')"><span class="avatar">{{ profile.initials }}</span></button>
      </header>

      <div class="content-wrap">
        <KeepAlive><component :is="pages[page]" /></KeepAlive>
      </div>

      <nav class="tab-bar" aria-label="Glavna navigacija">
        <button v-for="item in tabItems" :key="item.key" :class="{ active: page === item.key }" :aria-current="page === item.key ? 'page' : undefined" type="button" @click="selectPage(item.key)">
          <AppIcon :name="item.icon" :size="23" /><span>{{ item.label }}</span>
        </button>
        <button ref="menuButton" :class="{ active: !tabItems.some((item) => item.key === page) }" type="button" :aria-label="menuOpen ? 'Zapri meni' : 'Odpri meni'" :aria-expanded="menuOpen" aria-controls="main-navigation" @click="toggleMenu"><AppIcon name="menu" :size="23" /><span>Meni</span></button>
      </nav>
    </main>

    <TransactionModal :open="transactionModal.open" :transaction="transactionModal.editing" :initial-type="transactionModal.type" :default-currency="profile.defaultCurrency" :accounts="accounts" :categories="categories" :assets="assets" @close="closeTransactionModal" @save="saveTransactionFromModal" />
    <Transition name="toast"><div v-if="toast" class="toast-message" role="status">{{ toast }}</div></Transition>
  </div>
</template>
