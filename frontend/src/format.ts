// Display of amounts, dates, counts and labels in the selected language.
import { computed } from 'vue'
import { language, t } from './i18n'
import { profile } from './store/state'
import type { InvestmentSource, Transaction, TransactionImportResult } from './types'

export const locale = computed(() => language.value === 'en' ? 'en-GB' : 'sl-SI')

export const euro = (value: number, sign = false, currency = profile.value.defaultCurrency) => {
  const formatted = new Intl.NumberFormat(locale.value, {
    style: 'currency',
    currency: /^[A-Z]{3}$/.test(currency) ? currency : 'EUR',
    useGrouping: 'always' as unknown as boolean,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value)
  return `${sign && value > 0 ? '+' : ''}${formatted}`
}

export const decimal = (value: number, digits: number, maximum = digits) =>
  new Intl.NumberFormat(locale.value, { minimumFractionDigits: digits, maximumFractionDigits: maximum }).format(value)

export const formatDate = (value: string | undefined) => {
  const date = new Date(`${value}T12:00:00`)
  if (!value || Number.isNaN(date.getTime())) return t('Ni nastavljeno')
  return new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'short', year: 'numeric' }).format(date)
}
export const formatLongDate = (date: Date) => new Intl.DateTimeFormat(locale.value, { day: 'numeric', month: 'long', year: 'numeric' }).format(date)

// Slovenian has four forms: 1 zapis, 2 zapisa, 3 zapisi, 5 zapisov.
const plural = (count: number, forms: [string, string, string, string]) => {
  const rest = Math.abs(count) % 100
  return `${count} ${forms[rest === 1 ? 0 : rest === 2 ? 1 : rest === 3 || rest === 4 ? 2 : 3]}`
}
const counter = (slovenian: [string, string, string, string], one: string, many: string) => (count: number) =>
  language.value === 'en' ? `${count} ${count === 1 ? one : many}` : plural(count, slovenian)

export const recordCount = counter(['zapis', 'zapisa', 'zapisi', 'zapisov'], 'entry', 'entries')
export const priceCount = counter(['cena', 'ceni', 'cene', 'cen'], 'price', 'prices')
export const refuellingCount = counter(['tankanje', 'tankanji', 'tankanja', 'tankanj'], 'refuelling', 'refuellings')
export const recognizedCount = counter(['prepoznana transakcija', 'prepoznani transakciji', 'prepoznane transakcije', 'prepoznanih transakcij'], 'detected transaction', 'detected transactions')

export const monthOptions = computed(() => Array.from({ length: 12 }, (_, index) => ({
  value: String(index + 1).padStart(2, '0'),
  label: new Intl.DateTimeFormat(locale.value, { month: 'long' }).format(new Date(2024, index, 1)).replace(/^./, (first) => first.toUpperCase()),
})))
export const shortMonths = computed(() => Array.from({ length: 12 }, (_, index) => new Intl.DateTimeFormat(locale.value, { month: 'short' }).format(new Date(2024, index, 1))))

// "2026-12" → December 2026, "2026" → 2026
export const periodTitle = (key: string) => {
  const [year, month] = key.split('-')
  return month ? `${monthOptions.value.find((item) => item.value === month)?.label ?? month} ${year}` : year
}

export const typeLabels = computed(() => ({ income: t('Prihodek'), expense: t('Odhodek'), investment: t('Naložba'), transfer: t('Prenos') }))
export const accountTypeLabels = computed(() => ({ cash: t('Gotovina'), bank: t('Bančni račun'), investment: t('Naložbe') }))
export const investmentSourceLabels = computed<Record<InvestmentSource, string>>(() => ({ monthly_plan: 'Saving plan', round_up: 'Round-up', saveback: 'Saveback', manual: t('Ročni nakup') }))

export const transactionIcon = (type: Transaction['type']) =>
  ({ income: 'arrow-down', expense: 'arrow-up', investment: 'trend', transfer: 'transactions' })[type]

export const transactionPrefix = (item: Omit<Transaction, 'id'>) => {
  if (item.type === 'income' || item.investmentSource === 'saveback') return '+'
  return item.type === 'transfer' ? '' : '-'
}

export const transactionRoute = (item: Transaction) => {
  if (item.type === 'transfer' || (item.type === 'investment' && item.investmentSource !== 'saveback')) return `${item.fromAccount ?? ''} → ${item.toAccount ?? ''}`
  return item.type === 'investment' ? item.toAccount ?? '' : item.account
}

export const transactionSubtitle = (item: Transaction) => {
  if (item.type === 'transfer') return transactionRoute(item)
  if (item.type === 'investment') return `${item.asset ?? t('Naložba')} · ${investmentSourceLabels.value[item.investmentSource ?? 'manual']} · ${transactionRoute(item)}`
  return `${item.category} · ${item.account}`
}

export const importSummary = (result: TransactionImportResult) => [
  ['Uvoženo', result.imported],
  ['že uvoženo', result.skipped],
  ['zavrnjeno', result.invalid],
].filter(([, count], index) => index === 0 || count).map(([label, count]) => `${t(String(label))}: ${count}`).join(' · ')