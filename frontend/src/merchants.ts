// Finds the shop or venue in a hand-written note. No Vue, no network. Notes are
// never changed; every merchant lists the spellings it joined, so a wrong match can
// be seen. What was bought (lunch, fuel, phone) is not a merchant: categories
// already answer that.
import { expenseCategoryAmounts, expenseInCategory, roundCents } from './finance'
import type { Transaction } from './types'

// Name shown on screen and the words that identify it, in the form returned by words().
// Add your own shops and venues here.
const known: [string, ...string[]][] = [
  // Shops
  ['Spar', 'spar', 'interspar'], ['Hofer', 'hofer'], ['Lidl', 'lidl'], ['Mercator', 'mercator', 'merkator'],
  ['Eurospin', 'eurospin'], ['Tuš', 'tus'], ['Jager', 'jager'], ['Leclerc', 'leclerc'], ['Plodine', 'plodine'],
  ['Coop', 'coop'], ['Billa', 'billa'], ['Konzum', 'konzum'], ['Kaufland', 'kaufland'], ['dm', 'dm'], ['Müller', 'muller', 'muler'],
  ['Petrol', 'petrol'], ['OMV', 'omv'], ['Merkur', 'merkur'], ['Bauhaus', 'bauhaus'], ['OBI', 'obi'],
  ['IKEA', 'ikea'], ['JYSK', 'jysk'], ['KiK', 'kik'], ['TEDi', 'tedi'], ['H&M', 'hm'], ['Zara', 'zara'], ['Primark', 'primark'],
  ['Hervis', 'hervis'], ['Decathlon', 'decathlon'], ['Big Bang', 'big bang'], ['Amazon', 'amazon'], ['Temu', 'temu'], ['Vitapur', 'vitapur'],
  // Food and drinks
  ['McDonald’s', 'mcdonalds', 'mcdonald', 'mek'], ['Burger King', 'burger king'], ['KFC', 'kfc'], ['Subway', 'subway'],
  ['Wolt', 'wolt'], ['Mlinar', 'mlinar'],
]
// A note with one of these words names a venue, even when it is not listed above.
const venueWords = ['bar', 'pub', 'bistro', 'kavarna', 'gostilna', 'gostisce', 'restavracija', 'picerija', 'pizzeria', 'slascicarna', 'okrepcevalnica']
// Older imports added their source to the note, e.g. "Lidl [Excel MAY!B2]".
const withoutSource = (note: string) => note.replace(/\s*\[[^\]]*\]\s*$/, '').trim()

export const words = (note: string) => withoutSource(note).toLowerCase().normalize('NFD').replace(/[\u0300-\u036f&'’.]/g, '').replace(/đ/g, 'd').replace(/[^\p{L}\p{N}]+/gu, ' ').trim()

// At most one typing mistake: a missing, extra, wrong or swapped letter. The first
// letter has to match, otherwise Servis would become Hervis. A wrong letter counts
// only in longer words, otherwise Malta would become Malca.
export const similar = (a: string, b: string) => {
  if (a === b) return true
  if (a[0] !== b[0] || Math.abs(a.length - b.length) > 1 || Math.max(a.length, b.length) < 5) return false
  if (a.replace(/\D/g, '') !== b.replace(/\D/g, '')) return false
  let start = 0
  while (start < a.length && a[start] === b[start]) start++
  const [restA, restB] = [a.slice(start), b.slice(start)]
  return (a.length > 5 && restA.slice(1) === restB.slice(1)) || restA.slice(1) === restB || restA === restB.slice(1)
    || (restA[0] === restB[1] && restA[1] === restB[0] && restA.slice(2) === restB.slice(2))
}

const findName = (text: string, matches: (word: string, alias: string) => boolean) =>
  known.find(([, ...aliases]) => aliases.some((alias) => alias.includes(' ')
    ? ` ${text} `.includes(` ${alias} `)
    : text.split(' ').some((word) => matches(word, alias))))?.[0]

const found = new Map<string, string>()

// Name of the shop or venue; empty when the note does not name one.
export const merchantOf = (note: string): string => {
  let name = found.get(note)
  if (name === undefined) {
    const text = words(note)
    name = findName(text, (word, alias) => word === alias) ?? findName(text, similar)
      ?? (text.includes(' ') && text.split(' ').some((word) => venueWords.includes(word))
        ? withoutSource(note).replace(/\s+/g, ' ').toLowerCase().replace(/^./u, (first) => first.toUpperCase()) : '')
    found.set(note, name)
  }
  return name
}

export type MerchantTotal = { name: string; amount: number; count: number; notes: string[] }

export const inCategory = (item: Transaction, category: string) =>
  item.type === 'expense' && (!category || expenseCategoryAmounts(item).some((part) => part.category === category))

// Expenses without a known merchant are one row with an empty name.
export const merchantTotals = (items: Transaction[], category = ''): MerchantTotal[] => {
  const totals = new Map<string, { amount: number; count: number; spellings: Map<string, number> }>()
  for (const item of items) {
    if (!inCategory(item, category)) continue
    const name = merchantOf(item.note)
    const total = totals.get(name) ?? { amount: 0, count: 0, spellings: new Map<string, number>() }
    total.amount = roundCents(total.amount + expenseInCategory(item, category))
    total.count++
    const note = withoutSource(item.note)
    total.spellings.set(note, (total.spellings.get(note) ?? 0) + 1)
    totals.set(name, total)
  }
  return [...totals].map(([name, { amount, count, spellings }]) => {
    const notes = [...spellings].sort((a, b) => b[1] - a[1]).map(([note]) => note)
      .filter((note, index, all) => all.findIndex((other) => other.toLowerCase() === note.toLowerCase()) === index)
    return { name, amount, count, notes }
  }).sort((a, b) => b.amount - a.amount || b.count - a.count)
}
