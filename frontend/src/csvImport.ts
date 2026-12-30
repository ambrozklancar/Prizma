// Reading of the application's own CSV formats.
import { isValidDate, parseAmount } from './finance'
import type { Account, Category, InvestmentSource, Transaction } from './types'

export type Candidate = Omit<Transaction, 'id'>
export type ImportKind = 'income' | 'expense' | 'investment' | 'transfer'
export type CSVRecord = { values: Record<string, string>; row: number }
export type ImportContext = { accounts: Account[]; categories: Category[]; currency: string }
export type ImportRow = { fileName: string; row: number; state: 'valid' | 'duplicate' | 'invalid'; message?: string; transaction?: Candidate }

const normalizeToken = (value: unknown) => String(value ?? '')
  .normalize('NFD')
  .replace(/[\u0300-\u036f]/g, '')
  .trim()
  .toLowerCase()

export const parseCSV = (source: string): CSVRecord[] => {
  const content = source.replace(/^\uFEFF/, '')
  const firstLine = content.split(/\r?\n/, 1)[0] ?? ''
  const delimiter = [',', ';', '\t'].reduce((best, item) => firstLine.split(item).length > firstLine.split(best).length ? item : best)
  const rows: { values: string[]; row: number }[] = []
  let values: string[] = []
  let field = ''
  let quoted = false
  let line = 1
  let rowLine = 1
  const endRow = () => { values.push(field); field = ''; rows.push({ values, row: rowLine }); values = [] }
  for (let index = 0; index < content.length; index++) {
    const character = content[index]
    const lineBreak = character === '\n' || character === '\r'
    if (character === '\r' && content[index + 1] === '\n') index++
    if (lineBreak) line++
    if (character === '"') {
      if (quoted && content[index + 1] === '"') { field += '"'; index++ }
      else quoted = !quoted
    } else if (character === delimiter && !quoted) {
      values.push(field); field = ''
    } else if (lineBreak && !quoted) {
      endRow()
      rowLine = line
    } else field += lineBreak ? '\n' : character
  }
  if (field || values.length) endRow()
  const headers = (rows.shift()?.values ?? []).map(normalizeToken)
  return rows
    .filter((item) => item.values.some((value) => value.trim()))
    .map((item) => ({ row: item.row, values: Object.fromEntries(headers.map((header, index) => [header, item.values[index] ?? ''])) }))
}

const getValue = (record: CSVRecord, ...names: string[]) => {
  for (const name of names) {
    const value = record.values[normalizeToken(name)]
    if (value !== undefined) return value
  }
  return ''
}

// A file name such as "spent" or "odhodki" decides for the whole file; without
// it the sign of each amount does.
const kindFromName = (fileName: string): 'income' | 'expense' | undefined => {
  const name = normalizeToken(fileName)
  if (/received|prihod|income/.test(name)) return 'income'
  if (/spent|odhod|strosk|expense/.test(name)) return 'expense'
  return undefined
}
const kindFromSign = (record: CSVRecord) => parseAmount(getValue(record, 'Količina')) < 0 ? 'expense' : 'income'

export const recordKind = (kind: ImportKind, fileName: string, record: CSVRecord): ImportKind =>
  kind === 'income' || kind === 'expense' ? kindFromName(fileName) ?? kindFromSign(record) : kind

export const detectKind = (fileName: string, records: CSVRecord[]): ImportKind => {
  const has = (...headers: string[]) => headers.every((header) => header in (records[0]?.values ?? {}))
  // The export has other columns and no import identity, so importing it would double the records.
  if (has('vrsta', 'moj strosek')) throw new Error(`Datoteka »${fileName}« je izvoz iz aplikacije in ni namenjena uvozu.`)
  if (has('vir', 'znesek', 'instrument')) return 'investment'
  if (has('iz racuna', 'na racun')) return 'transfer'
  if (has('kategorija', 'kolicina', 'racun')) return kindFromName(fileName) ?? kindFromSign(records[0])
  throw new Error(`Datoteke »${fileName}« ne prepoznam kot prihodek, odhodek, naložbo ali prenos.`)
}

const normalizeDateTime = (value: string) => {
  const text = value.trim()
  const iso = text.match(/^(\d{4})-(\d{2})-(\d{2})(?:[ T](\d{1,2}):(\d{2})(?::(\d{2})(?:\.\d+)?)?(?:Z|[+-]\d{2}:?\d{2})?)?$/)
  const local = text.match(/^(\d{1,2})\s*[/.]\s*(\d{1,2})\s*[/.]\s*(\d{4})(?:\s+(\d{1,2}):(\d{2})(?::(\d{2}))?)?$/)
  if (!iso && !local) return { date: text, identity: text }
  const [year, month, day, hour, minute, second] = iso ? iso.slice(1) : [local![3], local![2], local![1], ...local!.slice(4)]
  const two = (part: string | undefined) => (part ?? '0').padStart(2, '0')
  const date = `${year}-${two(month)}-${two(day)}`
  return { date, identity: `${date}T${two(hour)}:${two(minute)}:${two(second)}` }
}

const investmentSource = (value: string): InvestmentSource | undefined => {
  const source = normalizeToken(value).replace(/[-_]/g, ' ').replace(/\s+/g, ' ')
  if (['redni saving plan', 'saving plan', 'monthly plan'].includes(source)) return 'monthly_plan'
  if (source === 'round up' || source === 'roundup') return 'round_up'
  if (source === 'saveback') return 'saveback'
  if (['rocni vnos', 'rocni nakup', 'manual'].includes(source)) return 'manual'
  return undefined
}

// The format of this ID must stay unchanged: already imported records carry it.
const externalId = (kind: ImportKind, dateTime: string, values: string[]) =>
  `csv:${kind}:${[dateTime, ...values].map((value) => normalizeToken(value).replace(/\|/g, '/')).join('|')}`

const categoryFor = (context: ImportContext, type: 'investment' | 'transfer') =>
  context.categories.find((item) => item.active && item.type === type)?.name ?? (type === 'investment' ? 'Naložbe' : 'Prenos')

// An account may be left out only when there is no doubt which one is meant:
// a guess would silently change the balance of the wrong account.
const defaultAccount = (context: ImportContext, investment: boolean) => {
  const candidates = context.accounts.filter((item) => item.active && (item.type === 'investment') === investment)
  return candidates.length === 1 ? candidates[0].name : ''
}

export const readRecord = (kind: ImportKind, record: CSVRecord, context: ImportContext): Candidate => {
  const { date, identity } = normalizeDateTime(getValue(record, 'Datum'))
  const base = { date, type: kind, currency: context.currency || 'EUR', source: 'import' }

  if (kind === 'income' || kind === 'expense') {
    const [category, amount, note, account] = [getValue(record, 'Kategorija'), getValue(record, 'Količina'), getValue(record, 'Opis'), getValue(record, 'Račun')]
    return {
      ...base,
      externalId: externalId(kind, identity, [category, amount, note, account]),
      category: category.trim(),
      account: account.trim(),
      note: note.trim(),
      amount: Math.abs(parseAmount(amount)),
    }
  }

  if (kind === 'transfer') {
    const [amount, from, to] = [getValue(record, 'Količina'), getValue(record, 'Iz računa'), getValue(record, 'Na račun')]
    return {
      ...base,
      externalId: externalId(kind, identity, [amount, from, to]),
      category: categoryFor(context, 'transfer'),
      account: from.trim(),
      fromAccount: from.trim(),
      toAccount: to.trim(),
      note: '',
      amount: Math.abs(parseAmount(amount)),
    }
  }

  const [sourceLabel, amount, asset] = [getValue(record, 'Vir'), getValue(record, 'Znesek'), getValue(record, 'Instrument')]
  const source = investmentSource(sourceLabel)
  const toAccount = getValue(record, 'Na račun').trim() || defaultAccount(context, true)
  const fromAccount = source === 'saveback' ? undefined : getValue(record, 'Iz računa', 'Račun').trim() || defaultAccount(context, false)
  const fee = getValue(record, 'Provizija').trim()
  return {
    ...base,
    externalId: externalId(kind, identity, [sourceLabel, amount, asset]),
    category: categoryFor(context, 'investment'),
    account: source === 'saveback' ? toAccount : fromAccount ?? '',
    fromAccount,
    toAccount,
    investmentSource: source,
    asset: asset.trim() || undefined,
    fee: fee ? Math.abs(parseAmount(fee)) : 0,
    note: '',
    amount: Math.abs(parseAmount(amount)),
  }
}

export const candidateError = (item: Candidate, context: ImportContext): string => {
  const active = (list: { name: string; active: boolean }[], name: string | undefined) => list.some((entry) => entry.active && entry.name === name)
  const missingAccount = (name: string | undefined) => active(context.accounts, name) ? '' : `Račun »${name ?? ''}« ne obstaja ali ni aktiven.`
  if (!isValidDate(item.date)) return 'Neveljaven datum.'
  if (!Number.isFinite(item.amount)) return 'Znesek ni jasen. Tisočice zapiši brez pike, npr. 1000,00.'
  if (item.amount <= 0) return 'Znesek mora biti večji od 0.'
  if (Math.abs(item.amount * 100 - Math.round(item.amount * 100)) > 1e-6) return 'Znesek ima lahko največ dve decimalni mesti.'
  if (Number.isNaN(item.fee)) return 'Provizija ni jasna. Zapiši jo npr. kot 1,00.'
  if (!item.category) return 'Kategorija manjka.'
  if (!active(context.categories, item.category)) return `Kategorija »${item.category}« ne obstaja ali ni aktivna.`
  if (!active(context.categories.filter((entry) => entry.type === item.type), item.category)) return `Kategorija »${item.category}« ni namenjena tej vrsti transakcije.`
  if (item.type === 'income' || item.type === 'expense') return missingAccount(item.account)
  if (item.type === 'transfer') {
    if (!item.fromAccount || !item.toAccount) return 'Pri prenosu manjka izvorni ali ciljni račun.'
    if (item.fromAccount === item.toAccount) return 'Izvorni in ciljni račun ne smeta biti enaka.'
    return missingAccount(item.fromAccount) || missingAccount(item.toAccount)
  }
  if (!item.investmentSource) return 'Vir naložbe ni prepoznan.'
  if (!item.toAccount || !item.asset) return 'Pri naložbi manjka portfelj ali instrument.'
  if (item.investmentSource !== 'saveback' && !item.fromAccount) return 'Dodaj stolpec »Iz računa«: računa ni mogoče določiti samodejno.'
  return missingAccount(item.toAccount) || (item.fromAccount ? missingAccount(item.fromAccount) : '')
}

const dataFingerprint = (item: Candidate) => [
  item.date, item.type, item.amount.toFixed(2), item.category, item.account, item.fromAccount ?? '', item.toAccount ?? '',
  item.investmentSource ?? '', item.asset ?? '', item.assetIsin ?? '', item.assetClass ?? '', item.quantity ?? 0, item.unitPrice ?? 0, item.fee ?? 0, item.currency, item.note,
].map((value) => String(value).trim().toLowerCase()).join('|')

const externalKey = (item: Candidate) => item.externalId?.trim().toLowerCase() ?? ''

export const checkCandidates = (rows: { fileName: string; row: number; transaction: Candidate }[], existing: Transaction[], context: ImportContext): ImportRow[] => {
  const imported = new Set(existing.map(externalKey).filter(Boolean))
  // Records entered by hand have no external ID, so they are matched by content.
  const manual = new Set(existing.filter((item) => !externalKey(item)).map(dataFingerprint))
  const inFile = new Set<string>()
  return rows.map((row) => {
    const message = candidateError(row.transaction, context)
    if (message) return { ...row, state: 'invalid', message }
    const key = externalKey(row.transaction)
    if (imported.has(key) || manual.has(dataFingerprint(row.transaction))) return { ...row, state: 'duplicate', message: 'Ta zapis je že uvožen.' }
    if (inFile.has(key)) return { ...row, state: 'duplicate', message: 'Enak zapis je v datoteki že naveden.' }
    inFile.add(key)
    return { ...row, state: 'valid' }
  })
}
