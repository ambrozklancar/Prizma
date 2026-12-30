<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import type { Account, Asset, Category, RecurringTransaction } from '../types'
import AppIcon from './AppIcon.vue'
import { currentMonth } from '../finance'
import { t } from '../i18n'
import { localizeFieldError, clearFieldError } from '../formValidation'

const props = defineProps<{ open: boolean; item: RecurringTransaction | null; currency: string; accounts: Account[]; categories: Category[]; assets: Asset[] }>()
const emit = defineEmits<{ close: []; save: [item: Omit<RecurringTransaction, 'id' | 'lastGeneratedMonth'> & { id?: number; lastGeneratedMonth?: string }] }>()
const form = reactive({ name: '', type: 'expense' as RecurringTransaction['type'], amount: 0, dayOfMonth: 1, category: '', account: '', active: true, startMonth: currentMonth(), endMonth: '', investmentSource: 'monthly_plan' as const, asset: '', fromAccount: '', toAccount: '' })
const availableCategories = computed(() => props.categories.filter((category) => category.active && category.type === form.type))
const availableAccounts = computed(() => props.accounts.filter((account) => account.active && account.type !== 'investment'))
const portfolioAccounts = computed(() => props.accounts.filter((account) => account.active && account.type === 'investment'))
const attempted = ref(false)
const invalidAmount = computed(() => typeof form.amount !== 'number' || !Number.isFinite(form.amount) || form.amount < 0.01 || Math.abs(form.amount * 100 - Math.round(form.amount * 100)) > 1e-7)
const invalidDay = computed(() => typeof form.dayOfMonth !== 'number' || !Number.isInteger(form.dayOfMonth) || form.dayOfMonth < 1 || form.dayOfMonth > 31)
const validationError = computed(() => {
  if (!form.name.trim()) return 'Vnesi ime zapisa.'
  if (form.type === 'investment' && (!form.asset || !form.fromAccount || !form.toAccount || form.fromAccount === form.toAccount)) return 'Izberi instrument, izvorni račun in portfolio.'
  if (form.type !== 'investment' && (!form.category || !form.account)) return 'Izberi kategorijo in račun.'
  if (invalidAmount.value) return 'Vnesi znesek najmanj 0,01 z največ dvema decimalnima mestoma.'
  if (invalidDay.value) return 'Vnesi celo število med 1 in 31.'
  if (!form.startMonth || (form.endMonth && form.endMonth < form.startMonth)) return 'Preveri začetni in končni mesec.'
  return ''
})

watch(() => [props.open, props.item] as const, () => {
  attempted.value = false
  Object.assign(form, { name: '', type: 'expense', amount: 0, dayOfMonth: 1, category: '', account: availableAccounts.value[0]?.name ?? '', active: true, startMonth: currentMonth(), endMonth: '', investmentSource: 'monthly_plan', asset: props.assets[0]?.name ?? '', fromAccount: availableAccounts.value[0]?.name ?? '', toAccount: portfolioAccounts.value[0]?.name ?? '' }, props.item ?? {})
  if (!form.category) form.category = availableCategories.value[0]?.name ?? ''
}, { immediate: true })

watch(() => form.type, () => {
  if (props.open && props.item?.type === form.type) return
  if (form.type === 'investment') {
    form.category = props.categories.find((category) => category.active && category.type === 'investment')?.name ?? 'Naložbe'
    form.account = form.fromAccount
    form.asset ||= props.assets[0]?.name ?? ''
    form.toAccount ||= portfolioAccounts.value[0]?.name ?? ''
    return
  }
  if (!availableCategories.value.some((category) => category.name === form.category)) form.category = availableCategories.value[0]?.name ?? ''
})

const fieldHasError = (field: string) => {
  if (!attempted.value) return false
  const fields: Record<string, string[]> = {
    'Izberi instrument, izvorni račun in portfolio.': ['asset', 'fromAccount', 'toAccount'],
    'Izberi kategorijo in račun.': ['category', 'account'],
    'Preveri začetni in končni mesec.': ['startMonth', 'endMonth'],
  }
  return fields[validationError.value]?.includes(field) ?? false
}
const localizeInvalid = (event: Event) => { attempted.value = true; localizeFieldError(event) }
const submit = (event: Event) => {
  const formElement = event.currentTarget as HTMLFormElement
  attempted.value = true
  if (validationError.value) {
    void nextTick(() => formElement.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
    return
  }
  emit('save', { ...form, name: form.name.trim(), id: props.item?.id, lastGeneratedMonth: props.item?.lastGeneratedMonth, endMonth: form.endMonth || undefined })
}
</script>

<template>
  <Teleport to="body"><Transition name="modal"><div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
    <section class="modal-card recurring-modal" role="dialog" aria-modal="true" aria-labelledby="recurring-title">
      <header class="modal-header"><div><span class="eyebrow">Samodejni mesečni zapis</span><h2 id="recurring-title">{{ item ? 'Uredi tekoči zapis' : 'Nov tekoči zapis' }}</h2></div><button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button></header>
      <form class="transaction-form" @submit.prevent="submit" @invalid.capture="localizeInvalid" @input.capture="clearFieldError" @change.capture="clearFieldError">
        <div class="type-picker type-picker--three"><button type="button" :class="{ active: form.type === 'expense' }" @click="form.type = 'expense'">Odhodek</button><button type="button" :class="{ active: form.type === 'income' }" @click="form.type = 'income'">Prihodek</button><button type="button" :class="{ active: form.type === 'investment' }" @click="form.type = 'investment'">Naložba</button></div>
        <label><span>Naziv</span><input v-model="form.name" :aria-invalid="attempted && !form.name.trim() ? true : undefined" :aria-describedby="attempted && !form.name.trim() ? 'recurring-error' : undefined" type="text" maxlength="100" placeholder="Npr. naročnina za telefon" required autofocus /></label>
        <div class="form-grid"><label><span>Znesek</span><div class="amount-input amount-input--compact"><input v-model.number="form.amount" name="amount" :aria-invalid="attempted && invalidAmount ? true : undefined" :aria-describedby="attempted && validationError === 'Vnesi znesek najmanj 0,01 z največ dvema decimalnima mestoma.' ? 'recurring-error' : undefined" type="number" min="0.01" step="0.01" required /><b>{{ currency }}</b></div></label><label><span>Dan v mesecu</span><input v-model.number="form.dayOfMonth" :aria-invalid="attempted && invalidDay ? true : undefined" :aria-describedby="attempted && validationError === 'Vnesi celo število med 1 in 31.' ? 'recurring-error' : undefined" type="number" min="1" max="31" required /></label></div>
        <div v-if="form.type !== 'investment'" class="form-grid"><label><span>Kategorija</span><select v-model="form.category" :aria-invalid="fieldHasError('category') || undefined" :aria-describedby="fieldHasError('category') ? 'recurring-error' : undefined" required><option v-for="category in availableCategories" :key="category.id">{{ category.name }}</option></select></label><label><span>Račun</span><select v-model="form.account" :aria-invalid="fieldHasError('account') || undefined" :aria-describedby="fieldHasError('account') ? 'recurring-error' : undefined" required><option v-for="account in availableAccounts" :key="account.id">{{ account.name }}</option></select></label></div>
        <template v-else><label><span>Instrument</span><select v-model="form.asset" :aria-invalid="fieldHasError('asset') || undefined" :aria-describedby="fieldHasError('asset') ? 'recurring-error' : undefined" required><option v-for="asset in assets.filter((entry) => entry.active)" :key="asset.id">{{ asset.name }}</option></select></label><div class="route-card"><label><span>Iz računa</span><select v-model="form.fromAccount" :aria-invalid="fieldHasError('fromAccount') || undefined" :aria-describedby="fieldHasError('fromAccount') ? 'recurring-error' : undefined" required><option v-for="account in availableAccounts" :key="account.id">{{ account.name }}</option></select></label><span class="route-arrow"><AppIcon name="trend" /></span><label><span>V portfolio</span><select v-model="form.toAccount" :aria-invalid="fieldHasError('toAccount') || undefined" :aria-describedby="fieldHasError('toAccount') ? 'recurring-error' : undefined" required><option v-for="account in portfolioAccounts" :key="account.id">{{ account.name }}</option></select></label></div></template>
        <div class="form-grid"><label><span>Od meseca</span><input v-model="form.startMonth" :aria-invalid="fieldHasError('startMonth') || undefined" :aria-describedby="fieldHasError('startMonth') ? 'recurring-error' : undefined" type="month" required /></label><label><span>Do meseca <small>(neobvezno)</small></span><input v-model="form.endMonth" :aria-invalid="fieldHasError('endMonth') || undefined" :aria-describedby="fieldHasError('endMonth') ? 'recurring-error' : undefined" type="month" /></label></div>
        <label class="toggle-field"><span>Samodejno ustvarjanje transakcij</span><input v-model="form.active" type="checkbox" /><b>{{ form.active ? 'Aktivno' : 'Ustavljeno' }}</b></label>
        <p v-if="form.dayOfMonth > 28" class="form-hint">V krajšem mesecu se zapiše zadnji dan.</p>
        <p v-if="attempted && validationError" id="recurring-error" class="form-error" role="alert">{{ t(validationError) }}</p>
        <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit">Shrani</button></div>
      </form>
    </section>
  </div></Transition></Teleport>
</template>
