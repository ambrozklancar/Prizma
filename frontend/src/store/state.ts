// Shared application state. Only values used by more than one screen live here;
// a form or a filter of a single page stays in that page.
import { computed, ref, watch } from 'vue'
import { currentMonth, currentYear } from '../finance'
import { rememberedLanguage, rememberLanguage, setLanguage } from '../i18n'
import type { Account, Asset, AuthOptions, Category, DashboardData, DebtEntry, FuelPrice, ImportSettings, PageKey, RecurringTransaction, Transaction, UserProfile } from '../types'

const emptyDashboard = (): DashboardData => ({
  period: '', income: 0, expenses: 0, investments: 0, netCashFlow: 0, savingsRate: 0,
  cashBalance: 0, bankBalance: 0, investedValue: 0, netWorth: 0, monthly: [], categories: [],
})
const emptyProfile = (): UserProfile => ({ id: 0, username: '', displayName: '', initials: '', defaultCurrency: 'EUR', language: rememberedLanguage() ?? authOptions.value.language, timezone: 'Europe/Ljubljana' })
const emptyImportSettings = (): ImportSettings => ({ statementAccountId: 0, storage: 'none' })

export const page = ref<PageKey>('dashboard')
export const authOptions = ref<AuthOptions>({ login: true, guest: false, language: 'sl' })
export const profile = ref<UserProfile>(emptyProfile())

export const transactions = ref<Transaction[]>([])
export const accounts = ref<Account[]>([])
export const categories = ref<Category[]>([])
export const assets = ref<Asset[]>([])
export const recurring = ref<RecurringTransaction[]>([])
export const fuelPrices = ref<FuelPrice[]>([])
export const debts = ref<DebtEntry[]>([])
export const importSettings = ref<ImportSettings>(emptyImportSettings())

export type Period = { range: 'month' | 'year'; key: string }

export const range = ref<Period['range']>('month')
export const selectedMonth = ref(currentMonth())
export const selectedYear = ref(currentYear())
export const requestedPeriod = computed<Period>(() => range.value === 'month'
  ? { range: 'month', key: /^\d{4}-\d{2}$/.test(selectedMonth.value) ? selectedMonth.value : currentMonth() }
  : { range: 'year', key: selectedYear.value })

// Category shown on the spending page; empty means all. Shared, because Overview opens it.
export const spendingCategory = ref('')

export const dashboard = ref<DashboardData>(emptyDashboard())
// The period the shown numbers belong to. It differs from requestedPeriod while
// a new period is loading and after a failed load.
export const dashboardPeriod = ref<Period>(requestedPeriod.value)
export const dashboardFailed = ref(false)

// The backend reserves this username for the read-only demo profile.
export const guestUsername = 'guest'
export const isReadOnlyGuest = computed(() => profile.value.username.trim().toLowerCase() === guestUsername)

export const categoryForType = (type: 'investment' | 'transfer') =>
  categories.value.find((item) => item.active && item.type === type)?.name ?? (type === 'investment' ? 'Naložbe' : 'Prenos')

export const clearState = () => {
  transactions.value = []
  accounts.value = []
  categories.value = []
  assets.value = []
  recurring.value = []
  fuelPrices.value = []
  debts.value = []
  importSettings.value = emptyImportSettings()
  range.value = 'month'
  selectedMonth.value = currentMonth()
  selectedYear.value = currentYear()
  spendingCategory.value = ''
  dashboard.value = emptyDashboard()
  dashboardPeriod.value = requestedPeriod.value
  dashboardFailed.value = false
  profile.value = emptyProfile()
  page.value = 'dashboard'
}

watch(() => profile.value.language, setLanguage, { immediate: true })
watch(profile, (value) => { if (value.id && !isReadOnlyGuest.value) rememberLanguage(value.language) })
