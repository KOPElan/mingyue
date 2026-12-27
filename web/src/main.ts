import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { MingYueUIPlugin, ensureLiquidDefsRoot } from '@mingyue-ui/vue'
import App from './App.vue'
import router from './router'
import './assets/main.css'
import { vLiquidGlass } from './utils/liquidGlass'
import { initCachedTheme } from './utils/theme'

initCachedTheme()
ensureLiquidDefsRoot()

const app = createApp(App)
app.use(MingYueUIPlugin)
app.directive('liquid-glass', vLiquidGlass)
app.use(createPinia())
app.use(router)
app.mount('#app')
