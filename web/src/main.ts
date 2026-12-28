import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createMingYueLocale, ensureLiquidDefsRoot, vMyGlass } from '@mingyue-ui/vue'
import { currentLocale } from './i18n'
import App from './App.vue'
import router from './router'
import './assets/main.css'
import { initCachedTheme } from './utils/theme'

initCachedTheme()
ensureLiquidDefsRoot()

const app = createApp(App)
app.use(createMingYueLocale({ locale: () => currentLocale.value === 'en-US' ? 'en' : currentLocale.value }))
app.directive('my-glass', vMyGlass)
app.use(createPinia())
app.use(router)
app.mount('#app')
