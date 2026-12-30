import { profile } from './store/state'
import type { InvestmentSource, Transaction, TransactionType } from './types'

type ModelContext = {
  registerTool: (tool: Record<string, unknown>, options?: { signal?: AbortSignal }) => void | Promise<void>
}

declare global {
  interface Document { modelContext?: ModelContext }
}

type CreateTransactionInput = {
  date: string
  type: TransactionType
  category: string
  account: string
  fromAccount?: string
  toAccount?: string
  investmentSource?: InvestmentSource
  asset?: string
  quantity?: number
  unitPrice?: number
  fee?: number
  note?: string
  amount: number
  source?: string
}

export function registerFinanceTools(
  createTransaction: (input: Omit<Transaction, 'id'>) => Promise<Transaction>,
  categoryFor: (type: 'investment' | 'transfer') => string,
) {
  const context = document.modelContext
  if (!context?.registerTool) return () => undefined

  const lifecycle = new AbortController()
  const allowedTypes = new Set(['income', 'expense', 'investment', 'transfer'])

  void Promise.resolve(context.registerTool({
    name: 'create_transaction',
    title: 'Dodaj transakcijo',
    description: 'Ustvari nov finančni zapis in ga takoj prikaže na seznamu transakcij.',
    inputSchema: {
      type: 'object',
      properties: {
        date: { type: 'string', format: 'date' },
        type: { type: 'string', enum: ['income', 'expense', 'investment', 'transfer'] },
        category: { type: 'string', minLength: 1 },
        account: { type: 'string', minLength: 1 },
        fromAccount: { type: 'string' },
        toAccount: { type: 'string' },
        investmentSource: { type: 'string', enum: ['monthly_plan', 'round_up', 'saveback', 'manual'] },
        asset: { type: 'string' },
        quantity: { type: 'number', minimum: 0 },
        unitPrice: { type: 'number', minimum: 0 },
        fee: { type: 'number', minimum: 0 },
        note: { type: 'string' },
        amount: { type: 'number', exclusiveMinimum: 0 },
        source: { type: 'string', enum: ['web', 'shortcut', 'import', 'system'] },
      },
      required: ['date', 'type', 'amount'],
      additionalProperties: false,
    },
    annotations: { readOnlyHint: false, untrustedContentHint: false },
    async execute(rawInput: unknown) {
      const input = rawInput as Partial<CreateTransactionInput>
      if (!input.date || !input.type || !allowedTypes.has(input.type) || !input.amount || input.amount <= 0) {
        throw new Error('Manjkajo obvezni podatki ali pa je znesek neveljaven.')
      }
      if ((input.type === 'income' || input.type === 'expense') && (!input.category || !input.account)) {
        throw new Error('Pri prihodku ali odhodku sta kategorija in račun obvezna.')
      }
      if (input.type === 'transfer' && (!input.fromAccount || !input.toAccount || input.fromAccount === input.toAccount)) {
        throw new Error('Prenos potrebuje različna izvorni in ciljni račun.')
      }
      if (input.type === 'investment') {
        if (!input.investmentSource || !input.asset || !input.toAccount) {
          throw new Error('Naložba potrebuje vir, instrument in portfolio.')
        }
        if (input.investmentSource !== 'saveback' && !input.fromAccount) {
          throw new Error('Ta vrsta naložbe potrebuje izvorni račun.')
        }
      }

      const category = input.type === 'transfer' ? categoryFor('transfer') : input.type === 'investment' ? categoryFor('investment') : input.category ?? ''
      const account = input.type === 'transfer'
        ? input.fromAccount ?? ''
        : input.type === 'investment'
          ? input.investmentSource === 'saveback' ? input.toAccount ?? '' : input.fromAccount ?? ''
          : input.account ?? ''
      const saved = await createTransaction({
        date: input.date,
        type: input.type,
        category,
        account,
        fromAccount: input.investmentSource === 'saveback' ? '' : input.fromAccount,
        toAccount: input.toAccount,
        investmentSource: input.investmentSource,
        asset: input.asset,
        quantity: input.quantity,
        unitPrice: input.unitPrice,
        fee: input.fee,
        note: input.note ?? '',
        amount: input.amount,
        currency: profile.value.defaultCurrency,
        source: input.source ?? 'web',
      })
      return { id: saved.id, status: 'created' }
    },
  }, { signal: lifecycle.signal })).catch(() => undefined)

  return () => lifecycle.abort()
}
