<script setup lang="ts">
defineProps<{ name: string; size?: number }>()
</script>

<template>
  <svg :width="size ?? 20" :height="size ?? 20" viewBox="0 0 24 24" fill="none" aria-hidden="true">
    <template v-if="name === 'dashboard'">
      <rect x="3" y="3" width="7" height="7" rx="2" /><rect x="14" y="3" width="7" height="7" rx="2" /><rect x="3" y="14" width="7" height="7" rx="2" /><rect x="14" y="14" width="7" height="7" rx="2" />
    </template>
    <template v-else-if="name === 'transactions'">
      <path d="M7 7h13M17 4l3 3-3 3M17 17H4m3-3-3 3 3 3" />
    </template>
    <template v-else-if="name === 'spending'"><path d="M10 4.5A8.5 8.5 0 1 0 19.5 14H10V4.5Z" /><path d="M14 3v7h7a7 7 0 0 0-7-7Z" /></template>
    <template v-else-if="name === 'debts' || name === 'people'"><circle cx="9" cy="8" r="3.5" /><path d="M2.5 20c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6M15.5 4.9a3.5 3.5 0 0 1 0 6.2M18 14.6c2.1.8 3.5 2.7 3.5 5.4" /></template>
    <template v-else-if="name === 'fuel'"><path d="M4 21V5a2 2 0 0 1 2-2h6a2 2 0 0 1 2 2v16M2.5 21h13M4 11h10M14 13h1.5a2 2 0 0 1 2 2v2a1.75 1.75 0 0 0 3.5 0V9l-3.5-3.5" /></template>
    <template v-else-if="name === 'accounts'">
      <path d="M3 9h18M5 9V6l7-3 7 3v3M5 21v-8m5 8v-8m4 8v-8m5 8v-8M3 21h18" />
    </template>
    <template v-else-if="name === 'categories'">
      <path d="M20 13 13 20a2 2 0 0 1-3 0l-7-7V4h9l8 8a2 2 0 0 1 0 1Z" /><circle cx="7.5" cy="8.5" r="1" />
    </template>
    <template v-else-if="name === 'repeat'"><path d="m17 2.5 3.5 3.5L17 9.5M3.5 11V9a3 3 0 0 1 3-3h14M7 21.5 3.5 18 7 14.5M20.5 13v2a3 3 0 0 1-3 3h-14" /></template>
    <template v-else-if="name === 'plus'"><path d="M12 5v14M5 12h14" /></template>
    <template v-else-if="name === 'search'"><circle cx="11" cy="11" r="7" /><path d="m20 20-4-4" /></template>
    <template v-else-if="name === 'calendar'"><rect x="3" y="5" width="18" height="16" rx="2" /><path d="M8 3v4m8-4v4M3 10h18" /></template>
    <template v-else-if="name === 'upload'"><path d="M12 16V4m-5 5 5-5 5 5M5 20h14" /></template>
    <template v-else-if="name === 'download'"><path d="M12 4v12m-5-5 5 5 5-5M5 20h14" /></template>
    <template v-else-if="name === 'check'"><path d="m5 12 4 4L19 6" /></template>
    <template v-else-if="name === 'warning'"><path d="M12 3 2.8 19a1.4 1.4 0 0 0 1.2 2h16a1.4 1.4 0 0 0 1.2-2L12 3Z" /><path d="M12 9v4m0 4h.01" /></template>
    <template v-else-if="name === 'arrow-up'"><path d="m7 11 5-5 5 5M12 6v12" /></template>
    <template v-else-if="name === 'arrow-down'"><path d="m7 13 5 5 5-5M12 18V6" /></template>
    <template v-else-if="name === 'wallet'"><path d="M4 6h14a2 2 0 0 1 2 2v11H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h13v3" /><path d="M15 11h5v4h-5a2 2 0 0 1 0-4Z" /></template>
    <template v-else-if="name === 'arrow-right'"><path d="M5 12h14M13 6l6 6-6 6" /></template>
    <template v-else-if="name === 'trend'"><path d="m4 17 5-5 4 4 7-8" /><path d="M15 8h5v5" /></template>
    <template v-else-if="name === 'more'"><circle cx="5" cy="12" r="1" fill="currentColor" stroke="none" /><circle cx="12" cy="12" r="1" fill="currentColor" stroke="none" /><circle cx="19" cy="12" r="1" fill="currentColor" stroke="none" /></template>
    <template v-else-if="name === 'edit'"><path d="m14 5 5 5M4 20l4-1 11-11a2 2 0 0 0-3-3L5 16l-1 4Z" /></template>
    <template v-else-if="name === 'trash'"><path d="M4 7h16M9 3h6l1 4H8l1-4ZM7 7l1 14h8l1-14M10 11v6m4-6v6" /></template>
    <template v-else-if="name === 'close'"><path d="m6 6 12 12M18 6 6 18" /></template>
    <template v-else-if="name === 'menu'"><path d="M4 7h16M4 12h16M4 17h16" /></template>
    <template v-else-if="name === 'logout'"><path d="M10 17l5-5-5-5M15 12H3" /><path d="M13 4h5a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-5" /></template>
    <template v-else><circle cx="12" cy="12" r="8" /></template>
  </svg>
</template>

<style scoped>
svg { stroke: currentColor; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; flex: 0 0 auto; }
</style>
