import { ref } from 'vue'
import { ApiError } from '../services/api'

export const toast = ref('')
let toastTimer: number | undefined

export const showToast = (message: string) => {
  window.clearTimeout(toastTimer)
  toast.value = message
  toastTimer = window.setTimeout(() => { toast.value = '' }, 3500)
}

// Requests of an ended session need no message: the login screen explains it.
const isSilent = (error: unknown) => error instanceof ApiError && (error.kind === 'cancelled' || error.kind === 'session')

export const errorMessage = (error: unknown, fallback: string) => error instanceof Error && error.message ? error.message : fallback

export const showError = (error: unknown, fallback: string) => {
  if (!isSilent(error)) showToast(errorMessage(error, fallback))
}

// One action at a time: a double click must not save the same record twice.
export const useAction = () => {
  const busy = ref(false)
  const run = async (fallback: string, action: () => Promise<void>): Promise<boolean> => {
    if (busy.value) return false
    busy.value = true
    try {
      await action()
      return true
    } catch (error) {
      showError(error, fallback)
      return false
    } finally { busy.value = false }
  }
  return { busy, run }
}
