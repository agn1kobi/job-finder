import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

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

const replace = vi.fn(() => Promise.resolve())
const route = { query: {} }
vi.mock('vue-router', () => ({ useRouter: () => ({ replace }), useRoute: () => route }))

const similar = [{ id: '8', name: 'Example Nederland B.V.', kvk: '1' }]

const aJob = { id: '1', role: 'Tester', link: 'https://example.com/1', location: 'Utrecht', postedOn: '' }

// The form for the website has a button too.
const button = (page: Awaited<ReturnType<typeof show>>) => page.get('button:not([type=submit])')

describe('CompanyOverview', () => {
  it('shows the other names', async () => {
    expect((await show({ otherNames: ['Example', 'Voorbeeld'] })).text()).toContain('Example, Voorbeeld')
  })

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

  it('goes to the company that it joined', async () => {
    const page = await show({ similar })
    const join = vi.spyOn(api, 'join').mockResolvedValue(aCompany({ id: '8' }))
    await button(page).trigger('click')
    await flushPromises()
    expect(join).toHaveBeenCalledWith('7', '8')
    expect(replace).toHaveBeenCalledWith('/companies/8')
  })

  it('stays when joining is refused', async () => {
    const page = await show({ similar })
    vi.spyOn(api, 'join').mockRejectedValue(new ApiError(409, 'cannot join'))
    await button(page).trigger('click')
    await flushPromises()
    expect(page.get('[role=alert]').text()).toBe('cannot join')
  })
})

describe('CompanyOverview, the order of open jobs', () => {
  const jobs = [
    { ...aJob, id: '1', role: 'Old', postedOn: '2026-12-01' },
    { ...aJob, id: '2', role: 'Undated' },
    { ...aJob, id: '3', role: 'New', postedOn: '2026-12-20' },
  ]
  const roles = (page: Awaited<ReturnType<typeof show>>) =>
    page.findAll('tbody tr').map((row) => row.get('td').text())

  beforeEach(() => {
    route.query = {}
  })

  it('has the last posted first', async () => {
    expect(roles(await show({ jobs }))).toEqual(['New', 'Old', 'Undated'])
  })

  it('comes from the address', async () => {
    route.query = { sort: 'posted' }
    expect(roles(await show({ jobs }))).toEqual(['Old', 'New', 'Undated'])
  })

  it('goes in the address after a click', async () => {
    const page = await show({ jobs })
    await page.get('th button').trigger('click')
    expect(replace).toHaveBeenCalledWith({ query: { sort: 'posted' } })
  })
})

describe('CompanyOverview, checked by hand', () => {
  it('remembers that I looked', async () => {
    const page = await show({ needsCheck: true })
    vi.spyOn(api, 'lookAt').mockResolvedValue(aCompany({ lookedAt: '2026-12-31T10:00:00Z' }))
    await button(page).trigger('click')
    await flushPromises()
    expect(page.text()).toContain('on 2026-12-31')
  })

  it('takes back that I looked', async () => {
    const page = await show({ lookedAt: '2026-12-31T10:00:00Z' })
    vi.spyOn(api, 'forgetLook').mockResolvedValue(aCompany({ needsCheck: true }))
    await button(page).trigger('click')
    await flushPromises()
    expect(page.text()).toContain('not yet')
  })
})

describe('CompanyOverview, correcting the website', () => {
  it('shows the jobs page that was found there', async () => {
    const page = await show()
    const correct = vi.spyOn(api, 'correctWebsite').mockResolvedValue(aCompany({ jobsPage: aJobsPage() }))
    await page.get('form').trigger('submit')
    await flushPromises()
    expect(correct).toHaveBeenCalledWith('7', 'https://example.com')
    expect(page.find('a[href="https://example.com/jobs"]').exists()).toBe(true)
  })

  it('shows the saved website when it cannot be read', async () => {
    const page = await show({ website: '' })
    vi.spyOn(api, 'getCompany').mockResolvedValue(aCompany())
    vi.spyOn(api, 'correctWebsite').mockRejectedValue(new ApiError(409, 'saved, but not read'))
    await page.get('form').trigger('submit')
    await flushPromises()
    expect(page.get('[role=alert]').text()).toBe('saved, but not read')
    expect(page.find('a[href="https://example.com"]').exists()).toBe(true)
  })
})
