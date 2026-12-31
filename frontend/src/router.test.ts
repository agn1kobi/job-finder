import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '@/App.vue'
import { newRouter } from '@/router'

it.each([
  ['/', 'My applications'],
  ['/proposals', 'Proposed changes'],
  ['/applications/7', 'One application'],
  ['/companies', 'Companies'],
  ['/companies/7', 'One company'],
  ['/data', 'Data'],
  ['/unknown', 'My applications'],
])('%s opens "%s"', async (address, title) => {
  vi.stubGlobal(
    'fetch',
    vi.fn(() => Promise.resolve(new Response('{}', { status: 500 }))),
  )
  const router = newRouter(createMemoryHistory())
  await router.push(address)
  const app = mount(App, { global: { plugins: [router] } })
  await flushPromises()
  expect(app.get('h1').text()).toBe(title)
})
