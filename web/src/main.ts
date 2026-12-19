import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import './assets/main.css'
import { initCachedTheme } from './utils/theme'

initCachedTheme()

const app = createApp(App)
app.use(createPinia())
app.use(router)
app.mount('#app')
