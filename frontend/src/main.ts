import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
import { modalFocus } from './modalFocus'
import { installInterfaceTranslations } from './i18n'

createApp(App).directive('modal-focus', modalFocus).mount('#app')
installInterfaceTranslations()
