import { createRouter, type RouterHistory } from 'vue-router'

import ApplicationPage from '@/pages/ApplicationPage.vue'
import ApplicationsPage from '@/pages/ApplicationsPage.vue'
import CompanyPage from '@/pages/CompanyPage.vue'
import CompaniesPage from '@/pages/CompaniesPage.vue'
import LetterPage from '@/pages/LetterPage.vue'

export const newRouter = (history: RouterHistory) =>
  createRouter({
    history,
    routes: [
      { path: '/', component: ApplicationsPage },
      { path: '/applications/:id', component: ApplicationPage, props: true },
      { path: '/applications/:id/letter', component: LetterPage, props: true },
      { path: '/companies', component: CompaniesPage },
      { path: '/companies/:id', component: CompanyPage, props: true },
      { path: '/:other(.*)', redirect: '/' },
    ],
  })
