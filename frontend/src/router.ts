import { createRouter, type RouterHistory } from 'vue-router'

import ApplicationPage from '@/pages/ApplicationPage.vue'
import ApplicationsPage from '@/pages/ApplicationsPage.vue'
import ProposalsPage from '@/pages/ProposalsPage.vue'

export const newRouter = (history: RouterHistory) =>
  createRouter({
    history,
    routes: [
      { path: '/', component: ApplicationsPage },
      { path: '/applications/:id', component: ApplicationPage, props: true },
      { path: '/proposals', component: ProposalsPage },
      { path: '/:other(.*)', redirect: '/' },
    ],
  })
