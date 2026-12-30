<script setup lang="ts">
import { computed, ref } from 'vue'
import { compact } from '../compact'
import { axisTicks, roundCents, type NetWorthPoint } from '../finance'
import { euro, locale } from '../format'
import AppIcon from './AppIcon.vue'

const props = defineProps<{ data: NetWorthPoint[]; currency: string }>()
const wholeHistory = ref(false)
// One year is 12 changes, so 13 points.
const points = computed(() => wholeHistory.value ? props.data : props.data.slice(-13))

const width = computed(() => compact.value ? 380 : 1160)
const height = computed(() => compact.value ? 220 : 260)
const pad = { top: 14, right: 16, bottom: 32, left: 66 }

const ticks = computed(() => axisTicks(points.value.map((item) => item.amount)))
const x = (index: number) => pad.left + index / Math.max(points.value.length - 1, 1) * (width.value - pad.left - pad.right)
const y = (value: number) => {
  const [low, high] = [ticks.value[0], ticks.value.at(-1)!]
  return height.value - pad.bottom - (value - low) / (high - low) * (height.value - pad.top - pad.bottom)
}
const path = (from: number, to: number) => points.value.slice(from, to + 1).map((item, index) => `${index ? 'L' : 'M'}${x(from + index)} ${y(item.amount)}`).join('')
const lastIndex = computed(() => points.value.length - 1)
// The estimated months are always at the beginning; the line is solid from the first known one.
const firstKnown = computed(() => points.value.findIndex((item) => !item.estimated))
const area = computed(() => `${path(0, lastIndex.value)}V${height.value - pad.bottom}H${x(0)}Z`)
const slotWidth = computed(() => (width.value - pad.left - pad.right) / Math.max(lastIndex.value, 1))
const labels = computed(() => {
  const count = Math.min(points.value.length, compact.value ? 4 : 7)
  return Array.from({ length: count }, (_, index) => Math.round(index * lastIndex.value / Math.max(count - 1, 1)))
})
const change = computed(() => roundCents((points.value.at(-1)?.amount ?? 0) - (points.value[0]?.amount ?? 0)))

const axisNumber = (value: number) => Math.abs(ticks.value.at(-1)!) >= 1_000_000
  ? new Intl.NumberFormat(locale.value, { notation: 'compact', maximumFractionDigits: 2 }).format(value)
  : new Intl.NumberFormat(locale.value, { useGrouping: 'always' as unknown as boolean, maximumFractionDigits: 0 }).format(value)
const monthName = (key: string, month: 'short' | 'long') => new Intl.DateTimeFormat(locale.value, { month, year: 'numeric' }).format(new Date(`${key}-01T12:00:00`))
</script>

<template>
  <div class="panel-header">
    <div><span class="eyebrow">Stanje ob koncu vsakega meseca in danes</span><h2>Gibanje premoženja</h2></div>
    <div v-if="data.length > 13" class="segmented" aria-label="Obdobje premoženja">
      <button :class="{ active: !wholeHistory }" type="button" @click="wholeHistory = false">Zadnje leto</button>
      <button :class="{ active: wholeHistory }" type="button" @click="wholeHistory = true">Vse</button>
    </div>
  </div>
  <div v-if="!points.length" class="chart-empty">Graf se prikaže, ko dodaš prvo transakcijo.</div>
  <template v-else>
    <p class="net-worth-change"><strong :class="{ positive: change > 0, negative: change < 0 }"><AppIcon v-if="change" :name="change > 0 ? 'arrow-up' : 'arrow-down'" :size="17" />{{ euro(change, true, currency) }}</strong> <span>od konca meseca</span> {{ monthName(points[0].key, 'long') }}</p>
    <div class="trend-chart">
      <svg :viewBox="`0 0 ${width} ${height}`" role="img" aria-label="Gibanje premoženja po mesecih">
        <g v-for="tick in ticks" :key="tick">
          <line :x1="pad.left" :x2="width - pad.right" :y1="y(tick)" :y2="y(tick)" class="grid-line" />
          <text :x="pad.left - 10" :y="y(tick) + 4" text-anchor="end" class="trend-axis">{{ axisNumber(tick) }}</text>
        </g>
        <path :d="area" class="trend-area expenses" />
        <path v-if="firstKnown > 0" :d="path(0, firstKnown)" class="trend-line expenses trend-line--estimated" />
        <path :d="path(Math.max(firstKnown, 0), lastIndex)" class="trend-line expenses" />
        <circle :cx="x(lastIndex)" :cy="y(points[lastIndex].amount)" r="5" class="trend-dot expenses" />
        <rect v-for="(item, index) in points" :key="item.key" :x="x(index) - slotWidth / 2" :y="pad.top" :width="slotWidth" :height="height - pad.top - pad.bottom" class="trend-day"><title>{{ monthName(item.key, 'long') }}: {{ euro(item.amount, false, currency) }}</title></rect>
        <text v-for="(index, slot) in labels" :key="points[index].key" :x="x(index)" :y="height - 8" :text-anchor="slot === labels.length - 1 ? 'end' : slot ? 'middle' : 'start'" class="trend-axis">{{ monthName(points[index].key, 'short') }}</text>
      </svg>
      <p v-if="firstKnown > 0" class="net-worth-note">Črtkani del je ocena: izračunan je iz tvojih zapisov za čas, ko stanje vseh računov še ni bilo potrjeno.</p>
      <details class="trend-data"><summary><span class="trend-data__show">Prikaži vrednosti</span><span class="trend-data__hide">Skrij vrednosti</span></summary><div class="table-scroll"><table><caption class="sr-only">Premoženje po mesecih</caption><thead><tr><th>Mesec</th><th>Premoženje</th><th>Sprememba</th></tr></thead><tbody><tr v-for="index in points.map((_, position) => lastIndex - position)" :key="points[index].key"><th scope="row">{{ monthName(points[index].key, 'long') }}</th><td>{{ euro(points[index].amount, false, currency) }}</td><td>{{ index ? euro(roundCents(points[index].amount - points[index - 1].amount), true, currency) : '–' }}</td></tr></tbody></table></div></details>
    </div>
  </template>
</template>