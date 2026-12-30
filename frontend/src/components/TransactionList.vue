<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import { euro, formatDate, transactionIcon, transactionPrefix, transactionSubtitle } from '../format'
import { t } from '../i18n'
import { isReadOnlyGuest } from '../store/state'
import { openEdit } from '../store/transactions'
import type { Transaction } from '../types'

// `spent` replaces the paid amount where only a part of the expense counts
// (shared expense, split into categories).
const props = defineProps<{ items: Transaction[]; spent?: (item: Transaction) => number }>()
const amount = (item: Transaction) => props.spent?.(item) ?? item.amount
const subtitle = (item: Transaction) =>
  `${amount(item) === item.amount ? '' : `${t('del od')} ${euro(item.amount, false, item.currency)} · `}${transactionSubtitle(item)}`
</script>

<template>
  <div class="transaction-list">
    <button v-for="item in items" :key="item.id" type="button" class="transaction-row" :disabled="isReadOnlyGuest" @click="openEdit(item)">
      <span class="transaction-icon" :class="item.type"><AppIcon :name="transactionIcon(item.type)" /></span>
      <span class="transaction-main"><strong>{{ item.note || item.category }}</strong><small>{{ subtitle(item) }}</small><small class="transaction-mobile-date">{{ formatDate(item.date) }}</small></span>
      <span class="transaction-date">{{ formatDate(item.date) }}</span>
      <strong class="transaction-amount" :class="[item.type, { positive: item.investmentSource === 'saveback' }]">{{ transactionPrefix(item) }}{{ euro(amount(item), false, item.currency) }}</strong>
    </button>
  </div>
</template>
