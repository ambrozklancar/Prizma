import { language } from './i18n'

export const localizeFieldError = (event: Event) => {
  const field = event.target
  if (!(field instanceof HTMLInputElement || field instanceof HTMLSelectElement)) return
  const english = language.value === 'en'
  const formatBound = (value: string) => {
    const number = Number(value)
    return Number.isFinite(number) ? new Intl.NumberFormat(english ? 'en-GB' : 'sl-SI', { maximumFractionDigits: 8 }).format(number) : value
  }
  const message = field.validity.valueMissing
    ? (english ? 'Complete this field.' : 'Izpolni to polje.')
    : field.validity.rangeUnderflow
      ? (field.name === 'amount' ? (english ? 'The minimum amount is 0.01.' : 'Najmanjši znesek je 0,01.') : (english ? `The minimum is ${formatBound(field.getAttribute('min') ?? '')}.` : `Najmanjša vrednost je ${formatBound(field.getAttribute('min') ?? '')}.`))
      : field.validity.rangeOverflow
        ? (english ? `The maximum is ${formatBound(field.getAttribute('max') ?? '')}.` : `Največja vrednost je ${formatBound(field.getAttribute('max') ?? '')}.`)
        : field.validity.stepMismatch
          ? (english ? `Use increments of ${formatBound(field.getAttribute('step') ?? '1')}.` : `Uporabi korak ${formatBound(field.getAttribute('step') ?? '1')}.`)
          : (english ? 'Check the value entered.' : 'Preveri vneseno vrednost.')
  field.setCustomValidity(message)
}

export const clearFieldError = (event: Event) => {
  const field = event.target
  if (field instanceof HTMLInputElement || field instanceof HTMLSelectElement) field.setCustomValidity('')
}

