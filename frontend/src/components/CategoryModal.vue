<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import type { Category, TransactionType } from '../types'
import AppIcon from './AppIcon.vue'
import { t } from '../i18n'
import { localizeFieldError, clearFieldError } from '../formValidation'

const props = defineProps<{ open: boolean; category: Category | null }>()
const emit = defineEmits<{
  close: []
  save: [category: Omit<Category, 'id' | 'system'> & { id?: number; system?: boolean }]
}>()

const palette = ['#f97316', '#ef4444', '#eab308', '#16a072', '#0ea5e9', '#2563eb', '#8b5cf6', '#ec4899', '#64748b']
const form = reactive({ name: '', type: 'expense' as TransactionType, color: '#f97316', active: true, order: 1 })
const normalizedName = computed(() => form.name.trim())
const attempted = ref(false)
const validationError = computed(() => normalizedName.value ? '' : 'Vnesi ime kategorije.')

watch(() => [props.open, props.category] as const, () => {
  attempted.value = false
  Object.assign(form, props.category ?? { name: '', type: 'expense', color: '#f97316', active: true, order: 1 })
}, { immediate: true })

const localizeInvalid = (event: Event) => { attempted.value = true; localizeFieldError(event) }
const submit = (event: Event) => {
  const formElement = event.currentTarget as HTMLFormElement
  attempted.value = true
  if (validationError.value) {
    void nextTick(() => formElement.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus())
    return
  }
  emit('save', {
    id: props.category?.id,
    system: props.category?.system,
    name: normalizedName.value,
    type: form.type,
    color: form.color,
    active: form.active,
    order: form.order,
  })
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card category-modal" role="dialog" aria-modal="true" aria-labelledby="category-modal-title">
          <header class="modal-header">
            <div><span class="eyebrow">Kategorija</span><h2 id="category-modal-title">{{ category ? 'Uredi kategorijo' : 'Nova kategorija' }}</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button>
          </header>

          <form class="transaction-form" @submit.prevent="submit" @invalid.capture="localizeInvalid" @input.capture="clearFieldError" @change.capture="clearFieldError">
            <p v-if="category?.system" class="system-note"><AppIcon name="categories" :size="18" />Sistemska kategorija skrbi za pravilno delovanje prenosov ali naložb. Spremeniš lahko njeno barvo in vrstni red.</p>
            <label><span>Ime</span><input v-model="form.name" :aria-invalid="attempted && !normalizedName ? true : undefined" :aria-describedby="attempted && !normalizedName ? 'category-error' : undefined" type="text" maxlength="80" required autofocus :disabled="category?.system" /></label>
            <label><span>Tip</span><select v-model="form.type" :disabled="category?.system"><option value="expense">Odhodek</option><option value="income">Prihodek</option><option value="investment">Naložba</option><option value="transfer">Prenos</option></select></label>
            <label><span>Barva</span><div class="color-picker"><button v-for="color in palette" :key="color" type="button" :class="{ selected: form.color === color }" :style="{ background: color }" :aria-label="`Izberi barvo ${color}`" @click="form.color = color" /><input v-model="form.color" type="color" aria-label="Poljubna barva" /></div></label>
            <div class="form-grid">
              <label><span>Vrstni red</span><input v-model.number="form.order" type="number" min="1" step="1" /></label>
              <label class="toggle-field"><span>Na voljo pri vnosu</span><input v-model="form.active" type="checkbox" :disabled="category?.system" /><b>{{ form.active ? 'Aktivna' : 'Skrita' }}</b></label>
            </div>
            <p v-if="attempted && validationError" id="category-error" class="form-error" role="alert">{{ t(validationError) }}</p>
            <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit">{{ category ? 'Shrani spremembe' : 'Dodaj kategorijo' }}</button></div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
