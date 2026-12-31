import { mount, RouterLinkStub } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { Company } from '@/api/companies'
import { anApplication } from '@/applications/builder'
import { aCompany, aJobsPage } from '@/companies/builder'
import CompanyRow from '@/components/molecules/CompanyRow.vue'
import PageButtons from '@/components/molecules/PageButtons.vue'
import SearchField from '@/components/molecules/SearchField.vue'

describe('CompanyRow', () => {
  const show = (part: Partial<Company> = {}) =>
    mount(CompanyRow, {
      props: { company: aCompany(part) },
      global: { stubs: { RouterLink: RouterLinkStub } },
    })

  it('links to the website', () => {
    expect(show().find('a[href="https://example.com"]').exists()).toBe(true)
  })

  it('says when the website is not known', () => {
    expect(show({ website: '' }).findAll('td')[1]?.text()).toBe('not known')
  })

  it('warns when the website is a guess', () => {
    expect(show({ websiteIsGuess: true }).text()).toContain('Found by name')
  })

  it('links to the jobs page', () => {
    expect(show({ jobsPage: aJobsPage() }).find('a[href="https://example.com/jobs"]').exists()).toBe(true)
  })

  it('shows my note', () => {
    expect(show({ note: 'needs Dutch' }).text()).toContain('needs Dutch')
  })

  it('shows my jobs there with their stage', () => {
    const row = show({ applications: [anApplication({ role: 'Tester', stage: 'skipped' })] })
    expect(row.get('li').text()).toMatch(/skipped\s*Tester/)
  })

  it('counts the other jobs that could fit', () => {
    const job = { id: '1', role: 'Tester', link: 'https://example.com/1', location: '', postedOn: '' }
    expect(
      show({ jobs: [job] })
        .get('summary')
        .text(),
    ).toBe('1 more that could fit')
  })
})

describe('PageButtons', () => {
  const show = (page: number, total: number) => mount(PageButtons, { props: { page, size: 50, total } })

  it('says which part of the list this is', () => {
    expect(show(3, 120).get('span').text()).toBe('101–120 of 120')
  })

  it('is not there when all fits on one page', () => {
    expect(show(1, 50).find('nav').exists()).toBe(false)
  })

  it.each([
    [1, 'Previous'],
    [3, 'Next'],
  ])('on page %i, %s cannot be clicked', (page, name) => {
    expect(show(page, 120).get('button:disabled').text()).toBe(name)
  })

  it.each([
    [0, 1],
    [1, 3],
  ])('button %i on page 2 goes to page %i', async (i, want) => {
    const buttons = show(2, 120)
    await buttons.findAll('button')[i]?.trigger('click')
    expect(buttons.emitted('go')).toEqual([[want]])
  })
})

describe('SearchField', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('searches once, after you stop typing', async () => {
    const field = mount(SearchField, { props: { label: 'Search', text: '' } })
    await field.get('input').setValue('ba')
    await field.get('input').setValue(' bakery ')
    vi.runAllTimers()
    expect(field.emitted('search')).toEqual([['bakery']])
  })

  it('does not search after you left the page', async () => {
    const field = mount(SearchField, { props: { label: 'Search', text: '' } })
    await field.get('input').setValue('ba')
    field.unmount()
    vi.runAllTimers()
    expect(field.emitted('search')).toBeUndefined()
  })
})
