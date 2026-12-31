import { createRouter, createWebHistory } from 'vue-router'

import ApplicationsPage from '@/pages/ApplicationsPage.vue'

export const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [{ path: '/', component: ApplicationsPage }],
})
