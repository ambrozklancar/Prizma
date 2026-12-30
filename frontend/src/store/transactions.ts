// Saving of transactions and the state of the transaction dialog, which is
// opened from several pages.
import { ref } from 'vue'
import { t } from '../i18n'
import { api } from '../services/api'
import type { Transaction, TransactionType } from '../types'
import { useAction } from './action'
import { refreshAfterSave } from './data'
import { assets, transactions } from './state'

export type TransactionInput = Omit<Transaction, 'id'> & { id?: number }

export const transactionModal = ref<{ open: boolean; editing: Transaction | null; type: TransactionType }>({ open: false, editing: null, type: 'expense' })
export const openNew = (type: TransactionType = 'expense') => { transactionModal.value = { open: true, editing: null, type } }
export const openEdit = (editing: Transaction) => { transactionModal.value = { open: true, editing, type: editing.type } }
export const closeTransactionModal = () => { transactionModal.value = { ...transactionModal.value, open: false } }

// Throws on failure; also used by the browser tools in webmcp.ts.
export const saveTransaction = async (source: TransactionInput): Promise<Transaction> => {
  const input = { ...source }
  if (input.type === 'investment' && input.asset) {
    const wanted = input.asset.trim().toLowerCase()
    let asset = assets.value.find((item) => item.name.toLowerCase() === wanted)
    if (!asset) {
      asset = await api.createAsset({ name: input.asset.trim(), symbol: '', isin: '', currency: input.currency || 'EUR', active: true })
      assets.value.push(asset)
    }
    input.asset = asset.name
  }
  const saved = input.id ? await api.updateTransaction(input as Transaction) : await api.createTransaction(input)
  const index = transactions.value.findIndex((item) => item.id === saved.id)
  if (index >= 0) transactions.value.splice(index, 1, saved)
  else transactions.value.unshift(saved)
  await refreshAfterSave(input.id ? 'Transakcija je posodobljena.' : 'Transakcija je dodana.', 'accounts', 'dashboard')
  return saved
}

const { busy: transactionBusy, run } = useAction()
export { transactionBusy }

export const saveTransactionFromModal = async (input: TransactionInput) => {
  if (await run('Transakcije ni bilo mogoče shraniti.', async () => { await saveTransaction(input) })) closeTransactionModal()
}

export const removeTransaction = async (transaction: Transaction) => {
  if (transactionBusy.value || !window.confirm(t(`Izbrišem zapis »${transaction.note || transaction.category}«?`))) return
  await run('Transakcije ni bilo mogoče izbrisati.', async () => {
    await api.deleteTransaction(transaction.id)
    transactions.value = transactions.value.filter((item) => item.id !== transaction.id)
    await refreshAfterSave('Transakcija je izbrisana.', 'accounts', 'dashboard')
  })
}
