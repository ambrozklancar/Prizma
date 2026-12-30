<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ open: boolean; currency: string }>()
const emit = defineEmits<{ close: []; save: [account: { name: string; type: 'cash' | 'bank' | 'investment'; openingBalance: number }] }>()

const form = reactive({ name: '', type: 'bank' as 'cash' | 'bank' | 'investment', openingBalance: 0 })
const error = computed(() => form.name.trim() ? '' : 'Vnesi ime računa.')

watch(() => props.open, (open) => {
  if (open) Object.assign(form, { name: '', type: 'bank', openingBalance: 0 })
})

const submit = () => {
  if (error.value) return
  emit('save', { name: form.name.trim(), type: form.type, openingBalance: Number(form.openingBalance) || 0 })
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card" role="dialog" aria-modal="true" aria-labelledby="new-account-title">
          <header class="modal-header">
            <div><span class="eyebrow">Račun</span><h2 id="new-account-title">Dodaj račun</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button>
          </header>
          <form class="transaction-form" @submit.prevent="submit">
            <label><span>Ime računa</span><input v-model="form.name" type="text" maxlength="80" autocomplete="off" autofocus required /></label>
            <label><span>Vrsta</span><select v-model="form.type"><option value="cash">Gotovina</option><option value="bank">Bančni račun</option><option value="investment">Naložbeni račun</option></select></label>
            <label><span>Začetno stanje · {{ currency }}</span><input v-model.number="form.openingBalance" type="number" step="0.01" inputmode="decimal" /></label>
            <p v-if="error" class="form-error">{{ error }}</p>
            <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit">Dodaj račun</button></div>
          </form>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
