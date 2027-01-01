import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import * as api from '@/api/applications'
import * as emails from '@/api/emails'
import { ApiError } from '@/api/client'
import { anApplication } from '@/applications/builder'
import ApplicationList from '@/components/organisms/ApplicationList.vue'
import { anUnclearEmail } from '@/emails/builder'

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

const companies = (list: Awaited<ReturnType<typeof open>>['list']) =>
  list.findAll('tbody tr').map((row) => row.get('td').text())

describe('ApplicationList', () => {
  beforeEach(() => {
    vi.spyOn(emails, 'getUnclearEmails').mockResolvedValue([])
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

  it('shows the last applied first when no job has a date', async () => {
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

describe('the order of ApplicationList', () => {
  beforeEach(() => {
    vi.spyOn(emails, 'getUnclearEmails').mockResolvedValue([])
  })

  it.each(['all', 'to apply', 'applied'])('shows the last posted first in the tab %s', async (tab) => {
    const stage = tab === 'applied' ? 'applied' : 'to apply'
    serverHas(
      anApplication({ id: '1', company: 'Old', stage, postedOn: '2026-12-01', dateApplied: '2026-12-22' }),
      anApplication({ id: '2', company: 'New', stage, postedOn: '2026-12-20', dateApplied: '2026-12-21' }),
    )
    const { list } = await open(`/?show=${tab}`)
    expect(companies(list)).toEqual(['New', 'Old'])
  })
})

describe('the days column of ApplicationList', () => {
  const headers = (list: Awaited<ReturnType<typeof open>>['list']) =>
    list.findAll('th').map((header) => header.text())

  beforeEach(() => {
    vi.spyOn(emails, 'getUnclearEmails').mockResolvedValue([])
    serverHas(
      anApplication({ id: '1', stage: 'applied', daysWaiting: 28 }),
      anApplication({ id: '2', stage: 'rejected', daysWaiting: null }),
    )
  })

  it.each(['all', 'applied'])('is there when something waits in the tab %s', async (tab) => {
    expect(headers((await open(`/?show=${tab}`)).list)).toContain('days')
  })

  it('is gone when nothing waits in the tab', async () => {
    expect(headers((await open('/?show=rejected')).list)).not.toContain('days')
  })

  it('leaves as many cells as headers when it is gone', async () => {
    const { list } = await open('/?show=rejected')
    expect(list.findAll('tbody td')).toHaveLength(headers(list).length)
  })
})

describe('a duplicate in ApplicationList', () => {
  const click = async (list: Awaited<ReturnType<typeof open>>['list'], name: string) => {
    await list
      .findAll('tbody button')
      .find((button) => button.text() === name)
      ?.trigger('click')
    await flushPromises()
  }

  beforeEach(() => {
    vi.spyOn(emails, 'getUnclearEmails').mockResolvedValue([])
    vi.spyOn(api, 'markDuplicate').mockResolvedValue(anApplication({ id: '2', role: 'Tester' }))
    serverHas(
      anApplication({ id: '1', companyId: '7', dateApplied: '2026-12-03' }),
      anApplication({ id: '2', companyId: '7', role: 'Tester' }),
      anApplication({ id: '3', companyId: '8', company: 'Another' }),
    )
  })

  it('offers the others at the same company first, and not the job itself', async () => {
    const { list } = await open()
    await click(list, 'duplicate')
    const options = list.findAll('optgroup option').map((option) => option.attributes('value'))
    expect(options).toEqual(['2', '3'])
  })

  it('marks it as a duplicate of the one that I choose', async () => {
    const { list } = await open()
    await click(list, 'duplicate')
    await list.get('select').setValue('2')
    await click(list, 'It is the same job')
    expect(api.markDuplicate).toHaveBeenCalledWith('1', '2')
    expect(list.get('[role=status]').text()).toBe('Example: Developer is now a duplicate of Example: Tester.')
  })

  it('loads the list again, because its emails moved too', async () => {
    const { list } = await open()
    await click(list, 'duplicate')
    await list.get('select').setValue('2')
    await click(list, 'It is the same job')
    expect(api.getApplications).toHaveBeenCalledTimes(2)
  })

  it.each(['Cancel', 'duplicate'])('closes the choice with "%s"', async (name) => {
    const { list } = await open()
    await click(list, 'duplicate')
    await click(list, name)
    expect(list.find('select').exists()).toBe(false)
  })
})

describe('emails to review in ApplicationList', () => {
  beforeEach(() => {
    serverHas(anApplication())
  })

  it('are above the list', async () => {
    vi.spyOn(emails, 'getUnclearEmails').mockResolvedValue([anUnclearEmail()])
    expect((await open()).list.get('summary').text()).toContain('1 email to review')
  })

  it('leave the list there when they cannot be loaded', async () => {
    vi.spyOn(emails, 'getUnclearEmails').mockRejectedValue(new ApiError(500, 'down'))
    const { list } = await open()
    expect(list.get('[role=alert]').text()).toBe('down')
    expect(list.findAll('tbody tr')).toHaveLength(1)
  })
})
