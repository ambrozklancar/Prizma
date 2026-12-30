<script setup lang="ts">
import { isReadOnlyGuest } from '../store/state'

defineProps<{ title: string; subtitle?: string }>()
</script>

<template>
  <header class="page-header">
    <div>
      <h1>{{ title }}</h1>
      <p v-if="subtitle" class="page-subtitle">{{ subtitle }}</p>
      <p v-if="isReadOnlyGuest" class="page-subtitle">Demo profil z namišljenimi podatki · samo za ogled.</p>
    </div>
    <div class="header-actions"><slot /></div>
  </header>
</template>
