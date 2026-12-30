// Loading of shared data. A failed refresh keeps the last loaded data: numbers
// that are a minute old are better than numbers that are made up.
import { ref } from 'vue'
import { api } from '../services/api'
import { showError, showToast } from './action'
import { accounts, assets, categories, dashboard, dashboardFailed, dashboardPeriod, debts, fuelPrices, importSettings, profile, recurring, requestedPeriod, transactions } from './state'

let dashboardRequest = 0

// Rapid period changes may be answered out of order; only the last one counts.
const loadDashboard = async () => {
  const request = ++dashboardRequest
  const period = requestedPeriod.value
  try {
    const result = await api.dashboard(period.range, period.key)
    if (request !== dashboardRequest) return
    dashboard.value = result
    dashboardPeriod.value = period
    dashboardFailed.value = false
  } catch (error) {
    if (request !== dashboardRequest) return
    dashboardFailed.value = true
    throw error
  }
}

const loadAccounts = async () => { accounts.value = await api.accounts() }
const loadAssets = async () => { assets.value = await api.assets() }
const loadTransactions = async () => { transactions.value = await api.transactions() }
const loadRecurring = async () => { recurring.value = await api.recurring() }
const loadCategories = async () => { categories.value = await api.categories() }
const loadFuelPrices = async () => { fuelPrices.value = await api.fuelPrices() }
const loadDebts = async () => { debts.value = await api.debts() }
const loadImportSettings = async () => { importSettings.value = await api.importSettings() }
const loadProfile = async () => { profile.value = await api.profile() }

export const loadAll = async () => {
  await Promise.all([loadDashboard(), loadTransactions(), loadAccounts(), loadCategories(), loadAssets(), loadRecurring(), loadProfile(), loadFuelPrices(), loadDebts(), loadImportSettings()])
}

const loaders = { dashboard: loadDashboard, accounts: loadAccounts, assets: loadAssets, transactions: loadTransactions, recurring: loadRecurring, fuelPrices: loadFuelPrices, importSettings: loadImportSettings }

// Called after a successful save, so a failure here must not look like a failed save.
export const refresh = async (...names: (keyof typeof loaders)[]): Promise<boolean> => {
  const results = await Promise.allSettled(names.map((name) => loaders[name]()))
  return results.every((result) => result.status === 'fulfilled')
}

export const refreshAfterSave = async (message: string, ...names: (keyof typeof loaders)[]) => {
  showToast(message)
  if (!await refresh(...names)) showToast('Spremembe so shranjene, prikaza pa ni bilo mogoče osvežiti.')
}

export const reloadBusy = ref(false)
export const reload = async () => {
  if (reloadBusy.value) return
  reloadBusy.value = true
  try { await loadAll() }
  catch (error) { showError(error, 'Podatkov ni bilo mogoče naložiti.') }
  finally { reloadBusy.value = false }
}

export const changePeriod = async () => {
  try { await loadDashboard() }
  catch (error) { showError(error, 'Podatkov ni bilo mogoče naložiti.') }
}
