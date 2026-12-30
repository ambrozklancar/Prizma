export type TransactionType = 'income' | 'expense' | 'investment' | 'transfer'
export type InvestmentSource = 'monthly_plan' | 'round_up' | 'saveback' | 'manual'
export type PageKey = 'dashboard' | 'transactions' | 'spending' | 'debts' | 'fuel' | 'investments' | 'accounts' | 'recurring' | 'categories' | 'profile'

export interface DebtEntry {
  id: number
  person: string
  amount: number
  note: string
  date: string
  currency: string
  createdAt?: string
}

export interface FuelPrice {
  id: number
  date: string
  petrol95: number
  diesel: number
  source: string
}

export interface Transaction {
  id: number
  externalId?: string
  date: string
  type: TransactionType
  category: string
  account: string
  fromAccount?: string
  toAccount?: string
  investmentSource?: InvestmentSource
  asset?: string
  assetIsin?: string
  assetClass?: string
  quantity?: number
  unitPrice?: number
  fee?: number
  note: string
  amount: number
  currency: string
  source: string
  createdAt?: string
  updatedAt?: string
  recurringId?: number
  sharedExpense?: boolean
  reimbursementAmount?: number
  reimbursementAccount?: string
  categorySplits?: CategorySplit[]
}

export interface CategorySplit {
  category: string
  amount: number
}

export interface TransactionImportResult {
  total: number
  imported: number
  skipped: number
  invalid: number
  issues: { row: number; message: string }[]
  transactions: Transaction[]
}

export interface AuthOptions {
  login: boolean
  guest: boolean
  language: 'sl' | 'en'
}

export interface ManagedUser {
  id: number
  username: string
  displayName: string
  isAdmin: boolean
}

export interface Asset {
  id: number
  name: string
  symbol: string
  isin: string
  currency: string
  active: boolean
  provider?: string
  assetClass?: string
  market?: string
  distributionPolicy?: string
  expenseRatio?: number
  riskLevel?: number
  currentValue?: number
  currentUnits?: number
  averageBuyIn?: number
  valuationDate?: string
  valuationSource?: string
  catalogOnly?: boolean
  shared?: boolean
}

export interface RecurringTransaction {
  id: number
  name: string
  type: 'income' | 'expense' | 'investment'
  amount: number
  dayOfMonth: number
  category: string
  account: string
  active: boolean
  startMonth: string
  endMonth?: string
  lastGeneratedMonth?: string
  investmentSource?: 'monthly_plan'
  asset?: string
  fromAccount?: string
  toAccount?: string
}

export interface UserProfile {
  id: number
  username: string
  displayName: string
  initials: string
  defaultCurrency: string
  language: 'sl' | 'en'
  timezone: string
  isAdmin?: boolean
}

// The account the bank import books on; 0 means not chosen.
export interface ImportSettings {
  statementAccountId: number
  storage: 'server' | 'none'
}

export interface Account {
  id: number
  name: string
  type: 'cash' | 'bank' | 'investment'
  currency: string
  balance: number
  openingBalance: number
  trackingFrom: string
  active: boolean
  order: number
}

export interface Category {
  id: number
  name: string
  type: TransactionType
  color: string
  active: boolean
  order: number
  system: boolean
}

export interface MonthSummary {
  key: string
  label: string
  income: number
  expenses: number
  investments: number
  netCashFlow: number
  savingsRate: number
}

export interface CategoryTotal {
  name: string
  amount: number
  color: string
}

export interface DashboardData {
  period: string
  income: number
  expenses: number
  investments: number
  netCashFlow: number
  savingsRate: number
  cashBalance: number
  bankBalance: number
  investedValue: number
  netWorth: number
  monthly: MonthSummary[]
  categories: CategoryTotal[]
}
