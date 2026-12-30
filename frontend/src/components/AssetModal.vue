<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import type { Asset } from '../types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ open: boolean; asset: Asset | null; assets: Asset[]; linked: boolean; busy: boolean }>()
const emit = defineEmits<{ close: []; save: [asset: Asset]; remove: [asset: Asset]; merge: [source: Asset, targetId: number] }>()
const emptyAsset = (): Asset => ({
  id: 0, name: '', symbol: '', isin: '', currency: 'EUR', active: true,
  provider: '', assetClass: '', market: '', distributionPolicy: '', valuationDate: '', valuationSource: '',
  expenseRatio: undefined, riskLevel: undefined, currentValue: undefined, currentUnits: undefined, averageBuyIn: undefined,
  catalogOnly: undefined, shared: undefined,
})
const form = reactive<Asset>(emptyAsset())
const targetId = ref<number | null>(null)
const alternatives = computed(() => props.assets.filter((item) => item.id > 0 && item.id !== props.asset?.id && !item.catalogOnly && !item.shared))
watch(() => props.asset, (asset) => {
  // Start from an empty form, otherwise fields of the previous instrument would stay.
  if (asset) Object.assign(form, emptyAsset(), asset)
  targetId.value = null
}, { immediate: true })

// A cleared number field holds '', which is not a number for the server.
const submit = () => {
  const optional = (value: unknown) => typeof value === 'number' && Number.isFinite(value) ? value : undefined
  emit('save', {
    ...form,
    expenseRatio: optional(form.expenseRatio),
    riskLevel: optional(form.riskLevel),
    currentValue: optional(form.currentValue),
    currentUnits: optional(form.currentUnits),
    averageBuyIn: optional(form.averageBuyIn),
  })
}
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open && asset" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card asset-modal" role="dialog" aria-modal="true" aria-labelledby="asset-modal-title">
          <header class="modal-header"><div><span class="eyebrow">Instrument</span><h2 id="asset-modal-title">Uredi instrument</h2></div><button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button></header>
          <form class="transaction-form" @submit.prevent="submit">
            <label><span>Ime</span><input v-model.trim="form.name" required maxlength="255" /></label>
            <div class="form-grid"><label><span>Simbol</span><input v-model.trim="form.symbol" maxlength="40" /></label><label><span>ISIN</span><input v-model.trim="form.isin" maxlength="20" /></label></div>
            <div class="form-grid"><label><span>Ponudnik</span><input v-model.trim="form.provider" maxlength="120" /></label><label><span>Razred naložbe</span><input v-model.trim="form.assetClass" maxlength="120" /></label></div>
            <div class="form-grid"><label><span>Trg</span><input v-model.trim="form.market" maxlength="255" /></label><label><span>Način izplačila</span><input v-model.trim="form.distributionPolicy" maxlength="80" /></label></div>
            <div class="form-grid form-grid--three"><label><span>Valuta</span><input v-model.trim="form.currency" required maxlength="3" /></label><label><span>TER (%)</span><input v-model.number="form.expenseRatio" type="number" min="0" max="100" step="any" /></label><label><span>Tveganje (0–7)</span><input v-model.number="form.riskLevel" type="number" min="0" max="7" step="1" /></label></div>
            <div class="form-grid form-grid--three"><label><span>Trenutna vrednost</span><input v-model.number="form.currentValue" type="number" min="0" step="any" /></label><label><span>Število enot</span><input v-model.number="form.currentUnits" type="number" min="0" step="any" /></label><label><span>Povp. nakupna cena</span><input v-model.number="form.averageBuyIn" type="number" min="0" step="any" /></label></div>
            <div class="form-grid"><label><span>Datum vrednotenja</span><input v-model="form.valuationDate" type="date" /></label><label><span>Vir vrednotenja</span><input v-model.trim="form.valuationSource" maxlength="120" /></label></div>
            <div class="modal-actions"><button class="secondary-button" type="button" @click="emit('close')">Prekliči</button><button class="primary-button" type="submit" :disabled="busy">{{ busy ? 'Shranjujem …' : 'Shrani instrument' }}</button></div>
          </form>
          <div class="asset-modal__merge">
            <strong>Odstrani ali združi</strong>
            <p v-if="linked">Instrument ima povezane naložbe ali mesečni urnik. Združi ga z drugim instrumentom, da se ti zapisi ohranijo.</p>
            <button v-else-if="asset.id > 0 && !asset.catalogOnly" class="secondary-button" type="button" :disabled="busy" @click="emit('remove', asset)">Odstrani instrument</button>
            <div v-if="alternatives.length" class="form-grid"><label><span>Združi v instrument</span><select v-model.number="targetId"><option :value="null">Izberi instrument</option><option v-for="item in alternatives" :key="item.id" :value="item.id">{{ item.name }} · {{ item.isin || 'brez ISIN' }}</option></select></label><button class="secondary-button" type="button" :disabled="!targetId || busy" @click="targetId && emit('merge', asset, targetId)">Združi in odstrani</button></div>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>
