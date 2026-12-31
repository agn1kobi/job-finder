import { createRouter, type RouterHistory } from 'vue-router'

import ApplicationPage from '@/pages/ApplicationPage.vue'
import ApplicationsPage from '@/pages/ApplicationsPage.vue'
import CompanyPage from '@/pages/CompanyPage.vue'
import CompaniesPage from '@/pages/CompaniesPage.vue'
import DataPage from '@/pages/DataPage.vue'
import ProposalsPage from '@/pages/ProposalsPage.vue'

export const newRouter = (history: RouterHistory) =>
  createRouter({
    history,
    routes: [
      { path: '/', component: ApplicationsPage },
      { path: '/applications/:id', component: ApplicationPage, props: true },
      { path: '/companies', component: CompaniesPage },
      { path: '/companies/:id', component: CompanyPage, props: true },
      { path: '/data', component: DataPage },
      { path: '/proposals', component: ProposalsPage },
      { path: '/:other(.*)', redirect: '/' },
    ],
  })
