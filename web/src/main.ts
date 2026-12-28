import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { ensureLiquidDefsRoot, vMyGlass } from '@mingyue-ui/vue'
import App from './App.vue'
import router from './router'
import './assets/main.css'
import { initCachedTheme } from './utils/theme'

initCachedTheme()
ensureLiquidDefsRoot()

const app = createApp(App)
app.directive('my-glass', vMyGlass)
app.use(createPinia())
app.use(router)
app.mount('#app')
