import { describe, expect, it } from 'vitest'
import { transactionsCSV } from './csvExport'
import { detectKind, parseCSV } from './csvImport'
import type { Transaction } from './types'

const transaction = (values: Partial<Transaction>): Transaction => ({ id: 1, date: '2026-12-10', type: 'expense', category: 'Hrana', account: 'OTP', note: '', amount: 10, currency: 'EUR', source: 'web', ...values })
const read = (values: Partial<Transaction>) => parseCSV(transactionsCSV([transaction(values)]))[0].values

describe('transactionsCSV', () => {
  it('starts with a BOM and writes decimal commas', () => {
    const source = transactionsCSV([transaction({ amount: 1234.5 })])
    expect(source.startsWith('\uFEFFDatum;Vrsta;Opomba;')).toBe(true)
    expect(source).toContain(';1234,50;')
  })
  it('keeps separators, quotes and line breaks in a note', () => {
    expect(read({ note: 'a;"b"\nc' }).opomba).toBe('a;"b"\nc')
  })
  it('does not let Excel run a note as a formula', () => {
    expect(read({ note: '=HYPERLINK("http://x")' }).opomba).toBe('\'=HYPERLINK("http://x")')
  })
  it('writes the own cost and the parts of a shared expense', () => {
    expect(read({ amount: 100, sharedExpense: true, reimbursementAmount: 40, categorySplits: [{ category: 'Hrana', amount: 45 }, { category: 'Gorivo', amount: 15 }] }))
      .toMatchObject({ znesek: '100,00', 'prejeto nazaj': '40,00', 'moj strosek': '60,00', 'razclenjene kategorije': 'Hrana 45,00 | Gorivo 15,00' })
  })
  it('writes both accounts and small quantities of an investment', () => {
    expect(read({ type: 'investment', account: 'OTP', fromAccount: 'OTP', toAccount: 'Portfelj', asset: 'ETF', investmentSource: 'manual', quantity: 0.0000005, unitPrice: 120, fee: 1 }))
      .toMatchObject({ racun: '', 'iz racuna': 'OTP', 'na racun': 'Portfelj', 'stevilo enot': '0,0000005', 'cena enote': '120', provizija: '1,00', 'moj strosek': '' })
  })
  it('is refused by the import, which would double the records', () => {
    expect(() => detectKind('prizma.csv', parseCSV(transactionsCSV([transaction({})])))).toThrow('je izvoz iz aplikacije')
  })
})