import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'
import * as api from '@/api/companies'
import { anApplication } from '@/applications/builder'
import { aCompany, aJobsPage } from '@/companies/builder'
import CompanyOverview from '@/components/organisms/CompanyOverview.vue'

async function show(part: Partial<api.Company> = {}) {
  vi.spyOn(api, 'getCompany').mockResolvedValue(aCompany(part))
  const page = mount(CompanyOverview, {
    props: { id: '7' },
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
  await flushPromises()
  return page
}

const aJob = { id: '1', role: 'Tester', link: 'https://example.com/1', location: 'Utrecht', postedOn: '' }

describe('CompanyOverview', () => {
  it('warns when the website is a guess', async () => {
    expect((await show({ websiteIsGuess: true })).text()).toContain('Found by name')
  })

  it('links to the jobs page', async () => {
    const page = await show({ jobsPage: aJobsPage() })
    expect(page.find('a[href="https://example.com/jobs"]').exists()).toBe(true)
  })

  it('lists the open jobs', async () => {
    const page = await show({ jobs: [aJob] })
    expect(page.findAll('td').map((cell) => cell.text())).toEqual(['Tester', 'Utrecht', 'unknown'])
  })

  it('links to my applications', async () => {
    const page = await show({ applications: [anApplication({ id: '5' })] })
    expect(page.getComponent(RouterLinkStub).props('to')).toBe('/applications/5')
  })

  it('shows the note about the company', async () => {
    expect((await show({ note: 'no work permit' })).text()).toContain('no work permit')
  })

  it('says when a company is not on the register', async () => {
    expect((await show({ onRegister: false, website: '' })).text()).toContain(
      'not on it, or under another name',
    )
  })

  it('says when it does not exist', async () => {
    vi.spyOn(api, 'getCompany').mockRejectedValue(new ApiError(404, 'this company does not exist'))
    const page = mount(CompanyOverview, { props: { id: '9' } })
    await flushPromises()
    expect(page.get('[role=alert]').text()).toBe('this company does not exist')
  })
})
