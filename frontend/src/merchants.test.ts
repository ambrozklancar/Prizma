import { describe, expect, it } from 'vitest'
import { inCategory, merchantOf, merchantTotals, similar } from './merchants'
import type { Transaction } from './types'

let id = 0
const expense = (note: string, amount = 10, values: Partial<Transaction> = {}): Transaction => ({ id: ++id, date: '2026-12-10', type: 'expense', category: 'Hrana', account: 'OTP', note, amount, currency: 'EUR', source: 'web', ...values })

describe('merchants from notes', () => {
  it.each([
    ['Lidl', ['Lidl', 'lidl ', 'Lidl malca', 'Lidl [Excel MAY!B2]']],
    ['Spar', ['Špar', 'Spar', 'Interspar', 'malca spar']],
    ['Hofer', ['Hofer', 'Hoffer', 'Hofr']],
    ['Mercator', ['merkator', 'Mercatr', 'mercaotr']],
    ['McDonald’s', ['Mek', 'Mek malca', 'McDonald’s']],
  ])('finds %s', (name, notes) => {
    for (const note of notes) expect(merchantOf(note)).toBe(name)
  })
  it.each(['', 'Malca', 'Bencin', 'Dizel 50l', 'Telefon', 'Trgovina', 'Avtomat', 'Servis', 'Malta', 'Darilo', 'Spotify', 'Bar'])('does not take "%s" for a merchant', (note) => {
    expect(merchantOf(note)).toBe('')
  })
  it('takes a note with a venue word as the name of the venue', () => {
    expect([merchantOf('Zeleni bar'), merchantOf('zeleni  Bar [Excel MAY!B2]'), merchantOf('Kavarna Center')]).toEqual(['Zeleni bar', 'Zeleni bar', 'Kavarna center'])
  })
  it('allows one typing mistake in longer words only', () => {
    expect([similar('merkur', 'merkator'), similar('kino', 'kik'), similar('servis', 'hervis'), similar('hofer', 'hoffer')]).toEqual([false, false, false, true])
  })
  it('counts only the own cost and only the part in the selected category', () => {
    const items = [
      expense('Lidl', 100, { sharedExpense: true, reimbursementAmount: 40, categorySplits: [{ category: 'Hrana', amount: 45 }, { category: 'Dom', amount: 15 }] }),
      expense('lidl', 5), expense('Malca', 7), expense('', 3), expense('Plača', 900, { type: 'income' }),
    ]
    expect(merchantTotals(items)).toMatchObject([{ name: 'Lidl', amount: 65, count: 2, notes: ['Lidl'] }, { name: '', amount: 10, count: 2 }])
    expect(merchantTotals(items, 'Dom')).toMatchObject([{ name: 'Lidl', amount: 15, count: 1 }])
    expect(inCategory(items[4], '')).toBe(false)
  })
})
