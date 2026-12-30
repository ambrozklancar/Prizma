import { ref } from 'vue'
import { api, ApiError, cancelRequests, onSessionEnded } from '../services/api'
import { registerFinanceTools } from '../webmcp'
import { errorMessage } from './action'
import { loadAll } from './data'
import { authOptions, categoryForType, clearState, guestUsername, isReadOnlyGuest, profile } from './state'
import { closeTransactionModal, saveTransaction } from './transactions'

export const authState = ref<'loading' | 'unreachable' | 'login' | 'ready'>('loading')
export const authBusy = ref(false)
export const authMessage = ref('')

let unregisterFinanceTools: () => void = () => undefined

const enter = async () => {
  await loadAll()
  authState.value = 'ready'
  unregisterFinanceTools()
  // The demo profile cannot save anything, so it offers no tools either.
  unregisterFinanceTools = isReadOnlyGuest.value ? () => undefined : registerFinanceTools(saveTransaction, categoryForType)
}

// Nothing of the previous user may stay in memory, including answers on their way.
const leave = (state: 'login' | 'unreachable', message = '') => {
  cancelRequests()
  unregisterFinanceTools()
  unregisterFinanceTools = () => undefined
  closeTransactionModal()
  clearState()
  authMessage.value = message
  authState.value = state
}

// Only 401 means "not signed in". Any other failure keeps the login form hidden,
// because signing in would not help.
export const start = async () => {
  authState.value = 'loading'
  authMessage.value = ''
  try {
    authOptions.value = await api.authOptions()
    profile.value = await api.me()
    await enter()
  } catch (error) {
    leave(error instanceof ApiError && error.status === 401 ? 'login' : 'unreachable')
  }
}

export const signIn = async (username: string, password: string): Promise<boolean> => {
  if (authBusy.value) return false
  authBusy.value = true
  authMessage.value = ''
  try {
    profile.value = await api.login(username, password)
  } catch (error) {
    authMessage.value = errorMessage(error, 'Prijava ni uspela.')
    authBusy.value = false
    return false
  }
  try {
    await enter()
    return true
  } catch {
    leave('unreachable')
    return false
  } finally { authBusy.value = false }
}

export const signInAsGuest = () => signIn(guestUsername, guestUsername)

export const signOut = async () => {
  leave('login')
  authBusy.value = true
  try { await api.logout() }
  catch { authMessage.value = 'Strežnik ni potrdil odjave. Na skupni napravi zapri brskalnik ali poskusi znova.' }
  finally { authBusy.value = false }
}

onSessionEnded(() => {
  if (authState.value === 'ready') leave('login', 'Seja je potekla. Prijavi se znova.')
})
