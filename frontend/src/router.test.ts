import { flushPromises, mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'
import { createMemoryHistory } from 'vue-router'

import App from '@/App.vue'
import { newRouter } from '@/router'

it.each([
  ['/', 'My applications'],
  ['/applications/7', 'One application'],
  ['/applications/7/letter', 'Motivation letter'],
  ['/companies', 'Companies'],
  ['/companies/7', 'One company'],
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
