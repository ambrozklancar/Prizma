// Export of transactions as a table for Excel. Semicolons, decimal commas and
// the BOM let Excel with Slovenian settings open the file without an import step.
import { actualExpense } from './finance'
import { t } from './i18n'
import type { InvestmentSource, Transaction, TransactionType } from './types'

const types: Record<TransactionType, string> = { income: 'Prihodek', expense: 'Odhodek', investment: 'Naložba', transfer: 'Prenos' }
const sources: Record<InvestmentSource, string> = { monthly_plan: 'Redni saving plan', round_up: 'Round-up', saveback: 'Saveback', manual: 'Ročni nakup' }

const money = (value: number | undefined) => value === undefined ? '' : value.toFixed(2).replace('.', ',')
const quantity = (value: number | undefined) => value ? value.toFixed(10).replace(/\.?0+$/, '').replace('.', ',') : ''

// Excel would run a text that starts like a formula, e.g. a note from a bank file.
const text = (value: string | undefined) => /^[=+\-@\t\r]/.test(value ?? '') ? `'${value}` : value ?? ''
const cell = (value: string) => /[";\r\n]/.test(value) ? `"${value.replace(/"/g, '""')}"` : value

const isExpense = (item: Transaction) => item.type === 'expense'
const hasOneAccount = (item: Transaction) => item.type === 'income' || item.type === 'expense'

// Amounts are positive as in the entry form; the type column tells the direction.
const columns: [string, (item: Transaction) => string][] = [
  ['Datum', (item) => item.date],
  ['Vrsta', (item) => t(types[item.type])],
  ['Opomba', (item) => text(item.note)],
  ['Kategorija', (item) => text(item.category)],
  ['Znesek', (item) => money(item.amount)],
  ['Valuta', (item) => item.currency],
  ['Račun', (item) => hasOneAccount(item) ? text(item.account) : ''],
  ['Iz računa', (item) => hasOneAccount(item) ? '' : text(item.fromAccount)],
  ['Na račun', (item) => hasOneAccount(item) ? '' : text(item.toAccount)],
  ['Prejeto nazaj', (item) => isExpense(item) && item.sharedExpense ? money(item.reimbursementAmount ?? 0) : ''],
  ['Moj strošek', (item) => isExpense(item) ? money(actualExpense(item)) : ''],
  ['Razčlenjene kategorije', (item) => text((item.categorySplits ?? []).map((part) => `${part.category} ${money(part.amount)}`).join(' | '))],
  ['Instrument', (item) => text(item.asset)],
  ['ISIN', (item) => text(item.assetIsin)],
  ['Vir naložbe', (item) => item.investmentSource ? t(sources[item.investmentSource]) : ''],
  ['Število enot', (item) => quantity(item.quantity)],
  ['Cena enote', (item) => quantity(item.unitPrice)],
  ['Provizija', (item) => item.type === 'investment' ? money(item.fee ?? 0) : ''],
]

export const transactionsCSV = (items: Transaction[]) =>
  `\uFEFF${[columns.map(([header]) => t(header)), ...items.map((item) => columns.map(([, value]) => value(item)))]
    .map((row) => row.map(cell).join(';')).join('\r\n')}\r\n`

export const downloadCSV = (fileName: string, content: string) => {
  const link = document.createElement('a')
  link.href = URL.createObjectURL(new Blob([content], { type: 'text/csv;charset=utf-8' }))
  link.download = fileName
  link.click()
  // The browser reads the file after the click, so the address must not be released at once.
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000)
}