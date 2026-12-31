import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

import * as applications from '@/api/applications'
import { ApiError } from '@/api/client'
import * as api from '@/api/proposals'
import { anApplication } from '@/applications/builder'
import ApplicationList from '@/components/organisms/ApplicationList.vue'
import { anEmail, aProposal } from '@/proposals/builder'

const change = aProposal({ applicationId: '2', emails: [anEmail({ id: 'a' })] })
const isNew = aProposal({ applicationId: '', company: 'Fresh', before: null, emails: [anEmail({ id: 'b' })] })

const open = (...proposals: api.Proposal[]) => openWith({ proposals, unmatched: [] })

async function openWith(news: api.EmailNews) {
  vi.spyOn(api, 'getEmailNews')
    .mockResolvedValueOnce(news)
    .mockResolvedValue({ proposals: [], unmatched: [] })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:any(.*)', component: ApplicationList }],
  })
  await router.push('/')
  const list = mount(ApplicationList, { global: { plugins: [router] } })
  await flushPromises()
  return list
}

async function click(list: VueWrapper, name: string) {
  await list
    .findAll('article button')
    .find((button) => button.text() === name)
    ?.trigger('click')
  await flushPromises()
}

describe('news from email in ApplicationList', () => {
  beforeEach(() => {
    vi.spyOn(applications, 'getApplications').mockResolvedValue([
      anApplication({ id: '1', company: 'Newer', dateApplied: '2026-12-20' }),
      anApplication({ id: '2', company: 'Older', dateApplied: '2026-11-20' }),
    ])
    vi.spyOn(api, 'accept').mockResolvedValue(anApplication({ stage: 'rejected' }))
    vi.spyOn(api, 'reject').mockResolvedValue({})
  })

  it('comes right below its application, which goes to the top', async () => {
    const rows = (await open(change)).findAll('tbody tr')
    expect(rows.map((row) => row.get('td').text().split(' ')[0])).toEqual(['Older', 'Your', 'Newer'])
  })

  it('shows a new application above the list', async () => {
    const list = await open(isNew)
    expect(list.get('article h2').text()).toBe('Fresh: Developer')
    expect(list.find('tbody article').exists()).toBe(false)
  })

  it.each([
    ['Accept', change, 'Saved: Example: Developer is now "rejected".'],
    ['Accept', isNew, 'Saved: Example: Developer is now "rejected".'],
    ['Reject', change, 'Rejected. These emails will not propose this again.'],
    ['Reject', isNew, 'Rejected. These emails will not propose this again.'],
  ])('%s takes the news away and says so', async (button, proposal, message) => {
    const list = await open(proposal)
    await click(list, button)
    expect(list.find('article').exists()).toBe(false)
    expect(list.get('[role=status]').text()).toBe(message)
  })

  it('loads the applications again after a decision', async () => {
    await click(await open(change), 'Accept')
    expect(applications.getApplications).toHaveBeenCalledTimes(2)
  })

  it('stays when the server refuses', async () => {
    vi.spyOn(api, 'accept').mockRejectedValue(new ApiError(409, 'nothing to change'))
    const list = await open(change)
    await click(list, 'Accept')
    expect(list.findAll('article')).toHaveLength(1)
    expect(list.get('[role=alert]').text()).toBe('nothing to change')
  })

  it.each([
    [1, '1 email about'],
    [2, '2 emails about'],
  ])('counts %i emails that fit no application', async (count, want) => {
    const unmatched = Array.from({ length: count }, (_, i) => anEmail({ id: String(i) }))
    const list = await openWith({ proposals: [], unmatched })
    expect(list.get('.unmatched summary').text()).toContain(want)
  })
})
