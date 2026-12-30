// Pure calculation rules. No Vue, no network: every rule here has a test in
// finance.test.ts.
import type { Account, Asset, Category, CategorySplit, CategoryTotal, DebtEntry, FuelPrice, MonthSummary, RecurringTransaction, Transaction, TransactionType } from './types'

const pad = (value: number) => String(value).padStart(2, '0')

// Local calendar date. toISOString() would return yesterday shortly after midnight.
export const todayLocal = (now = new Date()) => `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`
export const currentMonth = (now = new Date()) => todayLocal(now).slice(0, 7)
export const currentYear = (now = new Date()) => String(now.getFullYear())

// Years to choose from: those with transactions, the current one and the chosen one.
export const transactionYears = (items: Transaction[], chosen = '', now = new Date()): string[] =>
  [...new Set([currentYear(now), chosen, ...items.map((item) => item.date.slice(0, 4))])].filter((year) => /^\d{4}$/.test(year)).sort().reverse()

export const isValidDate = (value: string) => {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  if (!match) return false
  const [year, month, day] = [Number(match[1]), Number(match[2]), Number(match[3])]
  const date = new Date(Date.UTC(year, month - 1, day))
  return date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day
}

export const roundCents = (value: number) => {
  const rounded = Math.round((value + Number.EPSILON * Math.sign(value)) * 100) / 100
  return rounded === 0 ? 0 : rounded
}
export const sumMoney = (values: number[]) => roundCents(values.reduce((sum, value) => sum + value, 0))

// Accepts 1234,50 · 1234.50 · 1.234,50 · 1,234.50.
export const parseDecimal = (value: unknown): number => {
  if (typeof value === 'number') return value
  let text = String(value ?? '').trim().replace(/\s/g, '')
  if (!text) return NaN
  if (text.includes(',') && text.includes('.')) {
    text = text.lastIndexOf(',') > text.lastIndexOf('.') ? text.replace(/\./g, '').replace(',', '.') : text.replace(/,/g, '')
  } else text = text.replace(',', '.')
  return Number(text)
}

// "1.000" may mean one or one thousand. For money it is rejected instead of guessed.
export const parseAmount = (value: unknown): number =>
  /^[+-]?[1-9]\d{0,2}(?:[.,]\d{3})+$/.test(String(value ?? '').trim()) ? NaN : parseDecimal(value)

export const byNewest = (a: Transaction, b: Transaction) => b.date.localeCompare(a.date) || b.id - a.id

export const actualExpense = (item: Transaction) =>
  item.type === 'expense' && item.sharedExpense ? roundCents(item.amount - (item.reimbursementAmount ?? 0)) : item.amount

// Splits divide the user's own cost, so together they already equal
// actualExpense and are used exactly as entered.
export const expenseCategoryAmounts = (item: Transaction): CategorySplit[] =>
  item.type === 'expense' && item.categorySplits?.length
    ? item.categorySplits.map(({ category, amount }) => ({ category, amount }))
    : [{ category: item.category, amount: actualExpense(item) }]

export type TransactionFilter = { year: string; month: string; category: string; type: '' | TransactionType; account: string; search: string }

export const filterTransactions = (items: Transaction[], filter: TransactionFilter) => {
  if (!/^\d{4}$/.test(filter.year)) return []
  const query = filter.search.trim().toLowerCase()
  const period = `${filter.year}-${filter.month}`
  return items.filter((item) => {
    if (!item.date.startsWith(period)) return false
    const splitCategories = (item.categorySplits ?? []).map((split) => split.category)
    if (filter.category && item.category !== filter.category && !splitCategories.includes(filter.category)) return false
    if (filter.type && item.type !== filter.type) return false
    if (filter.account && ![item.account, item.fromAccount, item.toAccount, item.reimbursementAccount].includes(filter.account)) return false
    return !query || [item.note, item.category, item.account, item.fromAccount, item.toAccount, item.asset, ...splitCategories].join(' ').toLowerCase().includes(query)
  }).sort(byNewest)
}

// With a category filter only the part of a split expense in that category counts.
export const expenseInCategory = (item: Transaction, category = '') => category
  ? sumMoney(expenseCategoryAmounts(item).filter((part) => part.category === category).map((part) => part.amount))
  : actualExpense(item)

export const transactionTotals = (items: Transaction[], category = '') => {
  const income = items.filter((item) => item.type === 'income')
  const expenses = items.filter((item) => item.type === 'expense')
  const incomeSum = sumMoney(income.map((item) => item.amount))
  const expenseSum = sumMoney(expenses.map((item) => expenseInCategory(item, category)))
  return {
    income: incomeSum,
    incomeCount: income.length,
    expenses: expenseSum,
    expenseCount: expenses.length,
    investments: sumMoney(items.filter((item) => item.type === 'investment').map((item) => item.amount)),
    net: roundCents(incomeSum - expenseSum),
  }
}

// Months of a year, or weeks when a month is selected. Empty when there is nothing to draw.
export const transactionTrend = (items: Transaction[], buckets: { key: string; label: string }[], byWeek: boolean, category = ''): MonthSummary[] => {
  const result = buckets.map((bucket, index) => {
    const inBucket = items.filter((item) => (byWeek
      ? Math.min(4, Math.floor((Number(item.date.slice(8, 10)) - 1) / 7))
      : Number(item.date.slice(5, 7)) - 1) === index)
    const totals = transactionTotals(inBucket, category)
    return {
      ...bucket,
      income: totals.income,
      expenses: totals.expenses,
      investments: totals.investments,
      netCashFlow: totals.net,
      savingsRate: totals.income > 0 ? totals.net / totals.income * 100 : 0,
    }
  })
  return result.some((item) => item.income || item.expenses || item.investments) ? result : []
}

// Running totals for every day from the 1st, for a chart of a single month. The
// current month ends today, or on its last record when that is dated later.
export const runningTotals = (days: Pick<MonthSummary, 'key' | 'income' | 'expenses'>[], now = new Date()) => {
  const month = days[0]?.key.slice(0, 7) ?? currentMonth(now)
  const daysInMonth = new Date(Number(month.slice(0, 4)), Number(month.slice(5, 7)), 0).getDate()
  const lastRecord = Math.max(1, ...days.map((item) => Number(item.key.slice(8, 10))))
  const lastDay = month < currentMonth(now) ? daysInMonth : month === currentMonth(now) ? Math.max(now.getDate(), lastRecord) : lastRecord
  let [income, expenses] = [0, 0]
  const totals = Array.from({ length: lastDay }, (_, index) => {
    const key = `${month}-${pad(index + 1)}`
    for (const item of days) if (item.key === key) {
      income = roundCents(income + item.income)
      expenses = roundCents(expenses + item.expenses)
    }
    return { key, day: index + 1, income, expenses }
  })
  return { daysInMonth, totals }
}

export const expenseCategoryTotals = (items: Transaction[], categories: Category[], category = ''): CategoryTotal[] => {
  const totals = new Map<string, number>()
  for (const item of items) {
    if (item.type !== 'expense') continue
    for (const part of expenseCategoryAmounts(item)) {
      if (category && part.category !== category) continue
      totals.set(part.category, roundCents((totals.get(part.category) ?? 0) + part.amount))
    }
  }
  return [...totals]
    .map(([name, amount]) => ({ name, amount, color: categories.find((item) => item.name === name)?.color ?? '#94a3b8' }))
    .sort((a, b) => b.amount - a.amount)
}

// --- Comparison with previous months ------------------------------------------

export type SpendingComparison = { months: number; throughDay?: number; average: number; categories: Record<string, number> }

// Average spending of the previous months. Months without any expense were not
// tracked and are left out; a tracked month without a category counts as 0 for it.
// The current month is compared with the same days of the previous months,
// otherwise it would look cheap until its last day.
export const spendingComparison = (items: Transaction[], month: string, now = new Date(), window = 6): SpendingComparison | null => {
  if (!/^\d{4}-\d{2}$/.test(month) || month > currentMonth(now)) return null
  const [year, monthNumber] = month.split('-').map(Number)
  const expenses = items.filter((item) => item.type === 'expense')
  let throughDay: number | undefined
  if (month === currentMonth(now)) {
    const lastRecord = Math.max(0, ...expenses.filter((item) => item.date.startsWith(month)).map((item) => Number(item.date.slice(8, 10))))
    const day = Math.max(now.getDate(), lastRecord)
    if (day < new Date(year, monthNumber, 0).getDate()) throughDay = day
  }
  const previous = new Set(Array.from({ length: window }, (_, index) => currentMonth(new Date(year, monthNumber - 2 - index, 1))))
  const earlier = expenses.filter((item) => previous.has(item.date.slice(0, 7)))
  const months = new Set(earlier.map((item) => item.date.slice(0, 7))).size
  if (months < 2) return null
  const totals = expenseCategoryTotals(earlier.filter((item) => !throughDay || Number(item.date.slice(8, 10)) <= throughDay), [])
  return {
    months,
    throughDay,
    average: roundCents(sumMoney(totals.map((item) => item.amount)) / months),
    categories: Object.fromEntries(totals.map((item) => [item.name, roundCents(item.amount / months)])),
  }
}

// Whole percent above (+) or below (−) the average; undefined without an average.
export const changePercent = (amount: number, average: number | undefined) =>
  average && average > 0 ? Math.round((amount - average) / average * 100) || 0 : undefined

export type SpendingMonth = { key: string; amount: number }

// Bars of the spending page. A year shows its own months. A month shows the last
// 12 months when it is one of them, otherwise the months of its year, so the
// chart does not move when another bar is selected.
// The average covers complete months with at least one expense of any kind;
// a tracked month without the selected spending counts as 0.
export const spendingMonths = (items: Transaction[], amountOf: (item: Transaction) => number, period: string, now = new Date()): { months: SpendingMonth[]; average?: number } => {
  const current = currentMonth(now)
  const recent = Array.from({ length: 12 }, (_, index) => currentMonth(new Date(now.getFullYear(), now.getMonth() - 11 + index, 1)))
  const keys = recent.includes(period) ? recent : Array.from({ length: 12 }, (_, index) => `${period.slice(0, 4)}-${pad(index + 1)}`)
  const totals = new Map(keys.map((key) => [key, 0]))
  const tracked = new Set<string>()
  for (const item of items) {
    const key = item.date.slice(0, 7)
    if (item.type !== 'expense' || !totals.has(key)) continue
    if (key < current) tracked.add(key)
    totals.set(key, roundCents(totals.get(key)! + amountOf(item)))
  }
  return {
    months: [...totals].map(([key, amount]) => ({ key, amount })),
    average: tracked.size > 1 ? roundCents(sumMoney([...tracked].map((key) => totals.get(key)!)) / tracked.size) : undefined,
  }
}

// --- Net worth over time ---------------------------------------------------------

// Same rules as transactionImpact in backend/main.go.
export const accountImpact = (item: Transaction, account: string): number => {
  switch (item.type) {
    case 'income': return item.account === account ? item.amount : 0
    case 'expense': return (item.account === account ? -item.amount : 0)
      + (item.sharedExpense && item.reimbursementAccount === account ? item.reimbursementAmount ?? 0 : 0)
    case 'transfer':
      if (item.fromAccount === account) return -item.amount
      return item.toAccount === account ? item.amount : 0
    case 'investment':
      if (item.fromAccount === account) return -(item.amount + (item.fee ?? 0))
      return item.toAccount === account ? item.amount : 0
  }
}

export type NetWorthPoint = { key: string; amount: number; estimated: boolean }

// Net worth at the end of every month; the last point is the balance shown now.
// An account has a known balance from trackingFrom on. Earlier months are worked
// out backwards from that balance and the records, and are marked as estimated.
export const netWorthHistory = (accounts: Account[], items: Transaction[], now = new Date()): NetWorthPoint[] => {
  const current = currentMonth(now)
  const changes = accounts.map((account) => items
    .map((item) => ({ date: item.date, amount: accountImpact(item, account.name) }))
    .filter((change) => change.amount !== 0))
  const first = changes.flat().reduce((min, change) => change.date < min ? change.date : min, current).slice(0, 7)
  if (first >= current && !changes.flat().some((change) => change.date.slice(0, 7) === current)) return []
  const points: NetWorthPoint[] = []
  // The month before the first record is the starting point of the line.
  for (let date = new Date(Number(first.slice(0, 4)), Number(first.slice(5, 7)) - 2, 1); currentMonth(date) < current; date.setMonth(date.getMonth() + 1)) {
    const key = currentMonth(date)
    const end = `${key}-31`
    let estimated = false
    const balances = accounts.map((account, index) => {
      const from = account.trackingFrom
      if (from && from > end) {
        estimated = true
        return account.openingBalance - sumMoney(changes[index].filter((change) => change.date > end && change.date < from).map((change) => change.amount))
      }
      return account.openingBalance + sumMoney(changes[index].filter((change) => change.date >= from && change.date <= end).map((change) => change.amount))
    })
    points.push({ key, amount: sumMoney(balances), estimated })
  }
  return [...points, { key: current, amount: sumMoney(accounts.map((account) => account.balance)), estimated: false }]
}

// Top of an axis from 0, rounded up so that all four steps are easy to read (500, 1000, 1500 …).
export const axisTop = (values: number[]) => {
  const step = Math.max(...values, 4) / 4
  const magnitude = 10 ** Math.floor(Math.log10(step))
  return 4 * magnitude * ([1, 1.5, 2, 2.5, 3, 4, 5, 10].find((factor) => factor * magnitude >= step) ?? 10)
}

// Round axis values around the data. The axis does not start at 0, because
// monthly changes are small compared with the whole.
export const axisTicks = (values: number[], count = 4): number[] => {
  const [min, max] = [Math.min(...values), Math.max(...values)]
  const rough = Math.max((max - min) / count, Math.abs(max) / 100, 1)
  const magnitude = 10 ** Math.floor(Math.log10(rough))
  for (const factor of [1, 2, 5, 10, 20]) {
    const step = factor * magnitude
    const start = Math.floor(min / step) * step
    if (start + count * step >= max) return Array.from({ length: count + 1 }, (_, index) => start + index * step)
  }
  return [min, max]
}

export const debtBalances = (debts: DebtEntry[]) => {
  const people = [...new Set(debts.map((item) => item.person))].sort((a, b) => a.localeCompare(b, 'sl'))
  return people.map((person) => ({ person, amount: sumMoney(debts.filter((item) => item.person === person).map((item) => item.amount)) }))
}

// --- Fuel ---------------------------------------------------------------------

const fuelWords = /goriv|bencin|dizel|diesel|dizl|tank|nmb[\s-]*95/i

// What the user really paid for fuel, or undefined when the record is not a
// refuelling. A split with its own fuel category counts only that part.
export const fuelExpense = (item: Transaction): number | undefined => {
  if (item.type !== 'expense') return undefined
  const fuelParts = (item.categorySplits ?? []).filter((part) => fuelWords.test(part.category))
  if (fuelParts.length) return sumMoney(fuelParts.map((part) => part.amount))
  return fuelWords.test(`${item.note} ${item.category}`) ? actualExpense(item) : undefined
}

export const fuelKind = (item: Transaction): 'petrol95' | 'diesel' =>
  /dizel|diesel|dizl/i.test([item.note, item.category, ...(item.categorySplits ?? []).map((part) => part.category)].join(' ')) ? 'diesel' : 'petrol95'

// `prices` must be sorted from the newest to the oldest.
export const fuelPriceOn = (prices: FuelPrice[], date: string, kind: 'petrol95' | 'diesel') =>
  prices.find((item) => item.date <= date && item[kind] > 0)?.[kind]

// --- Investments ----------------------------------------------------------------

export type AssetFacts = { units: number; averagePrice: number; invested: number; value?: number; gain?: number }

export const assetFacts = (asset: Asset, investments: Transaction[]): AssetFacts => {
  const purchases = investments.filter((item) => item.type === 'investment' && item.asset === asset.name)
  const priced = purchases.filter((item) => (item.quantity ?? 0) > 0 && (item.unitPrice ?? 0) > 0)
  const pricedUnits = priced.reduce((sum, item) => sum + (item.quantity ?? 0), 0)
  const recordedAverage = pricedUnits > 0 ? priced.reduce((sum, item) => sum + (item.quantity ?? 0) * (item.unitPrice ?? 0), 0) / pricedUnits : 0
  const invested = asset.currentUnits && asset.averageBuyIn
    ? roundCents(asset.currentUnits * asset.averageBuyIn)
    : sumMoney(purchases.map((item) => item.amount))
  return {
    units: asset.currentUnits ?? purchases.reduce((sum, item) => sum + (item.quantity ?? 0), 0),
    averagePrice: asset.averageBuyIn ?? recordedAverage,
    invested,
    value: asset.currentValue ?? undefined,
    gain: asset.currentValue != null && invested > 0 ? roundCents(asset.currentValue - invested) : undefined,
  }
}

// Instruments the user holds: own ones, purchased catalogue ones and those that
// exist only as a name on an imported purchase.
export const portfolioAssets = (assets: Asset[], investments: Transaction[]): Asset[] => {
  const purchased = new Map(investments.filter((item) => item.asset).map((item) => [item.asset as string, item]))
  const known = assets.filter((asset) => !asset.catalogOnly || purchased.has(asset.name))
  const knownNames = new Set(known.map((asset) => asset.name))
  const imported = [...purchased].filter(([name]) => !knownNames.has(name)).map(([name, item], index): Asset => ({
    id: -(index + 1), name, symbol: '', isin: item.assetIsin ?? '', currency: item.currency, active: true, assetClass: item.assetClass,
  }))
  return [...known, ...imported]
}

export type PortfolioSummary = { valuation: 'complete' | 'partial' | 'none'; value: number; cost: number; gain?: number }

// An instrument without a confirmed value counts with its invested amount,
// otherwise valuing a single instrument would make the rest disappear.
export const portfolioSummary = (facts: AssetFacts[], recordedValue: number): PortfolioSummary => {
  const cost = sumMoney(facts.map((item) => item.invested))
  const valued = facts.filter((item) => item.value !== undefined).length
  if (!valued) return { valuation: 'none', value: recordedValue, cost }
  const value = sumMoney(facts.map((item) => item.value ?? item.invested))
  const complete = valued === facts.length
  const comparable = complete && facts.every((item) => item.invested > 0)
  return { valuation: complete ? 'complete' : 'partial', value, cost, gain: comparable ? roundCents(value - cost) : undefined }
}

export const averageMonthlyInvestment = (investments: Transaction[], months = 6, now = new Date()) => {
  const from = currentMonth(new Date(now.getFullYear(), now.getMonth() - months + 1, 1))
  const today = todayLocal(now)
  return roundCents(sumMoney(investments.filter((item) => item.date.slice(0, 7) >= from && item.date <= today).map((item) => item.amount)) / months)
}

const inflationRate = 0.02

export const projectedValue = (start: number, monthly: number, years: number, annualRate: number, inflationAdjusted = false) => {
  const months = years * 12
  const monthlyRate = Math.pow(1 + annualRate, 1 / 12) - 1
  const growth = Math.pow(1 + monthlyRate, months)
  const contributions = monthlyRate === 0 ? monthly * months : monthly * (growth - 1) / monthlyRate
  const nominal = start * growth + contributions
  return inflationAdjusted ? nominal / Math.pow(1 + inflationRate, years) : nominal
}

// --- Recurring --------------------------------------------------------------------

export const nextRecurringDate = (item: RecurringTransaction, now = new Date()): Date | 'paused' | 'finished' => {
  if (!item.active) return 'paused'
  const current = currentMonth(now)
  const dayIn = (year: number, month: number) => Math.min(item.dayOfMonth, new Date(year, month + 1, 0).getDate())
  let first = new Date(now.getFullYear(), now.getMonth(), 1)
  if (item.startMonth > current) first = new Date(Number(item.startMonth.slice(0, 4)), Number(item.startMonth.slice(5, 7)) - 1, 1)
  else if (now.getDate() > dayIn(first.getFullYear(), first.getMonth()) || item.lastGeneratedMonth === current) first = new Date(first.getFullYear(), first.getMonth() + 1, 1)
  if (item.endMonth && currentMonth(first) > item.endMonth) return 'finished'
  return new Date(first.getFullYear(), first.getMonth(), dayIn(first.getFullYear(), first.getMonth()))
}

export const recurringTotals = (items: RecurringTransaction[]) => {
  const total = (type: RecurringTransaction['type']) => sumMoney(items.filter((item) => item.active && item.type === type).map((item) => item.amount))
  const [income, expenses, investments] = [total('income'), total('expense'), total('investment')]
  return { income, expenses, investments, net: roundCents(income - expenses - investments) }
}
