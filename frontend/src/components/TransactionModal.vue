<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { euro } from '../format'
import type { Account, Asset, Category, InvestmentSource, Transaction, TransactionType } from '../types'
import AppIcon from './AppIcon.vue'
import { sumMoney, todayLocal } from '../finance'
import { language, t } from '../i18n'
import { localizeFieldError, clearFieldError } from '../formValidation'

const props = defineProps<{
  open: boolean
  transaction: Transaction | null
  initialType: TransactionType
  defaultCurrency: string
  accounts: Account[]
  categories: Category[]
  assets: Asset[]
}>()

const emit = defineEmits<{
  close: []
  save: [transaction: Omit<Transaction, 'id'> & { id?: number }]
}>()

type TransactionForm = Omit<Transaction, 'id'> & { newAssetName: string }

const firstAccount = (type: 'liquid' | 'investment') => props.accounts.find((item) => item.active && (type === 'investment' ? item.type === 'investment' : item.type !== 'investment'))?.name ?? ''
const emptyForm = (): TransactionForm => ({
  date: todayLocal(),
  type: 'expense',
  category: props.categories.find((item) => item.type === 'expense' && item.active)?.name ?? '',
  account: firstAccount('liquid'),
  fromAccount: firstAccount('liquid'),
  toAccount: props.accounts.find((item) => item.active && item.name !== firstAccount('liquid'))?.name ?? '',
  investmentSource: 'monthly_plan',
  asset: props.assets.find((item) => item.active)?.name ?? '__new__',
  quantity: undefined,
  unitPrice: undefined,
  fee: 0,
  note: '',
  amount: 0,
  currency: props.defaultCurrency || 'EUR',
  source: 'web',
  sharedExpense: false,
  reimbursementAmount: 0,
  reimbursementAccount: '',
  categorySplits: [],
  newAssetName: '',
})

const form = reactive<TransactionForm>(emptyForm())
const attempted = ref(false)
const liquidAccounts = computed(() => props.accounts.filter((item) => item.active && item.type !== 'investment'))
const portfolioAccounts = computed(() => props.accounts.filter((item) => item.active && item.type === 'investment'))
const availableCategories = computed(() => props.categories.filter((item) => item.type === form.type && item.active))
const categoryFor = (type: 'investment' | 'transfer', preferred = '') => props.categories.find((item) => item.type === type && item.active && item.name === preferred)?.name
  ?? props.categories.find((item) => item.type === type && item.active)?.name
  ?? (type === 'investment' ? 'Naložbe' : 'Prenos')
const readableDate = computed(() => {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(form.date)) return ''
  const date = new Date(`${form.date}T12:00:00Z`)
  return Number.isNaN(date.getTime()) ? '' : new Intl.DateTimeFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }).format(date)
})
const invalidAmount = computed(() => typeof form.amount !== 'number' || !Number.isFinite(form.amount) || form.amount < 0.01 || Math.abs(form.amount * 100 - Math.round(form.amount * 100)) > 1e-7)
const selectedAsset = computed(() => form.asset === '__new__' ? form.newAssetName.trim() : form.asset)
const actualExpense = computed(() => Math.max(0, sumMoney([Number(form.amount) || 0, form.sharedExpense ? -(form.reimbursementAmount || 0) : 0])))
const categorySplitTotal = computed(() => sumMoney((form.categorySplits ?? []).map((split) => Number(split.amount) || 0)))
const hasCategorySplits = computed(() => (form.categorySplits?.length ?? 0) > 0)
const toggleCategorySplits = (enabled: boolean) => {
  form.categorySplits = enabled ? [{ category: form.category, amount: actualExpense.value }] : []
}
const addCategorySplit = () => { form.categorySplits = [...(form.categorySplits ?? []), { category: form.category, amount: 0 }] }
const removeCategorySplit = (index: number) => { form.categorySplits = (form.categorySplits ?? []).filter((_, itemIndex) => itemIndex !== index) }
const validationError = computed(() => {
  if (!form.date) return 'Izberi datum transakcije.'
  if (invalidAmount.value) return 'Vnesi znesek najmanj 0,01 z največ dvema decimalnima mestoma.'
  if (form.type === 'transfer') {
    if (!form.fromAccount || !form.toAccount) return 'Izberi izvorni in ciljni račun.'
    if (form.fromAccount === form.toAccount) return 'Izvorni in ciljni račun ne smeta biti enaka.'
  }
  if (form.type === 'investment') {
    if (!selectedAsset.value || !form.toAccount) return 'Izberi instrument in portfolio.'
    if (form.investmentSource !== 'saveback' && !form.fromAccount) return 'Izberi račun, s katerega je bila naložba plačana.'
  }
  if ((form.type === 'income' || form.type === 'expense') && (!form.category || !form.account)) return 'Izberi kategorijo in račun.'
  if (form.type === 'expense' && form.sharedExpense && ((form.reimbursementAmount ?? 0) < 0 || (form.reimbursementAmount ?? 0) > form.amount)) return 'Povračilo ne sme biti večje od zneska odhodka.'
  if (form.type === 'expense' && form.sharedExpense && (form.reimbursementAmount ?? 0) > 0 && !form.reimbursementAccount) return 'Izberi račun za povračilo.'
  if (form.type === 'expense' && hasCategorySplits.value && (form.categorySplits ?? []).some((split) => !split.category || !split.amount) ) return 'Izpolni kategorijo in znesek za vsak del.'
  if (form.type === 'expense' && hasCategorySplits.value && Math.abs(categorySplitTotal.value - actualExpense.value) > 0.005) return 'Vsota razčlenjenih kategorij mora biti enaka tvojemu dejanskemu strošku.'
  return ''
})

const fieldHasError = (field: string) => {
  if (!attempted.value) return false
  const fields: Record<string, string[]> = {
    'Izberi izvorni in ciljni račun.': ['fromAccount', 'toAccount'],
    'Izvorni in ciljni račun ne smeta biti enaka.': ['fromAccount', 'toAccount'],
    'Izberi instrument in portfolio.': ['asset', 'toAccount'],
    'Izberi račun, s katerega je bila naložba plačana.': ['fromAccount'],
    'Izberi kategorijo in račun.': ['category', 'account'],
  }
  return fields[validationError.value]?.includes(field) ?? false
}

const investmentSources: { value: InvestmentSource; label: string }[] = [
  { value: 'monthly_plan', label: 'Redni saving plan' },
  { value: 'round_up', label: 'Round-up' },
  { value: 'saveback', label: 'Saveback' },
  { value: 'manual', label: 'Ročni nakup' },
]

watch(() => [props.open, props.transaction] as const, () => {
  attempted.value = false
  Object.assign(form, emptyForm(), props.transaction ?? { type: props.initialType })
  // Own copies: editing must not change the shown record before it is saved.
  form.categorySplits = (props.transaction?.categorySplits ?? []).map((split) => ({ ...split }))
}, { immediate: true })

watch(() => form.type, (type: TransactionType) => {
  if (props.open && props.transaction?.type === type) return
  if (type === 'transfer') {
    form.category = categoryFor('transfer')
    form.fromAccount ||= firstAccount('liquid')
    if (!form.toAccount || form.toAccount === form.fromAccount) form.toAccount = props.accounts.find((item) => item.active && item.name !== form.fromAccount)?.name ?? ''
  } else if (type === 'investment') {
    form.category = categoryFor('investment')
    form.fromAccount = form.investmentSource === 'saveback' ? '' : firstAccount('liquid')
    form.toAccount = firstAccount('investment')
    form.account = form.fromAccount || form.toAccount
  } else if (!availableCategories.value.some((item) => item.name === form.category)) {
    form.category = availableCategories.value[0]?.name ?? ''
  }
})

watch(() => form.investmentSource, (source) => {
  if (form.type !== 'investment') return
  if (source === 'saveback') form.fromAccount = ''
  else form.fromAccount ||= firstAccount('liquid')
})

const localizeInvalid = (event: Event) => { attempted.value = true; localizeFieldError(event) }

const submit = (event: Event) => {
  const formElement = event.currentTarget as HTMLFormElement
  attempted.value = true
  if (validationError.value) {
    void nextTick(() => formElement.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
    return
  }
  const { newAssetName: _newAssetName, ...transaction } = form
  // A cleared number field holds '', which is not a number for the server.
  transaction.quantity = transaction.quantity || undefined
  transaction.unitPrice = transaction.unitPrice || undefined
  transaction.fee = transaction.fee || 0
  transaction.reimbursementAmount = transaction.reimbursementAmount || 0
  if (transaction.type === 'transfer') {
    transaction.category = categoryFor('transfer', transaction.category)
    transaction.account = transaction.fromAccount ?? ''
  }
  if (transaction.type === 'investment') {
    transaction.category = categoryFor('investment', transaction.category)
    transaction.asset = selectedAsset.value
    transaction.account = transaction.investmentSource === 'saveback'
      ? transaction.toAccount ?? ''
      : transaction.fromAccount ?? ''
    if (transaction.investmentSource === 'saveback') transaction.fromAccount = ''
  }
  emit('save', { ...transaction, id: props.transaction?.id })
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card" role="dialog" aria-modal="true" aria-labelledby="modal-title">
          <header class="modal-header">
            <div><span class="eyebrow">Transakcija</span><h2 id="modal-title">{{ transaction ? 'Uredi zapis' : 'Dodaj nov zapis' }}</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button>
          </header>

          <form class="transaction-form" @submit.prevent="submit" @invalid.capture="localizeInvalid" @input.capture="clearFieldError" @change.capture="clearFieldError">
            <div class="type-picker">
              <button v-for="item in ([['expense', 'Odhodek'], ['income', 'Prihodek'], ['investment', 'Naložba'], ['transfer', 'Prenos']] as const)" :key="item[0]" type="button" :class="{ active: form.type === item[0] }" @click="form.type = item[0]">{{ item[1] }}</button>
            </div>

            <label><span>Znesek</span><div class="amount-input"><input v-model.number="form.amount" name="amount" :aria-invalid="attempted && invalidAmount ? true : undefined" :aria-describedby="attempted && form.date && invalidAmount ? 'transaction-error' : undefined" type="number" min="0.01" step="0.01" required autofocus /><b>{{ form.currency }}</b></div></label>

            <label><span>Datum</span><input v-model="form.date" :aria-invalid="attempted && !form.date ? true : undefined" :aria-describedby="attempted && !form.date ? 'transaction-error' : (readableDate ? 'transaction-date-hint' : undefined)" type="date" lang="sl-SI" required /><small v-if="readableDate" id="transaction-date-hint" class="date-hint">{{ readableDate }}</small></label>
            <details v-if="transaction" class="trade-details"><summary>Podatki o izvoru <span>neobvezno</span></summary><label><span>Način vnosa</span><select v-model="form.source"><option v-if="!['web', 'shortcut', 'import', 'recurring', 'system'].includes(form.source)" :value="form.source">Drugo</option><option value="web">Splet</option><option value="shortcut">Apple Shortcut</option><option value="import">Uvoz</option><option value="recurring">Mesečni urnik</option><option value="system">Sistem</option></select></label></details>

            <template v-if="form.type === 'transfer'">
              <div class="route-card">
                <label><span>Iz računa</span><select v-model="form.fromAccount" :aria-invalid="fieldHasError('fromAccount') || undefined" :aria-describedby="fieldHasError('fromAccount') ? 'transaction-error' : undefined"><option v-for="account in accounts.filter((item) => item.active)" :key="account.id">{{ account.name }}</option></select></label>
                <span class="route-arrow"><AppIcon name="arrow-right" /></span>
                <label><span>Na račun</span><select v-model="form.toAccount" :aria-invalid="fieldHasError('toAccount') || undefined" :aria-describedby="fieldHasError('toAccount') ? 'transaction-error' : undefined"><option v-for="account in accounts.filter((item) => item.active)" :key="account.id">{{ account.name }}</option></select></label>
              </div>
              <p class="form-hint">Ne šteje med prihodke ali odhodke.</p>
            </template>

            <template v-else-if="form.type === 'investment'">
              <div class="form-grid">
                <label><span>Vir naložbe</span><select v-model="form.investmentSource"><option v-for="source in investmentSources" :key="source.value" :value="source.value">{{ source.label }}</option></select></label>
                <label><span>Instrument</span><select v-model="form.asset" :aria-invalid="fieldHasError('asset') || undefined" :aria-describedby="fieldHasError('asset') ? 'transaction-error' : undefined"><option v-for="asset in assets.filter((item) => item.active)" :key="asset.id" :value="asset.name">{{ asset.name }} · {{ asset.isin }}</option><option value="__new__">+ Nov instrument</option></select></label>
              </div>
              <label v-if="form.asset === '__new__'"><span>Ime novega instrumenta</span><input v-model="form.newAssetName" :aria-invalid="fieldHasError('asset') || undefined" :aria-describedby="fieldHasError('asset') ? 'transaction-error' : undefined" type="text" placeholder="Npr. Europe ETF" /></label>
              <div class="route-card" :class="{ 'route-card--single': form.investmentSource === 'saveback' }">
                <label v-if="form.investmentSource !== 'saveback'"><span>Iz računa</span><select v-model="form.fromAccount" :aria-invalid="fieldHasError('fromAccount') || undefined" :aria-describedby="fieldHasError('fromAccount') ? 'transaction-error' : undefined"><option v-for="account in liquidAccounts" :key="account.id">{{ account.name }}</option></select></label>
                <span v-if="form.investmentSource !== 'saveback'" class="route-arrow"><AppIcon name="arrow-right" /></span>
                <label><span>Na portfolio</span><select v-model="form.toAccount" :aria-invalid="fieldHasError('toAccount') || undefined" :aria-describedby="fieldHasError('toAccount') ? 'transaction-error' : undefined"><option v-for="account in portfolioAccounts" :key="account.id">{{ account.name }}</option></select></label>
              </div>
              <details class="trade-details">
                <summary>Podrobnosti nakupa <span>neobvezno</span></summary>
                <div class="form-grid form-grid--three">
                  <label><span>Število enot</span><input v-model.number="form.quantity" type="number" min="0" step="any" placeholder="0,0000" /></label>
                  <label><span>Cena enote</span><input v-model.number="form.unitPrice" type="number" min="0" step="any" placeholder="0,00" /></label>
                  <label><span>Provizija</span><input v-model.number="form.fee" type="number" min="0" step="0.01" placeholder="0,00" /></label>
                </div>
              </details>
            </template>

            <div v-else class="form-grid">
              <label><span>Račun</span><select v-model="form.account" :aria-invalid="fieldHasError('account') || undefined" :aria-describedby="fieldHasError('account') ? 'transaction-error' : undefined"><option v-for="account in liquidAccounts" :key="account.id">{{ account.name }}</option></select></label>
              <label><span>Kategorija</span><select v-model="form.category" :aria-invalid="fieldHasError('category') || undefined" :aria-describedby="fieldHasError('category') ? 'transaction-error' : undefined"><option v-for="category in availableCategories" :key="category.id">{{ category.name }}</option></select></label>
            </div>

            <section v-if="transaction && form.type === 'expense'" class="shared-expense-card">
              <label class="shared-expense-toggle"><input v-model="form.sharedExpense" type="checkbox" /> <span><strong>Deljeni strošek</strong><small>Označi, če so ti drugi povrnili del plačila.</small></span></label>
              <div v-if="form.sharedExpense" class="form-grid">
                <label><span>Prejeto nazaj</span><div class="amount-input"><input v-model.number="form.reimbursementAmount" type="number" min="0" :max="form.amount" step="0.01" /><b>{{ form.currency }}</b></div></label>
                <label><span>Na račun</span><select v-model="form.reimbursementAccount"><option value="">Izberi račun</option><option v-for="account in liquidAccounts" :key="account.id" :value="account.name">{{ account.name }}</option></select></label>
              </div>
              <p v-if="form.sharedExpense" class="form-hint form-hint--positive">Tvoj strošek: <strong>{{ euro(actualExpense, false, form.currency) }}</strong></p>
            </section>

            <section v-if="transaction && form.type === 'expense'" class="shared-expense-card category-split-card">
              <label class="shared-expense-toggle"><input :checked="hasCategorySplits" type="checkbox" @change="toggleCategorySplits(($event.target as HTMLInputElement).checked)" /> <span><strong>Razčleni kategorije</strong><small>Razdeli svoj strošek med več kategorij.</small></span></label>
              <div v-if="hasCategorySplits" class="category-split-rows">
                <div v-for="(split, index) in form.categorySplits" :key="index" class="category-split-row"><select v-model="split.category"><option v-for="category in availableCategories" :key="category.id" :value="category.name">{{ category.name }}</option></select><div class="amount-input"><input v-model.number="split.amount" type="number" min="0.01" step="0.01" /><b>{{ form.currency }}</b></div><button class="icon-button" type="button" aria-label="Odstrani kategorijo" :disabled="(form.categorySplits?.length ?? 0) === 1" @click="removeCategorySplit(index)"><AppIcon name="trash" :size="16" /></button></div>
                <div class="category-split-footer"><button class="text-button" type="button" @click="addCategorySplit">+ Dodaj kategorijo</button><span :class="{ 'split-total--invalid': Math.abs(categorySplitTotal - actualExpense) > 0.005 }">Skupaj: <strong>{{ euro(categorySplitTotal, false, form.currency) }}</strong> / {{ euro(actualExpense, false, form.currency) }}</span></div>
                <p v-if="form.sharedExpense" class="form-hint">Povrnjeni del ni vključen v kategorije.</p>
              </div>
            </section>

            <label><span>Opomba</span><input v-model="form.note" type="text" placeholder="Npr. Tedenski nakup" /></label>
            <p v-if="attempted && validationError" id="transaction-error" class="form-error" role="alert">{{ t(validationError) }}</p>
            <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit">{{ transaction ? 'Shrani spremembe' : 'Dodaj transakcijo' }}</button></div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
