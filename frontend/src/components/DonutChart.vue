<script setup lang="ts">
import { computed } from 'vue'
import { changePercent, type SpendingComparison } from '../finance'
import type { CategoryTotal } from '../types'
import { language } from '../i18n'

const props = defineProps<{ data: CategoryTotal[]; currency: string; comparison?: SpendingComparison | null; selectable?: boolean }>()
const emit = defineEmits<{ select: [category: string] }>()
const money = (value: number, digits = 2) => new Intl.NumberFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { style: 'currency', currency: props.currency || 'EUR', useGrouping: 'always' as unknown as boolean, minimumFractionDigits: digits, maximumFractionDigits: digits }).format(value)
const total = computed(() => props.data.reduce((sum, item) => sum + item.amount, 0))
const gradient = computed(() => {
  if (!total.value) return '#eceef2'
  let cursor = 0
  return `conic-gradient(${props.data.map((item) => {
    const start = cursor
    cursor += (item.amount / total.value) * 100
    return `${item.color} ${start}% ${cursor}%`
  }).join(',')})`
})
// Differences under 5 % are everyday noise and stay grey.
const tone = (percent: number | undefined) => percent === undefined || Math.abs(percent) < 5 ? '' : percent > 0 ? 'above' : 'below'
const rows = computed(() => props.data.map((item) => {
  const average = props.comparison?.categories[item.name]
  const percent = changePercent(item.amount, average)
  return {
    ...item,
    average,
    tone: tone(percent),
    change: percent === undefined ? 'novo' : percent > 500 ? '> +500 %' : `${percent > 0 ? '+' : percent < 0 ? '−' : ''}${Math.abs(percent)} %`,
  }
}))
const summary = computed(() => {
  if (!props.comparison) return null
  const percent = changePercent(total.value, props.comparison.average)
  if (percent === undefined) return null
  const months = props.comparison.months
  return {
    tone: tone(percent),
    text: percent === 0 ? `Enako kot povprečje prejšnjih ${months} mesecev` : `${Math.abs(percent)} % ${percent > 0 ? 'nad povprečjem' : 'pod povprečjem'} prejšnjih ${months} mesecev`,
  }
})
</script>

<template>
  <div v-if="!data.length" class="chart-empty">V izbranem obdobju še ni odhodkov.</div>
  <p v-if="data.length && summary" class="spending-summary"><strong :class="summary.tone">{{ summary.text }}</strong><small v-if="comparison?.throughDay">Primerjava do {{ comparison.throughDay }}. dne v mesecu</small></p>
  <div v-if="data.length" class="donut-wrap">
    <div class="donut" :style="{ background: gradient }">
      <div class="donut__center"><strong>{{ money(total) }}</strong><span>skupaj</span></div>
    </div>
    <div class="donut-legend">
      <component :is="selectable ? 'button' : 'div'" v-for="item in rows" :key="item.name" :type="selectable ? 'button' : undefined" class="donut-legend__row" :class="{ 'donut-legend__row--compared': comparison }" @click="selectable && emit('select', item.name)">
        <span class="legend-name"><i :style="{ background: item.color }" />{{ item.name }}</span>
        <strong>{{ money(item.amount) }}</strong>
        <template v-if="comparison"><small>{{ item.average ? `povprečno ${money(item.average)}` : '' }}</small><small class="donut-legend__change" :class="item.tone">{{ item.change }}</small></template>
      </component>
    </div>
  </div>
</template>
