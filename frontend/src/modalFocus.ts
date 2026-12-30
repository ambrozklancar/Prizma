import type { Directive } from 'vue'

const focusable = 'button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), a[href], summary, [tabindex]:not([tabindex="-1"])'
const states = new WeakMap<HTMLElement, { keydown: (event: KeyboardEvent) => void; previous: HTMLElement | null; frame: number }>()

/** Keep keyboard interaction within the currently open modal and restore its trigger on close. */
export const modalFocus: Directive<HTMLElement> = {
  mounted(backdrop) {
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const activeModal = () => Array.from(document.querySelectorAll<HTMLElement>('.modal-backdrop')).at(-1) === backdrop
    const controls = () => Array.from(backdrop.querySelectorAll<HTMLElement>(focusable)).filter((element) => element.getClientRects().length > 0)
    const keydown = (event: KeyboardEvent) => {
      if (!activeModal()) return
      if (event.key === 'Escape') {
        event.preventDefault()
        event.stopPropagation()
        backdrop.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
      } else if (event.key === 'Tab') {
        const items = controls()
        if (!items.length) { event.preventDefault(); return }
        const first = items[0]
        const last = items[items.length - 1]
        if (!backdrop.contains(document.activeElement) || (event.shiftKey && document.activeElement === first)) {
          event.preventDefault(); (event.shiftKey ? last : first)?.focus()
        } else if (!event.shiftKey && document.activeElement === last) {
          event.preventDefault(); first?.focus()
        }
      }
    }
    document.addEventListener('keydown', keydown, true)
    const frame = requestAnimationFrame(() => {
      if (!backdrop.isConnected || !activeModal()) return
      const initial = backdrop.querySelector<HTMLElement>('[autofocus]') ?? controls()[0]
      initial?.focus()
    })
    states.set(backdrop, { keydown, previous, frame })
  },
  unmounted(backdrop) {
    const state = states.get(backdrop)
    if (!state) return
    cancelAnimationFrame(state.frame)
    document.removeEventListener('keydown', state.keydown, true)
    if (state.previous?.isConnected) state.previous.focus()
    states.delete(backdrop)
  },
}
