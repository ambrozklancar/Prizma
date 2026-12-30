<script setup lang="ts">
import { recordCount } from '../format'
import AppIcon from './AppIcon.vue'

defineProps<{ open: boolean; shown: number; all: number }>()
const emit = defineEmits<{ close: []; export: [scope: 'shown' | 'all'] }>()
</script>

<template>
  <Teleport to="body">
    <Transition name="modal">
      <div v-if="open" v-modal-focus class="modal-backdrop" @mousedown.self="emit('close')">
        <section class="modal-card export-modal" role="dialog" aria-modal="true" aria-labelledby="export-title">
          <header class="modal-header">
            <div><span class="eyebrow">Datoteka CSV, ki jo odpre tudi Excel</span><h2 id="export-title">Izvozi transakcije</h2></div>
            <button class="icon-button" type="button" aria-label="Zapri" @click="emit('close')"><AppIcon name="close" /></button>
          </header>
          <div class="export-options">
            <button type="button" :disabled="!shown" @click="emit('export', 'shown')"><span class="export-options__icon"><AppIcon name="search" /></span><span><strong>Samo prikazane</strong><small>Zapisi, ki ustrezajo izbranim filtrom</small></span><b>{{ recordCount(shown) }}</b></button>
            <button type="button" :disabled="!all" @click="emit('export', 'all')"><span class="export-options__icon"><AppIcon name="transactions" /></span><span><strong>Vse transakcije</strong><small>Celotna zgodovina, ne glede na filtre</small></span><b>{{ recordCount(all) }}</b></button>
          </div>
        </section>
      </div>
    </Transition>
  </Teleport>
</template>