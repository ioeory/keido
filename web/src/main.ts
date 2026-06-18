import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import { useAuthStore } from './stores/auth'
import { useAppStore } from './stores/app'
import { i18n } from './i18n'
import './styles/main.css'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)
app.use(i18n)

const auth = useAuthStore()
const appStore = useAppStore()

appStore.initTheme()
void appStore.fetchPublicSettings()

auth.fetchMe().finally(async () => {
  if (auth.isLoggedIn) {
    await appStore.loadUserSettings()
  }
  app.mount('#app')
})
