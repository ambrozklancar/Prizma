<script setup lang="ts">
import { ref } from 'vue'
import { authBusy, authMessage, authState, signIn, signInAsGuest, start } from '../store/session'
import { authOptions } from '../store/state'

const form = ref({ username: '', password: '' })

const submit = async () => {
  await signIn(form.value.username, form.value.password)
  form.value.password = ''
}
</script>

<template>
  <main class="login-screen">
    <p v-if="authState === 'loading'">Pripravljam prijavo …</p>
    <section v-else-if="authState === 'unreachable'" class="login-card" role="alert">
      <div class="brand"><span class="brand-mark"><span />P</span><div><strong>Prizma</strong><small>osebne finance</small></div></div>
      <div><span class="eyebrow">Povezava</span><h1>Strežnik ni dosegljiv</h1><p>Podatkov trenutno ni mogoče naložiti. Preveri povezavo in poskusi znova.</p></div>
      <button class="primary-button" type="button" @click="start">Poskusi znova</button>
    </section>
    <form v-else class="login-card" @submit.prevent="submit">
      <div class="brand"><span class="brand-mark"><span />P</span><div><strong>Prizma</strong><small>osebne finance</small></div></div>
      <div><span class="eyebrow">Zaseben dostop</span><h1>Prijava</h1><p>Prijavi se za ogled svojih finančnih podatkov.</p></div>
      <label><span>Uporabniško ime</span><input v-model="form.username" autocomplete="username" required autofocus /></label>
      <label><span>Geslo</span><input v-model="form.password" type="password" autocomplete="current-password" required /></label>
      <p v-if="authMessage" class="form-error" role="alert">{{ authMessage }}</p>
      <button class="primary-button" :disabled="authBusy" type="submit">{{ authBusy ? 'Prijavljam …' : 'Prijavi se' }}</button>
      <template v-if="authOptions.guest">
        <div class="login-divider"><span>ali</span></div>
        <button class="secondary-button login-guest-button" :disabled="authBusy" type="button" @click="signInAsGuest">Nadaljuj kot gost</button>
        <p class="login-guest-note">Ogled namišljenih podatkov · brez možnosti urejanja</p>
      </template>
    </form>
  </main>
</template>
