<script setup lang="ts">
import { computed } from 'vue'
import { transactionYears } from '../finance'
import { range, selectedMonth, selectedYear, transactions } from '../store/state'

const years = computed(() => transactionYears(transactions.value, selectedYear.value))
</script>

<template>
  <div class="segmented" aria-label="Časovno obdobje">
    <button :class="{ active: range === 'month' }" type="button" @click="range = 'month'">Mesec</button>
    <button :class="{ active: range === 'year' }" type="button" @click="range = 'year'">Leto</button>
  </div>
  <input v-if="range === 'month'" v-model="selectedMonth" class="period-picker" type="month" aria-label="Mesec pregleda" />
  <select v-else v-model="selectedYear" class="period-picker period-picker--year" aria-label="Leto pregleda"><option v-for="year in years" :key="year" :value="year">{{ year }}</option></select>
</template>
