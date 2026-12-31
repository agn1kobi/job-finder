import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import * as api from '@/api/data'
import DataOverview from '@/components/organisms/DataOverview.vue'
import { anEmail } from '@/proposals/builder'

async function show(part: Partial<api.Data> = {}) {
  const empty = { data: [], brokenPages: [], companyNotes: [], unmatchedEmails: [] }
  vi.spyOn(api, 'getData').mockResolvedValue({ ...empty, ...part })
  const overview = mount(DataOverview)
  await flushPromises()
  return overview
}

describe('DataOverview', () => {
  it('says so when there is nothing', async () => {
    const text = (await show()).text()
    expect(text).toContain('None.')
    expect(text).toContain('Nothing yet.')
  })

  it('marks old data', async () => {
    const overview = await show({ data: [{ text: 'Email: never', bad: true, found: 0, failed: 0 }] })
    expect(overview.get('.bad').text()).toBe('Email: never')
  })

  it.each([
    ['', 'no jobs on the page'],
    ['down', 'down'],
  ])('explains a broken page with problem "%s"', async (problem, want) => {
    const page = {
      company: 'Example',
      address: 'https://example.com',
      jobsBefore: 3,
      problem,
      since: '2026-12-01T10:00:00Z',
    }
    const cells = (await show({ brokenPages: [page] })).findAll('td').map((cell) => cell.text())
    expect(cells).toEqual(['Example', '3', want, '2026-12-01'])
  })

  it('says which companies are never suggested', async () => {
    const overview = await show({ companyNotes: [{ company: 'Example', note: 'needs Dutch', avoid: true }] })
    expect(overview.findAll('td').at(-1)?.text()).toBe('never')
  })

  it('lists the emails that fit no application', async () => {
    const overview = await show({
      unmatchedEmails: [{ ...anEmail({ subject: 'News' }), company: 'Example' }],
    })
    expect(overview.get('details a').text()).toBe('News')
  })
})
