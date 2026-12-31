import { createApp } from 'vue'
import { createWebHistory } from 'vue-router'

import App from '@/App.vue'
import { newRouter } from '@/router'
import '@/styles.css'

createApp(App)
  .use(newRouter(createWebHistory(import.meta.env.BASE_URL)))
  .mount('#app')
