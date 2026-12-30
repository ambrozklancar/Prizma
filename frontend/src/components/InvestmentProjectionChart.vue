<script setup lang="ts">
import { computed } from 'vue'
import { compact } from '../compact'
import { projectedValue } from '../finance'
import { language, t } from '../i18n'

const props = defineProps<{
  startingValue: number
  monthlyContribution: number
  inflationAdjusted: boolean
  currency: string
}>()

const width = computed(() => compact.value ? 400 : 780)
const height = 270
const padding = { top: 18, right: 20, bottom: 36, left: 62 }
const chartWidth = computed(() => width.value - padding.left - padding.right)
const chartHeight = height - padding.top - padding.bottom
const scenarios = computed(() => [
  { rate: 0.04, label: t('Previdni 4 %'), className: 'cautious' },
  { rate: 0.07, label: t('Srednji 7 %'), className: 'balanced' },
  { rate: 0.09, label: t('Optimistični 9 %'), className: 'optimistic' },
])

const series = computed(() => scenarios.value.map((scenario) => ({
  ...scenario,
  points: Array.from({ length: 16 }, (_, year) => ({ year, value: projectedValue(props.startingValue, props.monthlyContribution, year, scenario.rate, props.inflationAdjusted) })),
})))
const maximum = computed(() => Math.max(1, ...series.value.flatMap((item) => item.points.map((point) => point.value))) * 1.06)
const x = (year: number) => padding.left + year / 15 * chartWidth.value
const y = (value: number) => padding.top + (1 - value / maximum.value) * chartHeight
const path = (points: { year: number; value: number }[]) => points.map((point, index) => `${index ? 'L' : 'M'} ${x(point.year)} ${y(point.value)}`).join(' ')
const gridLines = computed(() => Array.from({ length: 5 }, (_, index) => ({ value: maximum.value * (4 - index) / 4, y: padding.top + chartHeight * index / 4 })))
const yearLabels = [0, 5, 10, 15]
const euroCompact = (value: number) => new Intl.NumberFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { style: 'currency', currency: props.currency || 'EUR', notation: 'compact', maximumFractionDigits: 0 }).format(value)
</script>

<template>
  <div class="projection-chart" role="img" :aria-label="language === 'en' ? `Estimated investment value with a monthly contribution of ${monthlyContribution} ${currency}` : `Ocena vrednosti naložb pri mesečnem vložku ${monthlyContribution} ${currency}`">
    <svg :viewBox="`0 0 ${width} ${height}`" aria-hidden="true">
      <g v-for="line in gridLines" :key="line.y">
        <line :x1="padding.left" :x2="width - padding.right" :y1="line.y" :y2="line.y" class="projection-grid" />
        <text :x="padding.left - 10" :y="line.y + 4" text-anchor="end" class="projection-axis">{{ euroCompact(line.value) }}</text>
      </g>
      <path v-for="item in series" :key="item.rate" :d="path(item.points)" class="projection-line" :class="item.className" />
      <g v-for="year in yearLabels" :key="year">
        <text :x="x(year)" :y="height - 10" text-anchor="middle" class="projection-axis">{{ year }} {{ t('let') }}</text>
        <circle v-for="item in series" :key="`${year}-${item.rate}`" :cx="x(year)" :cy="y(item.points[year].value)" r="3.5" class="projection-dot" :class="item.className"><title>{{ item.label }}: {{ euroCompact(item.points[year].value) }}</title></circle>
      </g>
    </svg>
    <div class="projection-legend">
      <span v-for="item in scenarios" :key="item.rate"><i :class="item.className" />{{ item.label }}</span>
    </div>
  </div>
</template>

<style scoped>
.projection-chart { width: 100%; overflow: hidden; }
.projection-chart svg { display: block; width: 100%; height: auto; }
.projection-grid { stroke: var(--line); stroke-width: 1; }
.projection-axis { fill: var(--muted); font-size: 12px; }
.projection-line { fill: none; stroke-linecap: round; stroke-linejoin: round; stroke-width: 3; }
.projection-line.cautious, .projection-dot.cautious { stroke: #9a9aa5; }.projection-line.balanced, .projection-dot.balanced { stroke: var(--orange); }.projection-line.optimistic, .projection-dot.optimistic { stroke: var(--green-fill); }
.projection-dot { fill: #fff; stroke-width: 2.5; }
.projection-legend { display: flex; flex-wrap: wrap; justify-content: center; gap: 18px; margin-top: 4px; color: var(--muted); font-size: 13px; }
.projection-legend span { display: flex; align-items: center; gap: 6px; }.projection-legend i { width: 18px; height: 3px; border-radius: 2px; }.projection-legend i.cautious { background: #9a9aa5; }.projection-legend i.balanced { background: var(--orange); }.projection-legend i.optimistic { background: var(--green-fill); }
@media (max-width: 680px) { .projection-legend { justify-content: flex-start; } }
</style>
