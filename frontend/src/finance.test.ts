import { describe, expect, it } from 'vitest'
import { accountImpact, actualExpense, assetFacts, averageMonthlyInvestment, axisTicks, axisTop, changePercent, debtBalances, expenseCategoryTotals, filterTransactions, fuelExpense, fuelKind, isValidDate, netWorthHistory, nextRecurringDate, parseAmount, parseDecimal, portfolioAssets, portfolioSummary, projectedValue, recurringTotals, runningTotals, spendingComparison, spendingMonths, todayLocal, transactionTotals, transactionTrend, transactionYears } from './finance'
import type { Account, Asset, RecurringTransaction, Transaction } from './types'

let id = 0
const transaction = (values: Partial<Transaction>): Transaction => ({ id: ++id, date: '2026-12-10', type: 'expense', category: 'Hrana', account: 'OTP', note: '', amount: 10, currency: 'EUR', source: 'web', ...values })
const asset = (values: Partial<Asset>): Asset => ({ id: ++id, name: 'ETF', symbol: '', isin: '', currency: 'EUR', active: true, ...values })
const recurring = (values: Partial<RecurringTransaction>): RecurringTransaction => ({ id: ++id, name: 'Najem', type: 'expense', amount: 100, dayOfMonth: 15, category: 'Dom', account: 'OTP', active: true, startMonth: '2026-01', ...values })
const noFilter = { year: '2026', month: '', category: '', type: '', account: '', search: '' } as const

describe('dates and numbers', () => {
  it('uses the local calendar day', () => {
    expect(todayLocal(new Date(2026, 11, 29, 0, 30))).toBe('2026-12-29')
  })
  it('offers the years with transactions, the current and the chosen year', () => {
    const items = ['2024-05-01', '2026-01-01', '2024-07-01'].map((date) => transaction({ date }))
    expect(transactionYears(items, '2022', new Date(2027, 0, 1))).toEqual(['2027', '2026', '2024', '2022'])
    expect(transactionYears([], '', new Date(2027, 0, 1))).toEqual(['2027'])
  })
  it('rejects dates that do not exist', () => {
    expect(isValidDate('2026-02-28')).toBe(true)
    expect(isValidDate('2026-02-31')).toBe(false)
    expect(isValidDate('31.12.2026')).toBe(false)
  })
  it('reads both decimal notations', () => {
    expect(parseDecimal('1.234,50')).toBe(1234.5)
    expect(parseDecimal('1,234.50')).toBe(1234.5)
    expect(parseDecimal('1,439')).toBe(1.439)
    expect(parseDecimal('')).toBeNaN()
  })
  it('does not guess ambiguous thousands in amounts', () => {
    expect(parseAmount('1.000')).toBeNaN()
    expect(parseAmount('-12,500')).toBeNaN()
    expect(parseAmount('1000')).toBe(1000)
    expect(parseAmount('-12,50')).toBe(-12.5)
  })
})

describe('shared and split expenses', () => {
  const shared = transaction({ amount: 100, sharedExpense: true, reimbursementAmount: 40, category: 'Hrana', categorySplits: [{ category: 'Hrana', amount: 45 }, { category: 'Gorivo', amount: 15 }] })

  it('does not reduce the splits by the reimbursement again', () => {
    expect(actualExpense(shared)).toBe(60)
    expect(expenseCategoryTotals([shared], []).map(({ name, amount }) => [name, amount])).toEqual([['Hrana', 45], ['Gorivo', 15]])
  })
  it('counts only the matching part when a category is filtered', () => {
    const found = filterTransactions([shared, transaction({ category: 'Dom' })], { ...noFilter, category: 'Gorivo' })
    expect(found).toHaveLength(1)
    expect(transactionTotals(found, 'Gorivo').expenses).toBe(15)
    expect(expenseCategoryTotals(found, [], 'Gorivo')).toHaveLength(1)
  })
  it('sums money without floating point leftovers', () => {
    expect(transactionTotals([transaction({ amount: 0.1 }), transaction({ amount: 0.2 })]).expenses).toBe(0.3)
  })
})

describe('trend', () => {
  const months = Array.from({ length: 12 }, (_, index) => ({ key: String(index), label: String(index) }))
  it('puts records into months and weeks', () => {
    const items = [transaction({ date: '2026-03-31', amount: 5 }), transaction({ date: '2026-03-01', type: 'income', amount: 10 })]
    expect(transactionTrend(items, months, false)[2]).toMatchObject({ income: 10, expenses: 5, netCashFlow: 5, savingsRate: 50 })
    const weeks = transactionTrend(items, months.slice(0, 5), true)
    expect([weeks[0].income, weeks[4].expenses]).toEqual([10, 5])
  })
  it('is empty for transfers only', () => {
    expect(transactionTrend([transaction({ type: 'transfer' })], months, false)).toEqual([])
  })
})

describe('running totals of a month', () => {
  const days = [{ key: '2026-12-02', income: 0, expenses: 0.1 }, { key: '2026-12-04', income: 100, expenses: 0.2 }]
  it('adds up every day until today', () => {
    const { daysInMonth, totals } = runningTotals(days, new Date(2026, 11, 5))
    expect(daysInMonth).toBe(31)
    expect(totals.map((item) => [item.day, item.income, item.expenses])).toEqual([[1, 0, 0], [2, 0, 0.1], [3, 0, 0.1], [4, 100, 0.3], [5, 100, 0.3]])
  })
  it('covers a whole past month and records dated in the future', () => {
    expect(runningTotals(days, new Date(2027, 0, 3)).totals).toHaveLength(31)
    expect(runningTotals(days, new Date(2026, 11, 3)).totals).toHaveLength(4)
    expect(runningTotals([{ key: '2028-02-01', income: 1, expenses: 0 }], new Date(2028, 2, 1)).totals).toHaveLength(29)
  })
})

describe('fuel', () => {
  it('counts what the user really paid', () => {
    expect(fuelExpense(transaction({ category: 'Gorivo', amount: 60, sharedExpense: true, reimbursementAmount: 20 }))).toBe(40)
    expect(fuelExpense(transaction({ note: 'Petrol', amount: 50, categorySplits: [{ category: 'Dizel', amount: 35 }, { category: 'Hrana', amount: 15 }] }))).toBe(35)
    expect(fuelExpense(transaction({ category: 'Hrana' }))).toBeUndefined()
    expect(fuelExpense(transaction({ type: 'income', category: 'Gorivo' }))).toBeUndefined()
  })
  it('recognises diesel', () => {
    expect(fuelKind(transaction({ note: 'dizl' }))).toBe('diesel')
    expect(fuelKind(transaction({ category: 'Gorivo' }))).toBe('petrol95')
  })
})

describe('portfolio', () => {
  const buy = (name: string, amount: number, values: Partial<Transaction> = {}) => transaction({ type: 'investment', asset: name, amount, ...values })

  it('keeps instruments without a confirmed value in the total', () => {
    const investments = [buy('A', 100), buy('B', 300)]
    const facts = [asset({ name: 'A', currentValue: 150 }), asset({ name: 'B' })].map((item) => assetFacts(item, investments))
    expect(portfolioSummary(facts, 400)).toEqual({ valuation: 'partial', value: 450, cost: 400, gain: undefined })
  })
  it('shows the gain only when everything is valued', () => {
    const facts = [assetFacts(asset({ name: 'A', currentValue: 150 }), [buy('A', 100)])]
    expect(portfolioSummary(facts, 100)).toEqual({ valuation: 'complete', value: 150, cost: 100, gain: 50 })
  })
  it('falls back to the recorded balance without valuations', () => {
    expect(portfolioSummary([assetFacts(asset({ name: 'A' }), [buy('A', 100)])], 120)).toEqual({ valuation: 'none', value: 120, cost: 100 })
  })
  it('ignores purchases without a price in the average', () => {
    expect(assetFacts(asset({ name: 'A' }), [buy('A', 100, { quantity: 10, unitPrice: 10 }), buy('A', 50, { quantity: 5 })])).toMatchObject({ units: 15, averagePrice: 10, invested: 150 })
  })
  it('lists imported instruments once and hides an unused catalogue', () => {
    const names = portfolioAssets([asset({ name: 'A' }), asset({ name: 'Katalog', catalogOnly: true })], [buy('X', 1), buy('X', 2)]).map((item) => item.name)
    expect(names).toEqual(['A', 'X'])
  })
  it('averages six months including the current one', () => {
    const now = new Date(2026, 11, 29)
    expect(averageMonthlyInvestment([buy('A', 60, { date: '2026-07-01' }), buy('A', 60, { date: '2026-06-30' }), buy('A', 60, { date: '2026-12-30' })], 6, now)).toBe(10)
  })
  it('projects the value', () => {
    expect(projectedValue(100, 10, 1, 0)).toBe(220)
    expect(projectedValue(100, 0, 2, 0.1)).toBeCloseTo(121)
    expect(projectedValue(102, 0, 1, 0, true)).toBeCloseTo(100)
  })
})

describe('recurring', () => {
  const now = new Date(2026, 11, 29)
  const next = (values: Partial<RecurringTransaction>, date = now) => {
    const result = nextRecurringDate(recurring(values), date)
    return typeof result === 'string' ? result : todayLocal(result)
  }
  it('finds the next date', () => {
    expect(next({ dayOfMonth: 15 })).toBe('2027-01-15')
    expect(next({ dayOfMonth: 31 })).toBe('2026-12-31')
    expect(next({ dayOfMonth: 31, lastGeneratedMonth: '2026-12' })).toBe('2027-01-31')
    expect(next({ dayOfMonth: 31, startMonth: '2027-02' })).toBe('2027-02-28')
    expect(next({ dayOfMonth: 31 }, new Date(2027, 0, 31))).toBe('2027-01-31')
    expect(next({ dayOfMonth: 15, endMonth: '2026-12' })).toBe('finished')
    expect(next({ active: false })).toBe('paused')
  })
  it('totals only active entries', () => {
    expect(recurringTotals([recurring({ amount: 30 }), recurring({ type: 'income', amount: 100 }), recurring({ amount: 500, active: false })])).toEqual({ income: 100, expenses: 30, investments: 0, net: 70 })
  })
})

it('nets debts per person', () => {
  const debt = (person: string, amount: number) => ({ id: ++id, person, amount, note: '', date: '2026-01-01', currency: 'EUR' })
  expect(debtBalances([debt('Žan', 0.1), debt('Ana', 5), debt('Žan', 0.2)])).toEqual([{ person: 'Ana', amount: 5 }, { person: 'Žan', amount: 0.3 }])
})

describe('comparison with previous months', () => {
  const spent = (date: string, amount: number, category = 'Hrana') => transaction({ date, amount, category })

  it('averages a finished month over the tracked months before it', () => {
    const items = [spent('2026-08-31', 100), spent('2026-09-01', 200), spent('2026-09-02', 60, 'Dom'), spent('2026-11-05', 300)]
    // October has no expenses and is not counted; 'Dom' counts as 0 in August.
    expect(spendingComparison(items, '2026-11', new Date(2026, 11, 30))).toEqual({ months: 2, throughDay: undefined, average: 180, categories: { Hrana: 150, Dom: 30 } })
  })
  it('compares the current month with the same days of previous months', () => {
    const items = [spent('2026-10-05', 40), spent('2026-10-20', 500), spent('2026-11-10', 60), spent('2026-12-01', 80)]
    expect(spendingComparison(items, '2026-12', new Date(2026, 11, 10))).toMatchObject({ months: 2, throughDay: 10, average: 50 })
    // A record dated later in the month moves the comparison with it.
    expect(spendingComparison([...items, spent('2026-12-20', 1)], '2026-12', new Date(2026, 11, 10))).toMatchObject({ throughDay: 20, average: 300 })
    expect(spendingComparison(items, '2026-12', new Date(2026, 11, 31))?.throughDay).toBeUndefined()
  })
  it('looks back at most six months and over the new year', () => {
    const items = [spent('2026-01-05', 900), spent('2025-12-05', 10), spent('2025-08-05', 30), spent('2025-07-31', 5000)]
    expect(spendingComparison(items, '2026-02', new Date(2026, 5, 1))).toMatchObject({ months: 3, average: 313.33 })
  })
  it('is not shown without two earlier months, for a year or for the future', () => {
    const items = [spent('2026-11-01', 10), spent('2026-10-01', 10)]
    expect(spendingComparison(items, '2026-11', new Date(2026, 11, 1))).toBeNull()
    expect(spendingComparison(items, '2026', new Date(2026, 11, 1))).toBeNull()
    expect(spendingComparison(items, '2027-01', new Date(2026, 11, 1))).toBeNull()
  })
  it('gives whole percents', () => {
    expect([changePercent(138, 100), changePercent(62, 100), changePercent(99.9, 100), changePercent(5, 0), changePercent(5, undefined)]).toEqual([38, -38, 0, undefined, undefined])
  })
})

describe('net worth over time', () => {
  const account = (values: Partial<Account>): Account => ({ id: ++id, name: 'OTP', type: 'bank', currency: 'EUR', balance: 0, openingBalance: 0, trackingFrom: '', active: true, order: 1, ...values })
  const now = new Date(2026, 11, 30)

  it('follows the same impact rules as the backend', () => {
    const shared = transaction({ amount: 100, sharedExpense: true, reimbursementAmount: 40, reimbursementAccount: 'Gotovina' })
    expect([accountImpact(shared, 'OTP'), accountImpact(shared, 'Gotovina')]).toEqual([-100, 40])
    const purchase = transaction({ type: 'investment', account: 'OTP', fromAccount: 'OTP', toAccount: 'Portfelj', amount: 50, fee: 1 })
    expect([accountImpact(purchase, 'OTP'), accountImpact(purchase, 'Portfelj')]).toEqual([-51, 50])
    expect(accountImpact(transaction({ type: 'transfer', fromAccount: 'A', toAccount: 'B', amount: 5 }), 'B')).toBe(5)
  })
  it('adds up months and ends with the current balance', () => {
    const items = [transaction({ date: '2026-10-31', type: 'income', amount: 1000 }), transaction({ date: '2026-12-02', amount: 200 })]
    expect(netWorthHistory([account({ openingBalance: 500, balance: 1300 })], items, now)).toEqual([
      { key: '2026-09', amount: 500, estimated: false }, { key: '2026-10', amount: 1500, estimated: false },
      { key: '2026-11', amount: 1500, estimated: false }, { key: '2026-12', amount: 1300, estimated: false },
    ])
  })
  it('works out months before a reconciliation backwards', () => {
    const items = [transaction({ date: '2026-10-10', amount: 100 }), transaction({ date: '2026-11-14', amount: 30 }), transaction({ date: '2026-11-15', amount: 20 })]
    // 1000 was confirmed on 15 November, before that day's record.
    const points = netWorthHistory([account({ openingBalance: 1000, trackingFrom: '2026-11-15', balance: 980 })], items, now)
    expect(points.map((item) => [item.key, item.amount, item.estimated])).toEqual([
      ['2026-09', 1130, true], ['2026-10', 1030, true], ['2026-11', 980, false], ['2026-12', 980, false],
    ])
  })
  it('is not changed by a transfer and is empty without records', () => {
    const accounts = [account({ name: 'A', openingBalance: 100, balance: 60 }), account({ name: 'B', balance: 40 })]
    const points = netWorthHistory(accounts, [transaction({ date: '2026-12-01', type: 'transfer', account: 'A', fromAccount: 'A', toAccount: 'B', amount: 40 })], now)
    expect(points.map((item) => item.amount)).toEqual([100, 100])
    expect(netWorthHistory(accounts, [], now)).toEqual([])
  })
  it('uses round axis values that cover the data', () => {
    for (const values of [[0, 0], [100, 100], [-250, 900], [48210.55, 51302], [12, 13], [999999, 1200000]]) {
      const ticks = axisTicks(values)
      expect(ticks[0]).toBeLessThanOrEqual(Math.min(...values))
      expect(ticks.at(-1)).toBeGreaterThanOrEqual(Math.max(...values))
      expect(new Set(ticks.map(Math.round)).size).toBe(5)
    }
    expect(axisTicks([48210.55, 51302])).toEqual([48000, 49000, 50000, 51000, 52000])
  })
})

describe('spending by month', () => {
  const now = new Date(2026, 11, 30)
  const all = (item: Transaction) => actualExpense(item)

  it('shows the last 12 months for a recent month and the whole year for an older one', () => {
    const march = new Date(2027, 2, 5)
    const keys = (period: string) => spendingMonths([], all, period, march).months.map((item) => item.key)
    expect([keys('2026-04')[0], keys('2026-04').at(-1)]).toEqual(['2026-04', '2027-03'])
    expect(keys('2027-01')).toEqual(keys('2026-04'))
    expect([keys('2026-02')[0], keys('2026-02').at(-1)]).toEqual(['2026-01', '2026-12'])
    expect([keys('2025')[0], keys('2025').at(-1)]).toEqual(['2025-01', '2025-12'])
  })
  it('averages complete tracked months and counts a month without the category as 0', () => {
    const items = [
      transaction({ date: '2026-09-03', category: 'Hrana', amount: 60 }), transaction({ date: '2026-10-03', category: 'Hrana', amount: 30 }),
      transaction({ date: '2026-11-03', category: 'Dom', amount: 500 }), transaction({ date: '2026-12-03', category: 'Hrana', amount: 900 }),
      transaction({ date: '2026-08-03', type: 'income', category: 'Plača', amount: 2000 }),
    ]
    const result = spendingMonths(items, (item) => item.category === 'Hrana' ? item.amount : 0, '2026-12', now)
    expect(result.average).toBe(30)
    expect(result.months.slice(-4).map((item) => item.amount)).toEqual([60, 30, 0, 900])
  })
  it('has no average from a single complete month', () => {
    expect(spendingMonths([transaction({ date: '2026-11-03' })], all, '2026-12', now).average).toBeUndefined()
  })
  it('rounds the axis up', () => {
    expect([axisTop([1730]), axisTop([0]), axisTop([400])]).toEqual([2000, 4, 400])
  })
})
