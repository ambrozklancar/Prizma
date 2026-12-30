<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { recordCount } from '../format'
import { accounts, importSettings } from '../store/state'
import type { TransactionImportResult } from '../types'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ open: boolean; busy: boolean; result: TransactionImportResult | null }>()
const emit = defineEmits<{ close: []; settings: []; upload: [file: File] }>()
const file = ref<File>()
watch(() => props.open, () => { file.value = undefined })

const account = computed(() => accounts.value.find((item) => item.id === importSettings.value.statementAccountId)?.name)
const keepsFiles = computed(() => importSettings.value.storage === 'server')

const choose = (event: Event) => { file.value = (event.target as HTMLInputElement).files?.[0] }
const upload = () => { if (file.value) emit('upload', file.value) }
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card import-modal" role="dialog" aria-modal="true" aria-labelledby="bank-import-title">
          <header class="modal-header"><div><span class="eyebrow">Banka</span><h2 id="bank-import-title">Uvozi bančni dokument</h2></div><button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" :size="20" /></button></header>
          <div v-if="result" class="bank-import-result" role="status">
            <strong>Ročno preveri te vrstice</strong>
            <p><span>Uvoženo:</span> {{ recordCount(result.imported) }} · <span>neuvoženo:</span> {{ recordCount(result.invalid) }}</p>
            <ul><li v-for="(issue, index) in result.issues" :key="index"><template v-if="issue.row"><span>Vrstica</span> {{ issue.row }}: </template><span>{{ issue.message }}</span></li></ul>
            <button class="secondary-button" type="button" @click="emit('close')">Zapri</button>
          </div>
          <div v-else class="bank-import-grid">
            <article>
              <div class="bank-import-head"><strong>OTP mesečni izpisek</strong><span>PDF</span></div>
              <p>Prebere plačo in bančne stroške.</p>
              <template v-if="account">
                <p class="bank-import-route"><span>Račun:</span><b>{{ account }}</b></p>
                <div class="bank-import-action"><label class="bank-file"><input accept="application/pdf,.pdf" type="file" @change="choose" /><span>{{ file?.name || 'Izberi datoteko' }}</span></label><button class="primary-button" type="button" :disabled="!file || busy" @click="upload">Uvozi</button></div>
              </template>
              <div v-else class="bank-import-action"><p>Pred prvim uvozom izberi, na kateri račun se knjiži.</p><button class="secondary-button" type="button" @click="emit('settings')">Izberi račun</button></div>
            </article>
            <footer>
              <p><span>Izvirniki:</span> <b v-if="keepsFiles">arhiv na strežniku</b><b v-else>se ne shranjujejo</b></p>
              <button class="text-button" type="button" @click="emit('settings')">Nastavitve uvoza</button>
            </footer>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.bank-import-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; }
.bank-import-grid article { display: grid; min-width: 0; gap: 12px; padding: 18px; border-radius: 16px; background: var(--canvas); }
.bank-import-grid p { min-width: 0; margin: 0; color: var(--muted); font-size: 14px; line-height: 1.45; }
.bank-import-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.bank-import-head span { padding: 2px 10px; border-radius: 999px; color: #4c4c55; background: #fff; font-size: 13px; font-weight: 650; }
.bank-import-route { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; }
.bank-import-grid b { color: var(--ink); font-weight: 600; overflow-wrap: anywhere; }
.bank-import-action { display: flex; min-width: 0; align-items: center; gap: 10px; }
.bank-import-action > :first-child { flex: 1; }
.bank-file { position: relative; display: block; min-width: 0; }
.bank-file input { position: absolute; width: 1px; height: 1px; opacity: 0; }
.bank-file span { display: block; padding: 10px 14px; overflow: hidden; border: 1px solid var(--field); border-radius: 13px; background: #fff; text-overflow: ellipsis; white-space: nowrap; cursor: pointer; }
.bank-file span:hover { border-color: #9d9da8; }
.bank-file input:focus-visible + span { outline: 3px solid var(--orange-text); outline-offset: 3px; }
.bank-import-grid footer { display: flex; align-items: center; justify-content: space-between; gap: 14px; padding: 0 4px; }
.bank-import-grid footer .text-button { flex: 0 0 auto; }
.bank-import-result { display: grid; justify-items: start; gap: 12px; }
.bank-import-result p { margin: 0; color: var(--muted); font-size: 14px; }
.bank-import-result ul { width: 100%; max-height: 46vh; margin: 0; padding: 12px 12px 12px 30px; overflow: auto; border: 1px solid var(--line); border-radius: 12px; font-size: 14px; line-height: 1.6; }
</style>
