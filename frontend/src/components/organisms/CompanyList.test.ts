import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import { ApiError } from '@/api/client'
import * as api from '@/api/companies'
import { aCompany } from '@/companies/builder'
import CompanyList from '@/components/organisms/CompanyList.vue'
import SearchField from '@/components/molecules/SearchField.vue'

async function open(address = '/') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', component: CompanyList },
      { path: '/companies/:id', component: CompanyList },
    ],
  })
  await router.push(address)
  const list = mount(CompanyList, { global: { plugins: [router] } })
  await flushPromises()
  return { list, router }
}

const button = (list: Awaited<ReturnType<typeof open>>['list'], text: string) =>
  list.findAll('button').find((one) => one.text().startsWith(text))

describe('CompanyList', () => {
  beforeEach(() => {
    vi.spyOn(api, 'getCompanies').mockResolvedValue({
      all: 120,
      mine: 1,
      broken: 0,
      refused: 0,
      toCheck: 0,
      pageSize: 50,
      companies: [aCompany({ name: 'Example B.V.' })],
    })
  })

  it('shows all companies first', async () => {
    const { list } = await open()
    expect(api.getCompanies).toHaveBeenCalledWith('all', '', 1)
    expect(list.get('tbody a').text()).toBe('Example B.V.')
  })

  it('takes the tab, the search and the page from the address', async () => {
    await open('/?show=mine&search=bakery&page=2')
    expect(api.getCompanies).toHaveBeenCalledWith('mine', 'bakery', 2)
  })

  it.each(['0', '-3', 'x'])('opens the first page for page %s', async (page) => {
    await open(`/?page=${page}`)
    expect(api.getCompanies).toHaveBeenCalledWith('all', '', 1)
  })

  it('asks for the next page', async () => {
    const { list } = await open()
    await button(list, 'Next')?.trigger('click')
    await flushPromises()
    expect(api.getCompanies).toHaveBeenLastCalledWith('all', '', 2)
  })

  it('goes back to the first page with another tab', async () => {
    const { list, router } = await open('/?page=2&search=a')
    await button(list, 'my companies')?.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ show: 'mine', search: 'a' })
  })

  it('puts the search in the address', async () => {
    const { list, router } = await open('/?page=2')
    list.getComponent(SearchField).vm.$emit('search', 'bakery')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ search: 'bakery' })
  })

  it('says so when nothing is found', async () => {
    vi.spyOn(api, 'getCompanies').mockResolvedValue({
      all: 0,
      mine: 0,
      broken: 0,
      refused: 0,
      toCheck: 0,
      pageSize: 50,
      companies: [],
    })
    expect((await open()).list.text()).toContain('Nothing here.')
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'getCompanies').mockRejectedValue(new ApiError(500, 'It is down.'))
    expect((await open()).list.get('[role=alert]').text()).toBe('It is down.')
  })
})

describe('CompanyList, blocks the app', () => {
  it('has its own tab', async () => {
    vi.spyOn(api, 'getCompanies').mockResolvedValue({
      all: 1,
      mine: 0,
      broken: 0,
      refused: 1,
      toCheck: 1,
      pageSize: 50,
      companies: [aCompany({ needsCheck: true })],
    })
    const { list, router } = await open()
    await button(list, 'blocks the app')?.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ show: 'refused' })
  })
})

describe('CompanyList, to check by hand', () => {
  it('takes a company that I looked at out of the list', async () => {
    const counts = { all: 1, mine: 0, broken: 0, refused: 0, pageSize: 50 }
    vi.spyOn(api, 'getCompanies')
      .mockResolvedValueOnce({ ...counts, toCheck: 1, companies: [aCompany({ needsCheck: true })] })
      .mockResolvedValueOnce({ ...counts, toCheck: 0, companies: [] })
    const lookAt = vi.spyOn(api, 'lookAt').mockResolvedValue(aCompany())
    const { list } = await open('/?show=toCheck')
    await button(list, 'I looked')?.trigger('click')
    await flushPromises()
    expect(lookAt).toHaveBeenCalledWith('7')
    expect(list.text()).toContain('Nothing here.')
  })
})
