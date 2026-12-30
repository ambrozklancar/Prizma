<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import CategoryModal from '../components/CategoryModal.vue'
import PageHeader from '../components/PageHeader.vue'
import { t } from '../i18n'
import { api } from '../services/api'
import { showToast, useAction } from '../store/action'
import { refreshAfterSave } from '../store/data'
import { categories, isReadOnlyGuest } from '../store/state'
import type { Category } from '../types'

type CategoryInput = Omit<Category, 'id' | 'system'> & { id?: number; system?: boolean }

const modalOpen = ref(false)
const editing = ref<Category | null>(null)
const { busy, run } = useAction()

const activeCategories = computed(() => categories.value.filter((item) => item.active))
const activeExpenseCategoryCount = computed(() => activeCategories.value.filter((item) => item.type === 'expense').length)
const categoryGroups = computed(() => ([
  { type: 'expense', title: 'Odhodki' },
  { type: 'income', title: 'Prihodki' },
  { type: 'investment', title: 'Naložbe' },
  { type: 'transfer', title: 'Prenosi' },
] as const).map((group) => ({ ...group, items: categories.value.filter((item) => item.type === group.type) })).filter((group) => group.items.length > 0))

const openModal = (category: Category | null) => {
  editing.value = category
  modalOpen.value = true
}

const saveCategory = async (input: CategoryInput) => {
  if (categories.value.some((item) => item.id !== input.id && item.name.toLowerCase() === input.name.toLowerCase())) { showToast('Kategorija s tem imenom že obstaja.'); return }
  await run('Kategorije ni bilo mogoče shraniti.', async () => {
    const saved = input.id ? await api.updateCategory(input as Category) : await api.createCategory(input)
    categories.value = [...categories.value.filter((item) => item.id !== saved.id), saved].sort((a, b) => a.order - b.order || a.id - b.id)
    modalOpen.value = false
    // A rename also changes the category on transactions, splits and recurring entries.
    await refreshAfterSave(input.id ? 'Kategorija je posodobljena.' : 'Kategorija je dodana.', 'transactions', 'recurring', 'dashboard')
  })
}

const removeCategory = async (category: Category) => {
  if (busy.value || !window.confirm(t(`Izbrišem kategorijo »${category.name}«?`))) return
  await run('Kategorije ni bilo mogoče izbrisati.', async () => {
    await api.deleteCategory(category.id)
    categories.value = categories.value.filter((item) => item.id !== category.id)
    showToast('Kategorija je izbrisana.')
  })
}
</script>

<template>
  <PageHeader title="Kategorije">
    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" @click="openModal(null)"><AppIcon name="plus" :size="18" />Nova kategorija</button>
  </PageHeader>

  <section class="category-overview"><article class="panel category-stat"><span class="eyebrow">Aktivne</span><strong>{{ activeCategories.length }}</strong><small>na voljo pri novem vnosu</small></article><article class="panel category-stat"><span class="eyebrow">Odhodki</span><strong>{{ activeExpenseCategoryCount }}</strong><small>aktivnih kategorij porabe</small></article><article class="panel category-stat"><span class="eyebrow">Skrite</span><strong>{{ categories.length - activeCategories.length }}</strong><small>ohranijo vso preteklo zgodovino</small></article></section>
  <div class="section-heading category-section-heading"><div><span class="eyebrow">Upravljanje</span><h2>Vse kategorije</h2></div><span class="panel-note">Skrij uporabljeno kategorijo, izbriši pa le prazno.</span></div>
  <div class="category-groups">
    <section v-for="group in categoryGroups" :key="group.type" class="panel category-list-panel category-group">
      <div class="category-group__header"><h3>{{ group.title }}</h3><span>{{ group.items.length }}</span></div>
      <div class="category-list">
        <div v-for="category in group.items" :key="category.id" class="category-row" :class="{ 'category-row--inactive': !category.active, 'category-row--readonly': isReadOnlyGuest }">
          <span class="category-swatch" :style="{ background: category.color }"><AppIcon name="categories" :size="18" /></span>
          <span class="category-name"><strong>{{ category.name }}</strong><small>{{ category.system ? 'Sistemska kategorija' : `${t('Vrstni red')} ${category.order}` }}</small></span>
          <span v-if="isReadOnlyGuest" class="status-pill" :class="{ inactive: !category.active }">{{ category.active ? 'Aktivna' : 'Skrita' }}</span>
          <button v-else class="status-pill status-toggle" :class="{ inactive: !category.active }" type="button" :disabled="category.system || busy" :title="category.system ? 'Sistemska kategorija mora ostati aktivna' : undefined" @click="saveCategory({ ...category, active: !category.active })">{{ category.active ? 'Aktivna' : 'Skrita' }}</button>
          <div v-if="!isReadOnlyGuest" class="category-actions"><button class="icon-button" type="button" :aria-label="`${t('Uredi')} ${category.name}`" @click="openModal(category)"><AppIcon name="edit" :size="17" /></button><button class="icon-button danger" type="button" :disabled="category.system" :aria-label="`${t('Izbriši')} ${category.name}`" @click="removeCategory(category)"><AppIcon name="trash" :size="17" /></button></div>
        </div>
      </div>
    </section>
  </div>

  <CategoryModal :open="modalOpen" :category="editing" @close="modalOpen = false" @save="saveCategory" />
</template>
