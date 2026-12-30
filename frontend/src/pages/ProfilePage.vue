<script setup lang="ts">
import { computed, onActivated, onDeactivated, ref, watch } from 'vue'
import ImportSettingsCard from '../components/ImportSettingsCard.vue'
import PageHeader from '../components/PageHeader.vue'
import { formatDate } from '../format'
import { t } from '../i18n'
import { api, type ShortcutKey } from '../services/api'
import { showError, showToast, useAction } from '../store/action'
import { accounts, authOptions, categories, isReadOnlyGuest, profile } from '../store/state'
import type { ManagedUser } from '../types'

const shortcutEndpoint = `${window.location.origin}/api/shortcut/transactions`
const shortcutExample = computed(() => JSON.stringify({
  category: categories.value.find((item) => item.active && item.type === 'expense')?.name ?? 'Hrana',
  account: accounts.value.find((item) => item.active && item.type !== 'investment')?.name ?? 'Gotovina',
  amount: 12.5,
}))

// The form edits a copy: an unsaved name or language must not leak into the app.
const draft = ref({ ...profile.value })
watch(profile, (value) => { draft.value = { ...value } })

const { busy: profileBusy, run: runProfile } = useAction()
const saveProfile = async () => {
  if (!draft.value.displayName.trim() || !draft.value.username.trim() || !draft.value.initials.trim()) { showToast('Ime, uporabniško ime in začetnice so obvezni.'); return }
  await runProfile('Profila ni bilo mogoče shraniti.', async () => {
    profile.value = await api.updateProfile(draft.value)
    users.value = users.value.map((item) => item.id === profile.value.id ? { ...item, username: profile.value.username, displayName: profile.value.displayName } : item)
    showToast('Profil je posodobljen.')
  })
}

// Keys, passwords and users exist only when the server uses signing in.
const hasLogin = computed(() => authOptions.value.login && !isReadOnlyGuest.value)
const managesUsers = computed(() => hasLogin.value && !!profile.value.isAdmin)

const emptyPassword = () => ({ current: '', next: '', repeat: '' })
const passwordForm = ref(emptyPassword())
const { busy: passwordBusy, run: runPassword } = useAction()
const changePassword = async () => {
  if (passwordForm.value.next !== passwordForm.value.repeat) { showToast('Novi gesli se ne ujemata.'); return }
  await runPassword('Gesla ni bilo mogoče spremeniti.', async () => {
    await api.changePassword(passwordForm.value.current, passwordForm.value.next)
    passwordForm.value = emptyPassword()
    showToast('Geslo je spremenjeno. Prijave na drugih napravah so končane.')
  })
}

const users = ref<ManagedUser[]>([])
const newUserForm = ref({ username: '', password: '' })
const { busy: userBusy, run: runUser } = useAction()
const createNewUser = () => runUser('Uporabnika ni bilo mogoče ustvariti.', async () => {
  await api.createUser(newUserForm.value.username, newUserForm.value.password)
  newUserForm.value = { username: '', password: '' }
  showToast('Uporabnik je ustvarjen.')
  users.value = await api.users()
})
// A forgotten password: the administrator sets a temporary one.
const passwordReset = ref({ id: 0, password: '' })
const toggleReset = (user: ManagedUser) => { passwordReset.value = { id: passwordReset.value.id === user.id ? 0 : user.id, password: '' } }
const resetPassword = (user: ManagedUser) => runUser('Gesla ni bilo mogoče spremeniti.', async () => {
  await api.resetUserPassword(user.id, passwordReset.value.password)
  passwordReset.value = { id: 0, password: '' }
  showToast('Novo geslo je nastavljeno. Uporabnik je odjavljen na vseh napravah.')
})
const removeUser = async (user: ManagedUser) => {
  if (userBusy.value || !window.confirm(t(`Izbrišem uporabnika @${user.username} in vse njegove podatke? Tega ni mogoče razveljaviti.`))) return
  await runUser('Uporabnika ni bilo mogoče izbrisati.', async () => {
    await api.deleteUser(user.id)
    users.value = users.value.filter((item) => item.id !== user.id)
    showToast('Uporabnik je izbrisan.')
  })
}

const shortcutKeys = ref<ShortcutKey[]>([])
const shortcutKeyName = ref('iPhone')
const createdShortcutKey = ref('')
const { busy: shortcutBusy, run: runShortcut } = useAction()
const createShortcutKey = () => runShortcut('Ključa ni bilo mogoče ustvariti.', async () => {
  createdShortcutKey.value = ''
  const created = await api.createShortcutKey(shortcutKeyName.value.trim())
  createdShortcutKey.value = created.key ?? ''
  showToast('API ključ je ustvarjen. Shrani ga zdaj, prikazan bo samo enkrat.')
  shortcutKeys.value = await api.shortcutKeys()
})
const revokeShortcutKey = async (key: ShortcutKey) => {
  if (shortcutBusy.value || !window.confirm(t(`Prekličem ključ »${key.name}«? Bližnjica z njim ne bo več delovala.`))) return
  await runShortcut('Ključa ni bilo mogoče preklicati.', async () => {
    await api.deleteShortcutKey(key.id)
    shortcutKeys.value = shortcutKeys.value.filter((item) => item.id !== key.id)
    createdShortcutKey.value = ''
    showToast('API ključ je preklican.')
  })
}
const copyShortcutKey = async () => {
  try {
    await navigator.clipboard.writeText(createdShortcutKey.value)
    showToast('API ključ je kopiran.')
  } catch { showToast('Označi in ročno kopiraj ključ iz polja.') }
}

onActivated(async () => {
  if (hasLogin.value) {
    try { shortcutKeys.value = await api.shortcutKeys() }
    catch (error) { showError(error, 'Ključev ni bilo mogoče naložiti.') }
  }
  if (managesUsers.value) {
    try { users.value = await api.users() }
    catch (error) { showError(error, 'Uporabnikov ni bilo mogoče naložiti.') }
  }
})
// The page stays in memory, secrets on it must not.
onDeactivated(() => {
  createdShortcutKey.value = ''
  passwordForm.value = emptyPassword()
  newUserForm.value = { username: '', password: '' }
  passwordReset.value = { id: 0, password: '' }
})
</script>

<template>
  <PageHeader title="Profil">
    <button v-if="!isReadOnlyGuest" class="primary-button" type="button" :disabled="profileBusy" @click="saveProfile">Shrani profil</button>
  </PageHeader>

  <section class="profile-layout">
    <article class="panel profile-card"><div class="profile-identity"><span class="profile-avatar">{{ profile.initials }}</span><div><span class="eyebrow">Aktivni uporabnik</span><h2>{{ profile.displayName }}</h2><p>@{{ profile.username }}</p></div></div><div class="profile-facts"><span><small>Valuta</small><strong>{{ profile.defaultCurrency }}</strong></span><span><small>Jezik</small><strong>{{ profile.language === 'en' ? 'ANG' : 'SLO' }}</strong></span><span><small>Časovni pas</small><strong>{{ profile.timezone }}</strong></span></div></article>
    <article class="panel profile-form"><div class="panel-header"><div><span class="eyebrow">Osnovni podatki</span><h2>Osebni profil</h2></div></div><div class="transaction-form"><label><span>Prikazno ime</span><input v-model="draft.displayName" :disabled="isReadOnlyGuest" type="text" maxlength="80" /></label><div class="form-grid"><label><span>Uporabniško ime</span><input v-model="draft.username" :disabled="isReadOnlyGuest" type="text" maxlength="40" /></label><label><span>Začetnice</span><input v-model="draft.initials" :disabled="isReadOnlyGuest" type="text" maxlength="3" /></label></div><div class="form-grid"><label><span>Privzeta valuta</span><select v-model="draft.defaultCurrency" :disabled="isReadOnlyGuest"><option value="EUR">EUR (€)</option><option value="USD">USD ($)</option><option value="GBP">GBP (£)</option><option value="CHF">CHF</option><option value="HUF">HUF (Ft)</option></select></label><label><span>Jezik aplikacije</span><select v-model="draft.language" :disabled="isReadOnlyGuest"><option value="sl">SLO — Slovenščina</option><option value="en">ANG — English</option></select></label></div><p class="form-hint">Valuta je samo prikazna oznaka. Zneski se ne preračunajo.</p></div></article>
    <ImportSettingsCard v-if="profile.isAdmin" />
    <article v-if="hasLogin" class="panel profile-form"><div class="panel-header"><div><span class="eyebrow">Varnost</span><h2>Zamenjava gesla</h2></div></div><form class="transaction-form" @submit.prevent="changePassword"><input class="sr-only" type="text" autocomplete="username" :value="profile.username" readonly tabindex="-1" aria-hidden="true" /><label><span>Trenutno geslo</span><input v-model="passwordForm.current" type="password" autocomplete="current-password" required /></label><div class="form-grid"><label><span>Novo geslo</span><input v-model="passwordForm.next" type="password" minlength="10" maxlength="200" autocomplete="new-password" required /></label><label><span>Ponovi novo geslo</span><input v-model="passwordForm.repeat" type="password" minlength="10" maxlength="200" autocomplete="new-password" required /></label></div><p class="form-hint">Najmanj 10 znakov. Po zamenjavi se prijave na drugih napravah končajo.</p><button class="primary-button" type="submit" :disabled="passwordBusy">Zamenjaj geslo</button></form></article>
    <article v-if="managesUsers" class="panel profile-form"><div class="panel-header"><div><span class="eyebrow">Skrbnik</span><h2>Uporabniki</h2></div></div><div class="shortcut-key-list">
      <div v-for="user in users" :key="user.id" class="user-row">
        <span><strong>{{ user.displayName }}</strong><small>@{{ user.username }}</small></span>
        <span v-if="user.isAdmin" class="status-pill">Skrbnik</span>
        <span v-else class="user-actions"><button class="text-button" type="button" :disabled="userBusy" :aria-expanded="passwordReset.id === user.id" @click="toggleReset(user)">Novo geslo</button><button class="text-button danger-text" type="button" :disabled="userBusy" @click="removeUser(user)">Izbriši</button></span>
        <form v-if="passwordReset.id === user.id" class="shortcut-key-create" @submit.prevent="resetPassword(user)"><label :for="`reset-${user.id}`">Začasno geslo</label><input :id="`reset-${user.id}`" v-model="passwordReset.password" type="password" minlength="10" maxlength="200" autocomplete="new-password" required :placeholder="t('Začasno geslo, najmanj 10 znakov')" /><button class="primary-button" type="submit" :disabled="userBusy">Nastavi geslo</button></form>
      </div>
    </div></article>
    <article v-if="managesUsers" class="panel profile-form"><div class="panel-header"><div><span class="eyebrow">Skrbnik</span><h2>Nov uporabnik</h2></div></div><form class="transaction-form" @submit.prevent="createNewUser"><label><span>Uporabniško ime</span><input v-model="newUserForm.username" autocomplete="off" minlength="3" maxlength="40" required /></label><label><span>Začasno geslo</span><input v-model="newUserForm.password" type="password" minlength="10" maxlength="200" autocomplete="new-password" required /></label><p class="form-hint">Začne s praznim profilom v tvojem jeziku. Geslo si nato zamenja sam v svojem profilu.</p><button class="primary-button" type="submit" :disabled="userBusy">{{ userBusy ? 'Ustvarjam …' : 'Ustvari uporabnika' }}</button></form></article>
    <article v-if="hasLogin" class="panel profile-keys">
      <div class="panel-header"><div><span class="eyebrow">Bližnjice</span><h2>API ključi</h2></div></div>
      <p>Bližnjica s ključem lahko v tvoj profil samo doda prihodek ali odhodek.</p>
      <form class="shortcut-key-create" @submit.prevent="createShortcutKey"><label for="shortcut-key-name">Ime ključa</label><input id="shortcut-key-name" v-model="shortcutKeyName" maxlength="80" required placeholder="iPhone" /><button class="primary-button" type="submit" :disabled="shortcutBusy">Ustvari ključ</button></form>
      <div v-if="createdShortcutKey" class="shortcut-key-secret"><strong>Nov ključ — prikazan je samo zdaj</strong><div><input :value="createdShortcutKey" readonly aria-label="Nov API ključ" @focus="($event.target as HTMLInputElement).select()" /><button class="secondary-button" type="button" @click="copyShortcutKey">Kopiraj</button></div><small>Shrani ga v bližnjico, preden zapustiš to stran.</small></div>
      <div class="shortcut-key-list"><div v-for="key in shortcutKeys" :key="key.id"><span><strong>{{ key.name }}</strong><small>{{ key.prefix }}… · {{ t('ustvarjen') }} {{ formatDate(key.createdAt.slice(0, 10)) }}</small></span><button class="text-button danger-text" type="button" :disabled="shortcutBusy" @click="revokeShortcutKey(key)">Prekliči ključ</button></div><p v-if="!shortcutKeys.length">Ni aktivnih ključev.</p></div>
      <details class="shortcut-help"><summary>Nastavitev Apple Shortcuts</summary><dl><dt>Naslov (POST)</dt><dd><code>{{ shortcutEndpoint }}</code></dd><dt>Glava</dt><dd><code>Authorization: Bearer {{ createdShortcutKey || '…' }}</code></dd><dt>Telo JSON</dt><dd><code>{{ shortcutExample }}</code></dd></dl><p>Kategorija in račun naj imata enako ime kot v aplikaciji. Znesek je vedno pozitiven.</p></details>
    </article>
  </section>
</template>
