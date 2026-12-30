<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { checkCandidates, detectKind, parseCSV, readRecord, recordKind, type ImportKind, type ImportRow } from '../csvImport'
import { todayLocal } from '../finance'
import { euro, recordCount, transactionPrefix } from '../format'
import { t } from '../i18n'
import type { Account, Category, Transaction } from '../types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{
  open: boolean
  busy: boolean
  existingTransactions: Transaction[]
  accounts: Account[]
  categories: Category[]
  currency: string
}>()

const emit = defineEmits<{
  close: []
  import: [transactions: Omit<Transaction, 'id'>[]]
}>()

const fileNames = ref<string[]>([])
const fileSize = ref(0)
const parseError = ref('')
const rows = ref<ImportRow[]>([])
const reading = ref(false)
const dragging = ref(false)
let readRequest = 0

const reset = () => {
  readRequest++
  fileNames.value = []
  fileSize.value = 0
  parseError.value = ''
  rows.value = []
  reading.value = false
  dragging.value = false
}

watch(() => props.open, reset)

const validRows = computed(() => rows.value.flatMap((item) => item.state === 'valid' && item.transaction ? [item.transaction] : []))
const duplicateCount = computed(() => rows.value.filter((item) => item.state === 'duplicate').length)
const invalidCount = computed(() => rows.value.filter((item) => item.state === 'invalid').length)

const readFiles = async (files: File[]) => {
  reset()
  if (!files.length) return
  if (files.length > 4) {
    parseError.value = 'Naenkrat lahko uvoziš največ štiri CSV datoteke.'
    return
  }
  if (files.some((file) => !/\.csv$/i.test(file.name))) {
    parseError.value = 'Izberi samo datoteke s končnico .csv.'
    return
  }

  const request = readRequest
  reading.value = true
  try {
    const parsedFiles = await Promise.all(files.map(async (file) => {
      const records = parseCSV(await file.text())
      if (!records.length) throw new Error(`Datoteka »${file.name}« ne vsebuje transakcij.`)
      return { file, records, kind: detectKind(file.name, records) }
    }))
    const kinds = new Set<ImportKind>()
    for (const { file, kind } of parsedFiles) {
      if (kinds.has(kind)) throw new Error(`Datoteka »${file.name}« je iste vrste kot druga izbrana datoteka. Za vsako vrsto izberi največ eno.`)
      kinds.add(kind)
    }
    if (request !== readRequest) return
    const context = { accounts: props.accounts, categories: props.categories, currency: props.currency }
    rows.value = checkCandidates(parsedFiles.flatMap(({ file, records, kind }) =>
      records.map((record) => ({ fileName: file.name, row: record.row, transaction: readRecord(recordKind(kind, file.name, record), record, context) }))), props.existingTransactions, context)
    fileNames.value = files.map((file) => file.name)
    fileSize.value = files.reduce((sum, file) => sum + file.size, 0)
  } catch (error) {
    if (request === readRequest) parseError.value = error instanceof Error ? error.message : 'Datotek ni bilo mogoče prebrati.'
  } finally {
    if (request === readRequest) reading.value = false
  }
}

const onInput = (event: Event) => {
  const input = event.target as HTMLInputElement
  void readFiles(Array.from(input.files ?? []))
  input.value = ''
}

const onDrop = (event: DragEvent) => {
  dragging.value = false
  void readFiles(Array.from(event.dataTransfer?.files ?? []))
}

// The example names the user's own category and account, because the names have to match.
const example = computed(() => {
  const category = props.categories.find((item) => item.active && item.type === 'expense')?.name ?? 'Hrana'
  const account = props.accounts.find((item) => item.active && item.type !== 'investment')?.name ?? 'Gotovina'
  return `${todayLocal()};${category};-12,50;Lidl;${account}`
})

const rowTitle = ({ row, transaction }: ImportRow) => transaction?.note || transaction?.asset || transaction?.category || `${t('Vrstica')} ${row}`
const amountText = (item: Omit<Transaction, 'id'>) => Number.isFinite(item.amount) ? `${transactionPrefix(item)}${euro(item.amount, false, item.currency)}` : '—'
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card import-modal" role="dialog" aria-modal="true" aria-labelledby="import-title">
          <header class="modal-header">
            <div><span class="eyebrow">CSV uvoz</span><h2 id="import-title">Uvozi transakcije</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" :disabled="busy" @click="emit('close')"><AppIcon name="close" /></button>
          </header>

          <details class="csv-guide"><summary>Kako pripravim CSV?</summary>
            <p>Prva vrstica so imena stolpcev, vrstni red ni pomemben. Računi in kategorije naj imajo enaka imena kot v aplikaciji.</p>
            <div><strong>Prihodki in odhodki</strong><code>Datum;Kategorija;Količina;Opis;Račun<br />{{ example }}</code><small>Odhodek ima negativen znesek. Če ime datoteke vsebuje »odhodki« ali »prihodki«, to velja za vse vrstice.</small></div>
            <div><strong>Prenosi</strong><code>Datum;Količina;Iz računa;Na račun</code></div>
            <div><strong>Naložbe</strong><code>Datum;Vir;Znesek;Instrument;Iz računa;Na račun;Provizija</code><small>Vir je Redni saving plan, Round-up, Saveback ali Ročni nakup. Zadnji trije stolpci niso obvezni.</small></div>
          </details>

          <label class="import-dropzone" :class="{ dragging, loaded: rows.length }" @dragover.prevent="dragging = true" @dragleave.prevent="dragging = false" @drop.prevent="onDrop">
            <input type="file" multiple accept=".csv,text/csv" @change="onInput" />
            <span class="import-dropzone__icon"><AppIcon :name="rows.length ? 'check' : 'upload'" :size="25" /></span>
            <span><strong>{{ reading ? 'Berem datoteke …' : fileNames.length ? `${t('Izbrane datoteke')}: ${fileNames.length}` : 'Izberi ali spusti CSV datoteke' }}</strong><small>{{ fileNames.length ? `${(fileSize / 1024).toFixed(1)} KB · ${fileNames.join(', ')}` : 'Največ 4 datoteke, po ena za vsak tip transakcije.' }}</small></span>
          </label>

          <div v-if="parseError" class="import-error" role="alert"><AppIcon name="warning" :size="18" /><span>{{ parseError }}</span></div>

          <template v-if="rows.length">
            <div class="import-summary">
              <span><strong>{{ rows.length }}</strong><small>vseh vrstic</small></span>
              <span class="valid"><strong>{{ validRows.length }}</strong><small>pripravljenih</small></span>
              <span class="duplicate"><strong>{{ duplicateCount }}</strong><small>podvojenih</small></span>
              <span :class="{ invalid: invalidCount }"><strong>{{ invalidCount }}</strong><small>z napako</small></span>
            </div>

            <div class="import-preview">
              <div class="import-preview__head"><strong>Predogled</strong><span>{{ recordCount(rows.length) }}</span></div>
              <div v-for="(item, index) in rows" :key="index" class="import-preview__row">
                <span class="import-row-state" :class="item.state"><AppIcon :name="item.state === 'valid' ? 'check' : 'warning'" :size="15" /></span>
                <span><strong>{{ rowTitle(item) }}</strong><small><template v-if="item.message"><span>{{ item.message }}</span> · </template>{{ item.fileName }} · <span>vrstica</span> {{ item.row }}</small></span>
                <span>{{ item.transaction?.date ?? '' }}</span>
                <strong>{{ item.transaction ? amountText(item.transaction) : '' }}</strong>
              </div>
            </div>
          </template>

          <div class="modal-actions">
            <button class="secondary-button" type="button" :disabled="busy" @click="emit('close')">Prekliči</button>
            <button class="primary-button" type="button" :disabled="!validRows.length || busy || reading" @click="emit('import', validRows)">
              <AppIcon name="upload" :size="17" />{{ busy ? 'Uvažam …' : `${t('Uvozi')} (${validRows.length})` }}
            </button>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
