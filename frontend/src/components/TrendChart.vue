<script setup lang="ts">
import { computed } from 'vue'
import type { MonthSummary } from '../types'
import { compact } from '../compact'
import { axisTop, runningTotals } from '../finance'
import { language, t } from '../i18n'

const props = defineProps<{ data: MonthSummary[]; currency: string }>()
const width = computed(() => compact.value ? 380 : 640)
const height = computed(() => compact.value ? 220 : 280)
const pad = 18
const leftPad = 58
// Single days of a month are drawn as running totals: one salary would shrink
// separate daily bars to dots. Weeks and months stay bars.
const running = computed(() => props.data.length && props.data.every((item) => /^\d{4}-\d{2}-\d{2}$/.test(item.key)) ? runningTotals(props.data) : null)
// A period with only transfers or investments has nothing to draw here.
const hasValues = computed(() => props.data.some((item) => item.income || item.expenses))
const max = computed(() => axisTop((running.value?.totals ?? props.data).flatMap((item) => [item.income, item.expenses])))


const inset = 22
const positions = computed(() => {
  if (props.data.length === 1) return [(leftPad + width.value - pad) / 2]
  const keys = props.data.map((item) => /^\d{4}-\d{2}(?:-\d{2})?$/.test(item.key) ? Date.parse(`${item.key}${item.key.length === 7 ? '-01' : ''}T00:00:00Z`) : NaN)
  const validDates = keys.every(Number.isFinite) && keys.length > 1 && Math.max(...keys) > Math.min(...keys)
  const first = validDates ? Math.min(...keys) : 0
  const span = validDates ? Math.max(...keys) - first : Math.max(keys.length - 1, 1)
  return keys.map((key, index) => leftPad + inset + ((validDates ? key - first : index) / span) * (width.value - leftPad - pad - inset * 2))
})
// Income and expenses stand side by side, so a pair must fit the narrowest gap between two dates.
const barWidth = computed(() => {
  const gaps = positions.value.slice(1).map((x, index) => x - positions.value[index]!)
  return Math.max(3, Math.min(18, Math.min(...gaps, 60) * .36))
})
const bar = (index: number, key: 'income' | 'expenses') => {
  const value = props.data[index]?.[key] ?? 0
  const barHeight = value > 0 ? Math.max(3, value / max.value * (height.value - pad * 2)) : 0
  return { x: (positions.value[index] ?? leftPad) + (key === 'income' ? -barWidth.value - 1 : 1), y: height.value - pad - barHeight, height: barHeight, width: barWidth.value, rx: Math.min(4, barWidth.value / 2) }
}
const dayX = (day: number) => leftPad + (day - 1) / ((running.value?.daysInMonth ?? 31) - 1) * (width.value - leftPad - pad)
const valueY = (value: number) => height.value - pad - value / max.value * (height.value - pad * 2)
// A total changes on the day of the record and stays level until the next one.
const linePath = (key: 'income' | 'expenses') => `M${dayX(1)} ${valueY(0)}` + (running.value?.totals ?? []).map((item) => `H${dayX(item.day)}V${valueY(item[key])}`).join('')
const areaPath = (key: 'income' | 'expenses') => `${linePath(key)}V${valueY(0)}Z`
const lastTotal = computed(() => running.value?.totals.at(-1))
const dayWidth = computed(() => dayX(2) - dayX(1))
const dayLabels = computed(() => [1, 5, 10, 15, 20, 25, running.value?.daysInMonth ?? 31])
const labelIndices = computed(() => {
  const last = props.data.length - 1
  if (last <= 0) return [0]
  const count = !compact.value && props.data.length <= 12 ? props.data.length : Math.min(props.data.length, 7)
  return Array.from({ length: count }, (_, index) => Math.round(index * last / (count - 1)))
})
const money = (value: number) => new Intl.NumberFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { style: 'currency', currency: props.currency || 'EUR', useGrouping: 'always' as unknown as boolean, minimumFractionDigits: 2 }).format(value)
const periodLabel = (item: Pick<MonthSummary, 'key' | 'label'>) => {
  if (!/^\d{4}-\d{2}(?:-\d{2})?$/.test(item.key)) return item.label
  const isDay = item.key.length === 10
  const date = new Date(`${item.key}${isDay ? '' : '-01'}T12:00:00Z`)
  return new Intl.DateTimeFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { timeZone: 'UTC', ...(isDay ? { day: 'numeric' as const, month: 'short' as const } : { month: 'short' as const, year: 'numeric' as const }) }).format(date)
}
const axisNumber = (value: number) => new Intl.NumberFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { notation: 'compact', maximumFractionDigits: 1 }).format(value)
</script>

<template>
  <div class="trend-chart">
    <div v-if="!hasValues" class="chart-empty">Za izbrano obdobje še ni podatkov.</div>
    <div v-if="hasValues" class="trend-unit">{{ currency }}</div>
    <svg v-if="hasValues" :viewBox="`0 0 ${width} ${height + 24}`" role="img" :aria-label="`Trend prihodkov in odhodkov (${currency})`">
      <g v-for="n in 5" :key="n">
        <line :x1="leftPad" :x2="width - pad" :y1="pad + (n - 1) * (height - pad * 2) / 4" :y2="pad + (n - 1) * (height - pad * 2) / 4" class="grid-line" />
        <text :x="leftPad - 10" :y="pad + (n - 1) * (height - pad * 2) / 4 + 4" text-anchor="end" class="trend-axis">{{ axisNumber(max * (5 - n) / 4) }}</text>
      </g>
      <g v-if="running && lastTotal">
        <path v-for="key in (['income', 'expenses'] as const)" :key="`area-${key}`" :d="areaPath(key)" class="trend-area" :class="key" />
        <path v-for="key in (['income', 'expenses'] as const)" :key="`line-${key}`" :d="linePath(key)" class="trend-line" :class="key" />
        <circle v-for="key in (['income', 'expenses'] as const)" :key="`dot-${key}`" :cx="dayX(lastTotal.day)" :cy="valueY(lastTotal[key])" r="4.5" class="trend-dot" :class="key" />
        <rect v-for="item in running.totals" :key="item.key" :x="dayX(item.day) - dayWidth / 2" :y="pad" :width="dayWidth" :height="height - pad * 2" class="trend-day"><title>{{ periodLabel({ key: item.key, label: item.key }) }} · {{ t('Prihodki') }}: {{ money(item.income) }} · {{ t('Odhodki') }}: {{ money(item.expenses) }}</title></rect>
        <text v-for="(day, slot) in dayLabels" :key="`day-${day}`" :class="{ 'trend-label--secondary': slot % 2 === 1 }" :x="dayX(day)" :y="height + 14" text-anchor="middle" class="trend-axis">{{ day }}</text>
      </g>
      <g v-for="(item, index) in running ? [] : data" :key="item.key">
        <rect v-bind="bar(index, 'income')" class="income-bar"><title>{{ periodLabel(item) }}: +{{ money(item.income) }}</title></rect>
        <rect v-bind="bar(index, 'expenses')" class="expense-bar"><title>{{ periodLabel(item) }}: -{{ money(item.expenses) }}</title></rect>
      </g>
      <text v-for="(index, slot) in running ? [] : labelIndices" :key="`label-${index}`" :class="{ 'trend-label--secondary': slot % 2 === 1 && slot !== labelIndices.length - 1 }" :x="positions[index]" :y="height + 14" text-anchor="middle" class="trend-axis">{{ data[index]?.label }}</text>
    </svg>
    <details v-if="hasValues" class="trend-data"><summary><span class="trend-data__show">Prikaži vrednosti</span><span class="trend-data__hide">Skrij vrednosti</span></summary><div class="table-scroll"><table><caption class="sr-only">Prihodki in odhodki po obdobjih</caption><thead><tr><th>Obdobje</th><th>Prihodki</th><th>Odhodki</th></tr></thead><tbody><tr v-for="item in data" :key="item.key"><th scope="row">{{ periodLabel(item) }}</th><td>{{ money(item.income) }}</td><td>{{ money(item.expenses) }}</td></tr></tbody></table></div></details>
  </div>
</template>
