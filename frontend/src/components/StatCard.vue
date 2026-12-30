<script setup lang="ts">
import AppIcon from './AppIcon.vue'

defineProps<{
  label: string
  value: string
  detail?: string
  tone?: 'orange' | 'green' | 'blue' | 'violet'
  icon: string
}>()
</script>

<template>
  <article class="stat-card" :class="`stat-card--${tone ?? 'orange'}`">
    <p class="stat-card__label"><span class="stat-card__icon"><AppIcon :name="icon" :size="16" /></span><span>{{ label }}</span></p>
    <strong class="stat-card__value">{{ value }}</strong>
    <small v-if="detail" class="stat-card__detail">{{ detail }}</small>
  </article>
</template>
