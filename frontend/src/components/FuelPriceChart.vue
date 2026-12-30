<script setup lang="ts">
import { computed } from 'vue'
import type { FuelPrice } from '../types'
import { compact } from '../compact'
import { decimal } from '../format'
import { language } from '../i18n'

const props = defineProps<{ data: FuelPrice[] }>()
const width = computed(() => compact.value ? 400 : 820)
const height = 260
const padding = { top: 18, right: 20, bottom: 34, left: 56 }

const sorted = computed(() => [...props.data].sort((a, b) => a.date.localeCompare(b.date)))
const bounds = computed(() => {
  const values = sorted.value.flatMap((item) => [item.petrol95, item.diesel]).filter((value) => value > 0)
  if (!values.length) return { min: 0, max: 1 }
  const min = Math.min(...values)
  const max = Math.max(...values)
  const margin = Math.max((max - min) * 0.12, 0.025)
  return { min: Math.max(0, min - margin), max: max + margin }
})

const makePoints = (key: 'petrol95' | 'diesel') => sorted.value.map((item, index) => {
  const x = padding.left + (index / Math.max(sorted.value.length - 1, 1)) * (width.value - padding.left - padding.right)
  const ratio = (item[key] - bounds.value.min) / Math.max(bounds.value.max - bounds.value.min, 0.001)
  const y = height - padding.bottom - ratio * (height - padding.top - padding.bottom)
  return { x, y, item, value: item[key] }
}).filter((point) => point.value > 0) // one of the two prices may be missing for a date

const petrolPoints = computed(() => makePoints('petrol95'))
const dieselPoints = computed(() => makePoints('diesel'))
const makePath = (points: ReturnType<typeof makePoints>) => points.map((point, index) => `${index ? 'L' : 'M'} ${point.x.toFixed(1)} ${point.y.toFixed(1)}`).join(' ')
const petrolPath = computed(() => makePath(petrolPoints.value))
const dieselPath = computed(() => makePath(dieselPoints.value))
const gridLines = computed(() => Array.from({ length: 5 }, (_, index) => {
  const ratio = index / 4
  return {
    y: padding.top + ratio * (height - padding.top - padding.bottom),
    value: bounds.value.max - ratio * (bounds.value.max - bounds.value.min),
  }
}))
const labels = computed(() => {
  if (!sorted.value.length) return []
  const indexes = new Set([0, sorted.value.length - 1])
  for (let index = 1; index < 4; index++) indexes.add(Math.round(index * (sorted.value.length - 1) / 4))
  return [...indexes].sort((a, b) => a - b).map((index) => ({
    x: padding.left + (index / Math.max(sorted.value.length - 1, 1)) * (width.value - padding.left - padding.right),
    date: sorted.value[index].date,
  }))
})
const shortDate = (date: string) => new Intl.DateTimeFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { month: 'short', year: '2-digit' }).format(new Date(`${date}T12:00:00`))
const fullDate = (date: string) => new Intl.DateTimeFormat(language.value === 'en' ? 'en-GB' : 'sl-SI', { day: 'numeric', month: 'long', year: 'numeric' }).format(new Date(`${date}T12:00:00`))
</script>

<template>
  <div class="fuel-chart">
    <div v-if="!sorted.length" class="chart-empty">Za izbrano obdobje še ni podatkov o cenah.</div>
    <svg v-else :viewBox="`0 0 ${width} ${height}`" role="img" aria-label="Gibanje cen bencina NMB 95 in dizla">
      <g v-for="line in gridLines" :key="line.y">
        <line :x1="padding.left" :x2="width - padding.right" :y1="line.y" :y2="line.y" class="grid-line" />
        <text :x="padding.left - 8" :y="line.y + 4" text-anchor="end" class="fuel-chart__axis">{{ decimal(line.value, 2) }} €</text>
      </g>
      <path :d="petrolPath" class="fuel-chart__line fuel-chart__line--petrol" />
      <path :d="dieselPath" class="fuel-chart__line fuel-chart__line--diesel" />
      <g v-if="sorted.length <= 40">
        <circle v-for="point in petrolPoints" :key="`p-${point.item.date}`" :cx="point.x" :cy="point.y" r="3.5" class="fuel-chart__dot fuel-chart__dot--petrol">
          <title>{{ fullDate(point.item.date) }}: NMB 95 {{ decimal(point.value, 3) }} €/l</title>
        </circle>
        <circle v-for="point in dieselPoints" :key="`d-${point.item.date}`" :cx="point.x" :cy="point.y" r="3.5" class="fuel-chart__dot fuel-chart__dot--diesel">
          <title>{{ fullDate(point.item.date) }}: dizel {{ decimal(point.value, 3) }} €/l</title>
        </circle>
      </g>
      <text v-for="(label, index) in labels" :key="label.date" :x="label.x" :y="height - 5" :text-anchor="index === labels.length - 1 ? 'end' : 'middle'" class="fuel-chart__axis" :class="{ 'fuel-chart__axis--secondary': index % 2 === 1 }">{{ shortDate(label.date) }}</text>
    </svg>
  </div>
</template>
