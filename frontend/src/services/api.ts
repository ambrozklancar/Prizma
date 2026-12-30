import { ref } from 'vue'
import type { Account, Asset, AuthOptions, Category, DashboardData, DebtEntry, FuelPrice, ImportSettings, ManagedUser, RecurringTransaction, Transaction, TransactionImportResult, UserProfile } from '../types'

const baseUrl = import.meta.env.VITE_API_URL ?? '/api'

export type ShortcutKey = { id: number; name: string; prefix: string; createdAt: string; key?: string }

// `session`: the server no longer knows this login; `cancelled`: we dropped the
// request ourselves; `network`: no usable answer from the server.
export type ApiErrorKind = 'response' | 'network' | 'session' | 'cancelled'

export class ApiError extends Error {
  status: number
  kind: ApiErrorKind
  constructor(message: string, status = 0, kind: ApiErrorKind = 'response') {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.kind = kind
  }
}

export const connected = ref(true)

let pending = new AbortController()
// Called when the session ends, so a late answer can never fill the screen of
// the next user.
export const cancelRequests = () => {
  pending.abort()
  pending = new AbortController()
}

let sessionEnded: () => void = () => undefined
export const onSessionEnded = (callback: () => void) => { sessionEnded = callback }

// A 401 here is an answer about the login itself, not an expired session.
const loginPaths = ['/auth/login', '/auth/me']
const gatewayErrors = [502, 503, 504]

async function send<T>(path: string, fallback: string, options: RequestInit = {}): Promise<T> {
  const { signal } = pending
  const checkCancelled = () => { if (signal.aborted) throw new ApiError('Zahteva je preklicana.', 0, 'cancelled') }
  const unreachable = (status = 0) => {
    connected.value = false
    return new ApiError('Strežnik ni dosegljiv. Poskusi znova.', status, 'network')
  }

  let response: Response
  try { response = await fetch(`${baseUrl}${path}`, { ...options, credentials: 'same-origin', signal }) }
  catch { checkCancelled(); throw unreachable() }
  if (gatewayErrors.includes(response.status)) throw unreachable(response.status)
  connected.value = true

  if (response.ok && response.status === 204) return undefined as T
  let body: unknown
  try { body = await response.json() }
  catch {
    checkCancelled()
    throw new ApiError(response.ok ? 'Odgovora strežnika ni bilo mogoče prebrati.' : fallback, response.status)
  }
  checkCancelled()
  if (response.ok) return body as T

  const expired = response.status === 401 && !loginPaths.includes(path)
  if (expired) sessionEnded()
  throw new ApiError((body as { error?: string } | null)?.error || fallback, response.status, expired ? 'session' : 'response')
}

const request = <T>(path: string, options?: RequestInit) =>
  send<T>(path, 'Zahteva ni uspela.', { ...options, headers: { 'Content-Type': 'application/json' } })

// An empty list may arrive as null.
const list = async <T>(path: string) => (await request<T[] | null>(path)) ?? []

const upload = <T>(path: string, file: File) => {
  const body = new FormData()
  body.append('file', file)
  return send<T>(path, 'Datoteke ni bilo mogoče uvoziti.', { method: 'POST', body })
}

export const api = {
  authOptions: () => request<AuthOptions>('/auth/options'),
  me: () => request<UserProfile>('/auth/me'),
  login: (username: string, password: string) => request<UserProfile>('/auth/login', { method: 'POST', body: JSON.stringify({ username, password }) }),
  logout: () => request<void>('/auth/logout', { method: 'POST' }),
  changePassword: (currentPassword: string, newPassword: string) => request<void>('/auth/password', { method: 'PUT', body: JSON.stringify({ currentPassword, newPassword }) }),
  users: () => list<ManagedUser>('/users'),
  deleteUser: (id: number) => request<void>(`/users/${id}`, { method: 'DELETE' }),
  resetUserPassword: (id: number, password: string) => request<void>(`/users/${id}/password`, { method: 'PUT', body: JSON.stringify({ password }) }),
  createUser: (username: string, password: string) => request<UserProfile>('/users', { method: 'POST', body: JSON.stringify({ username, password }) }),
  shortcutKeys: () => list<ShortcutKey>('/shortcut/keys'),
  createShortcutKey: (name: string) => request<ShortcutKey>('/shortcut/keys', { method: 'POST', body: JSON.stringify({ name }) }),
  deleteShortcutKey: (id: number) => request<void>(`/shortcut/keys/${id}`, { method: 'DELETE' }),
  dashboard: (range: 'month' | 'year', period: string) =>
    request<DashboardData>(`/dashboard?range=${range}&period=${encodeURIComponent(period)}`),
  transactions: () => list<Transaction>('/transactions'),
  debts: () => list<DebtEntry>('/debts'),
  createDebt: (entry: Omit<DebtEntry, 'id' | 'createdAt'>) => request<DebtEntry>('/debts', { method: 'POST', body: JSON.stringify(entry) }),
  deleteDebt: (id: number) => request<void>(`/debts/${id}`, { method: 'DELETE' }),
  settleDebt: (person: string) => request<void>(`/debts/person/${encodeURIComponent(person)}`, { method: 'DELETE' }),
  fuelPrices: () => list<FuelPrice>('/fuel-prices'),
  createFuelPrice: (item: Omit<FuelPrice, 'id'>) => request<FuelPrice>('/fuel-prices', { method: 'POST', body: JSON.stringify(item) }),
  deleteFuelPrice: (id: number) => request<void>(`/fuel-prices/${id}`, { method: 'DELETE' }),
  accounts: () => list<Account>('/accounts'),
  createAccount: (account: Pick<Account, 'name' | 'type' | 'openingBalance'>) =>
    request<Account>('/accounts', { method: 'POST', body: JSON.stringify(account) }),
  deleteAccount: (id: number) => request<void>(`/accounts/${id}`, { method: 'DELETE' }),
  reconcileAccount: (id: number, balance: number, date: string) =>
    request<Account>(`/accounts/${id}/reconcile`, { method: 'PUT', body: JSON.stringify({ balance, date }) }),
  categories: () => list<Category>('/categories'),
  createCategory: (category: Omit<Category, 'id' | 'system'>) =>
    request<Category>('/categories', { method: 'POST', body: JSON.stringify(category) }),
  updateCategory: (category: Category) =>
    request<Category>(`/categories/${category.id}`, { method: 'PUT', body: JSON.stringify(category) }),
  deleteCategory: (id: number) => request<void>(`/categories/${id}`, { method: 'DELETE' }),
  recurring: () => list<RecurringTransaction>('/recurring'),
  createRecurring: (item: Omit<RecurringTransaction, 'id' | 'lastGeneratedMonth'>) =>
    request<RecurringTransaction>('/recurring', { method: 'POST', body: JSON.stringify(item) }),
  updateRecurring: (item: RecurringTransaction) =>
    request<RecurringTransaction>(`/recurring/${item.id}`, { method: 'PUT', body: JSON.stringify(item) }),
  deleteRecurring: (id: number) => request<void>(`/recurring/${id}`, { method: 'DELETE' }),
  profile: () => request<UserProfile>('/profile'),
  updateProfile: (profile: UserProfile) =>
    request<UserProfile>('/profile', { method: 'PUT', body: JSON.stringify(profile) }),
  importSettings: () => request<ImportSettings>('/import-settings'),
  updateImportSettings: (settings: ImportSettings) => request<ImportSettings>('/import-settings', { method: 'PUT', body: JSON.stringify(settings) }),
  assets: () => list<Asset>('/assets'),
  createAsset: (asset: Omit<Asset, 'id'>) =>
    request<Asset>('/assets', { method: 'POST', body: JSON.stringify(asset) }),
  updateAsset: (asset: Asset) =>
    request<Asset>(`/assets/${asset.id}`, { method: 'PUT', body: JSON.stringify(asset) }),
  deleteAsset: (id: number) => request<void>(`/assets/${id}`, { method: 'DELETE' }),
  mergeAssets: (source: Pick<Asset, 'id' | 'name'>, targetId: number) =>
    request<Asset>('/assets/merge', { method: 'POST', body: JSON.stringify({ sourceId: source.id > 0 ? source.id : 0, sourceName: source.name, targetId }) }),
  createTransaction: (transaction: Omit<Transaction, 'id'>) =>
    request<Transaction>('/transactions', { method: 'POST', body: JSON.stringify(transaction) }),
  updateTransaction: (transaction: Transaction) =>
    request<Transaction>(`/transactions/${transaction.id}`, { method: 'PUT', body: JSON.stringify(transaction) }),
  deleteTransaction: (id: number) => request<void>(`/transactions/${id}`, { method: 'DELETE' }),
  importTransactions: (transactions: Omit<Transaction, 'id'>[]) =>
    request<TransactionImportResult>('/import/transactions', {
      method: 'POST',
      body: JSON.stringify({ schemaVersion: 1, transactions }),
    }),
  importOTPPDF: (file: File) => upload<TransactionImportResult>('/import/otp-pdf', file),
}
