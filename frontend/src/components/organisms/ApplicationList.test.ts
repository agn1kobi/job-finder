import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import * as api from '@/api/applications'
import * as proposals from '@/api/proposals'
import { anApplication } from '@/applications/builder'
import ApplicationList from '@/components/organisms/ApplicationList.vue'

async function open(address = '/') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/', component: ApplicationList }],
  })
  await router.push(address)
  const list = mount(ApplicationList, { global: { plugins: [router] } })
  await flushPromises()
  return { list, router }
}

function serverHas(...rows: api.Application[]) {
  vi.spyOn(api, 'getApplications').mockResolvedValue(rows)
}

describe('ApplicationList', () => {
  beforeEach(() => {
    vi.spyOn(proposals, 'getEmailNews').mockResolvedValue({ proposals: [], unmatched: [] })
    serverHas(
      anApplication({ id: '1', company: 'Old', dateApplied: '2026-11-01' }),
      anApplication({ id: '2', company: 'New', dateApplied: '2026-12-01' }),
      anApplication({
        id: '3',
        company: 'Gone',
        dateApplied: '2026-10-01',
        stage: 'rejected',
        nextStages: null,
      }),
    )
  })

  const companies = (list: Awaited<ReturnType<typeof open>>['list']) =>
    list.findAll('tbody tr').map((row) => row.get('td').text())

  it('shows the newest first', async () => {
    const { list } = await open()
    expect(companies(list)).toEqual(['New', 'Old', 'Gone'])
  })

  it('takes the tab and the order from the address', async () => {
    const { list } = await open('/?show=applied&sort=applied')
    expect(companies(list)).toEqual(['Old', 'New'])
  })

  it('puts the tab in the address', async () => {
    const { list, router } = await open('/?sort=company')
    await list.findAll('nav button')[1]?.trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.query).toEqual({ sort: 'company', show: 'waits long' })
  })

  it('moves a row to its new tab without loading the list again', async () => {
    vi.spyOn(api, 'moveTo').mockResolvedValue(anApplication({ id: '2', stage: 'rejected' }))
    const { list } = await open('/?show=applied')
    await list.get('tbody button').trigger('click')
    await flushPromises()
    expect(companies(list)).toEqual(['Old'])
    expect(api.getApplications).toHaveBeenCalledTimes(1)
  })

  it('says so when a tab is empty', async () => {
    const { list } = await open('/?show=skipped')
    expect(list.text()).toContain('Nothing here.')
  })

  it('shows the first 50, and the rest after a click', async () => {
    serverHas(...Array.from({ length: 51 }, (_, i) => anApplication({ id: String(i) })))
    const { list } = await open()
    expect(companies(list)).toHaveLength(50)
    const showAll = list.findAll('button').find((button) => button.text() === 'Show all 51')
    await showAll?.trigger('click')
    expect(companies(list)).toHaveLength(51)
  })
})
