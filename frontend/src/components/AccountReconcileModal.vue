<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import { todayLocal } from '../finance'
import type { Account } from '../types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{
  open: boolean
  account: Account | null
  currency: string
}>()

const emit = defineEmits<{
  close: []
  save: [value: { account: Account; balance: number; date: string }]
}>()

const form = reactive({ balance: 0, date: todayLocal() })
const validationError = computed(() => !form.date || !Number.isFinite(form.balance) ? 'Vnesi veljaven datum in stanje.' : '')

watch(() => [props.open, props.account] as const, () => {
  if (!props.account) return
  form.balance = props.account.openingBalance
  form.date = props.account.trackingFrom || todayLocal()
}, { immediate: true })

const submit = () => {
  if (!props.account || validationError.value) return
  emit('save', { account: props.account, balance: form.balance, date: form.date })
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open && account" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card reconcile-modal" role="dialog" aria-modal="true" aria-labelledby="reconcile-title">
          <header class="modal-header">
            <div><span class="eyebrow">Začetno stanje</span><h2 id="reconcile-title">Uskladi {{ account.name }}</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button>
          </header>

          <form class="transaction-form" @submit.prevent="submit">
            <div class="reconcile-note"><span><AppIcon name="calendar" :size="19" /></span><p>Transakcije pred datumom uskladitve ostanejo v zgodovini, vendar ne spreminjajo stanja tega računa.</p></div>
            <label><span>Dejansko stanje na računu</span><div class="amount-input"><input v-model.number="form.balance" type="number" step="0.01" required autofocus /><b>{{ currency }}</b></div></label>
            <label><span>Spremljaj stanje od</span><input v-model="form.date" type="date" required /></label>
            <p v-if="validationError" class="form-error">{{ validationError }}</p>
            <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit">Shrani uskladitev</button></div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
