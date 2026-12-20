import { createApp } from 'vue'
import { VueQueryPlugin, QueryClient } from '@tanstack/vue-query'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'

import './style.css'

async function startApp() {
  if (import.meta.env.DEV || import.meta.env.MODE === 'preview') {
    const { worker } = await import('./mocks/browser')
    await worker.start({ onUnhandledRequest: 'bypass' })
  }

  const app = createApp(App)
  const queryClient = new QueryClient()

  app.use(createPinia())
  app.use(router)
  app.use(VueQueryPlugin, { queryClient })

  app.mount('#app')
}

void startApp()
