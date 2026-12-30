import { ref } from 'vue'

// Charts draw in a narrower viewBox on a phone, so that their text stays readable.
const query = window.matchMedia('(max-width: 680px)')
export const compact = ref(query.matches)
query.addEventListener('change', (event) => { compact.value = event.matches })
