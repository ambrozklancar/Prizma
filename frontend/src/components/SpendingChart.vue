<script setup lang="ts">
import { computed } from 'vue'
import { compact } from '../compact'
import { axisTop, currentMonth, type SpendingMonth } from '../finance'
import { euro, locale, periodTitle, shortMonths } from '../format'

// `selected` is the month of the shown numbers, or a whole year.
const props = defineProps<{ data: SpendingMonth[]; average?: number; selected: string; currency: string }>()
const emit = defineEmits<{ select: [month: string] }>()

const width = computed(() => compact.value ? 380 : 640)
const height = computed(() => compact.value ? 200 : 240)
const pad = 18
const leftPad = 58
const max = computed(() => axisTop([...props.data.map((item) => item.amount), props.average ?? 0]))
const slot = computed(() => (width.value - leftPad - pad) / props.data.length)
const y = (value: number) => height.value - pad - value / max.value * (height.value - pad * 2)
const selectedIndex = computed(() => props.data.findIndex((item) => item.key === props.selected))

const bars = computed(() => props.data.map((item, index) => {
  const month = Number(item.key.slice(5, 7))
  const barWidth = Math.min(30, slot.value * .62)
  const barHeight = item.amount > 0 ? Math.max(3, height.value - pad - y(item.amount)) : 0
  return {
    ...item,
    x: leftPad + index * slot.value,
    center: leftPad + (index + .5) * slot.value,
    bar: { x: leftPad + (index + .5) * slot.value - barWidth / 2, y: height.value - pad - barHeight, width: barWidth, height: barHeight, rx: 5 },
    label: shortMonths.value[month - 1],
    title: `${periodTitle(item.key)}: ${euro(item.amount, false, props.currency)}`,
    // The year stands below January and below the first bar, when they are not neighbours.
    year: month === 1 || (index === 0 && month < 11) ? item.key.slice(0, 4) : '',
    // On a phone every other label is hidden, but never the selected one.
    secondary: (index - Math.max(selectedIndex.value, 0)) % 2 !== 0,
    // Coming months have nothing to show yet.
    disabled: item.key > currentMonth() && !item.amount,
  }
}))
const axisNumber = (value: number) => new Intl.NumberFormat(locale.value, { notation: 'compact', maximumFractionDigits: 1 }).format(value)
</script>

<template>
  <div class="trend-chart spending-chart" :class="{ 'spending-chart--month': selectedIndex >= 0 }">
    <svg :viewBox="`0 0 ${width} ${height + 34}`" role="group" aria-label="Poraba po mesecih">
      <g v-for="n in 5" :key="n">
        <line :x1="leftPad" :x2="width - pad" :y1="y(max * (n - 1) / 4)" :y2="y(max * (n - 1) / 4)" class="grid-line" />
        <text :x="leftPad - 10" :y="y(max * (n - 1) / 4) + 4" text-anchor="end" class="trend-axis">{{ axisNumber(max * (n - 1) / 4) }}</text>
      </g>
      <g
        v-for="item in bars" :key="item.key" class="spending-month" :class="{ selected: item.key === selected }"
        role="button" :tabindex="item.disabled ? -1 : 0" :aria-label="item.title" :aria-pressed="item.key === selected" :aria-disabled="item.disabled || undefined"
        @mousedown.prevent @click="item.disabled || emit('select', item.key)" @keydown.enter.space.prevent="item.disabled || emit('select', item.key)"
      >
        <title>{{ item.title }}</title>
        <rect :x="item.x + 1" :y="pad - 8" :width="slot - 2" :height="height - pad + 34" rx="8" class="spending-month__area" />
        <rect v-bind="item.bar" class="spending-month__bar" />
        <text :x="item.center" :y="height + 6" text-anchor="middle" class="trend-axis" :class="{ 'trend-label--secondary': item.secondary }">{{ item.label }}</text>
        <text v-if="item.year" :x="item.center" :y="height + 23" text-anchor="middle" class="trend-axis">{{ item.year }}</text>
      </g>
      <line v-if="average" :x1="leftPad" :x2="width - pad" :y1="y(average)" :y2="y(average)" class="spending-average" />
    </svg>
    <details class="trend-data"><summary><span class="trend-data__show">Prikaži vrednosti</span><span class="trend-data__hide">Skrij vrednosti</span></summary><div class="table-scroll"><table><caption class="sr-only">Poraba po mesecih</caption><thead><tr><th>Mesec</th><th class="align-right">Poraba</th></tr></thead><tbody><tr v-for="item in data" :key="item.key"><th scope="row">{{ periodTitle(item.key) }}</th><td class="align-right">{{ euro(item.amount, false, currency) }}</td></tr></tbody></table></div></details>
  </div>
</template>
