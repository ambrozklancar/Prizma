import { describe, expect, it } from 'vitest'
import { checkCandidates, detectKind, parseCSV, readRecord, recordKind, type ImportContext, type ImportKind } from './csvImport'
import type { Account, Category, Transaction } from './types'

const account = (name: string, type: Account['type']): Account => ({ id: 1, name, type, currency: 'EUR', balance: 0, openingBalance: 0, trackingFrom: '', active: true, order: 0 })
const category = (name: string, type: Category['type']): Category => ({ id: 1, name, type, color: '#000000', active: true, order: 0, system: false })
const context: ImportContext = {
  accounts: [account('Gotovina', 'cash'), account('OTP', 'bank'), account('Portfelj', 'investment')],
  categories: [category('Hrana', 'expense'), category('Plača', 'income'), category('Naložbe', 'investment'), category('Prenos', 'transfer')],
  currency: 'EUR',
}
const read = (source: string, kind: ImportKind, use = context, existing: Transaction[] = []) =>
  checkCandidates(parseCSV(source).map((record) => ({ fileName: 'a.csv', row: record.row, transaction: readRecord(kind, record, use) })), existing, use)

describe('parseCSV', () => {
  it('handles a BOM, quotes, delimiters and the real line number', () => {
    const records = parseCSV('\uFEFFDatum;Opis\r\n2026-01-01;"a;""b""\nc"\r\n\r\n2026-01-02;d\r\n')
    expect(records).toEqual([
      { row: 2, values: { datum: '2026-01-01', opis: 'a;"b"\nc' } },
      { row: 5, values: { datum: '2026-01-02', opis: 'd' } },
    ])
  })
})

describe('detectKind', () => {
  const kind = (source: string, name = 'a.csv') => detectKind(name, parseCSV(source))
  it('recognises every format', () => {
    expect(kind('Datum;Vir;Znesek;Instrument\n1;2;3;4')).toBe('investment')
    expect(kind('Datum;Količina;Iz računa;Na račun\n1;2;3;4')).toBe('transfer')
    expect(kind('Datum;Kategorija;Količina;Opis;Račun\n1;2;-3;4;5')).toBe('expense')
    expect(kind('Datum;Kategorija;Količina;Opis;Račun\n1;2;3;4;5', 'spent.csv')).toBe('expense')
    expect(kind('Datum;Kategorija;Količina;Opis;Račun\n1;2;3;4;5', 'Odhodki 2026.csv')).toBe('expense')
    expect(kind('Datum;Kategorija;Količina;Opis;Račun\n1;2;-3;4;5', 'prihodki.csv')).toBe('income')
    expect(() => kind('a;b\n1;2')).toThrow('ne prepoznam')
  })
})

describe('recordKind', () => {
  const [spent, received] = parseCSV('Datum;Kategorija;Količina;Opis;Račun\n1;2;-3;4;5\n1;2;3;4;5')
  it('follows the sign of each row unless the file name decides', () => {
    expect([spent, received].map((item) => recordKind('expense', 'promet.csv', item))).toEqual(['expense', 'income'])
    expect([spent, received].map((item) => recordKind('expense', 'spent.csv', item))).toEqual(['expense', 'expense'])
    expect(recordKind('transfer', 'spent.csv', received)).toBe('transfer')
  })
})

describe('import rows', () => {
  const header = 'Datum;Kategorija;Količina;Opis;Račun\n'
  it('reads an expense', () => {
    const [row] = read(`${header}26.10.2026;Hrana;-12,50;Kosilo;OTP`, 'expense')
    expect(row).toMatchObject({ state: 'valid', row: 2, transaction: { date: '2026-10-26', amount: 12.5, account: 'OTP', externalId: 'csv:expense:2026-10-26t00:00:00|hrana|-12,50|kosilo|otp' } })
  })
  it('explains invalid rows', () => {
    const rows = read(`${header}31.2.2026;Hrana;1;;OTP\n2026-01-01;Hrana;1.000;;OTP\n2026-01-01;Neznano;1;;OTP\n2026-01-01;Hrana;1;;Nič\n2026-01-01;Hrana;0;;OTP\n2026-01-01;Hrana;1,2345;;OTP`, 'expense')
    expect(rows.map((item) => item.state)).toEqual(Array(6).fill('invalid'))
    expect(rows[0].message).toContain('datum')
    expect(rows[1].message).toContain('ni jasen')
    expect(rows[5].message).toContain('decimalni')
  })
  it('rejects a category of another type', () => {
    expect(read(`${header}2026-01-01;Plača;5;;OTP`, 'expense')[0]).toMatchObject({ state: 'invalid', message: expect.stringContaining('vrsti transakcije') })
  })
  it('finds duplicates among imported, manual and repeated rows', () => {
    const line = '2026-01-01;Hrana;5;Malica;OTP'
    expect(read(`${header}${line}\n${line}`, 'expense').map((item) => item.state)).toEqual(['valid', 'duplicate'])
    const saved = { id: 1, ...read(header + line, 'expense')[0].transaction! }
    expect(read(header + line, 'expense', context, [saved])[0].state).toBe('duplicate')
    expect(read(header + line, 'expense', context, [{ ...saved, externalId: undefined }])[0].state).toBe('duplicate')
  })
})

describe('investment accounts', () => {
  const source = 'Datum;Vir;Znesek;Instrument\n2026-01-01;Redni saving plan;50;ETF'
  it('uses the accounts from the file or the only possible ones', () => {
    const single = { ...context, accounts: context.accounts.filter((item) => item.name !== 'Gotovina') }
    expect(read(source, 'investment', single)[0]).toMatchObject({ state: 'valid', transaction: { fromAccount: 'OTP', toAccount: 'Portfelj' } })
    expect(read('Datum;Vir;Znesek;Instrument;Iz računa\n2026-01-01;Redni saving plan;50;ETF;Gotovina', 'investment')[0]).toMatchObject({ state: 'valid', transaction: { fromAccount: 'Gotovina', toAccount: 'Portfelj' } })
  })
  it('never guesses between several accounts', () => {
    expect(read(source, 'investment')[0]).toMatchObject({ state: 'invalid', message: expect.stringContaining('Iz računa') })
  })
  it('reads the fee only from its column', () => {
    const fees = (rows: string) => read(`Datum;Vir;Znesek;Instrument;Iz računa;Provizija\n${rows}`, 'investment').map((item) => item.transaction?.fee)
    expect(fees('2026-01-01;Ročni nakup;50;ETF;OTP;\n2026-01-01;Ročni nakup;51;ETF;OTP;2,5')).toEqual([0, 2.5])
    expect(read('Datum;Vir;Znesek;Instrument;Iz računa;Provizija\n2026-01-01;Ročni nakup;50;ETF;OTP;ena', 'investment')[0]).toMatchObject({ state: 'invalid', message: expect.stringContaining('Provizija') })
  })
  it('books saveback without a source account', () => {
    expect(read(source.replace('Redni saving plan', 'Saveback'), 'investment')[0]).toMatchObject({ state: 'valid', transaction: { account: 'Portfelj', fromAccount: undefined } })
  })
})
