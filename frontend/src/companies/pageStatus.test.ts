import { expect, it } from 'vitest'

import { aCompany, aJobsPage } from '@/companies/builder'
import { pageStatus } from '@/companies/pageStatus'

const since = '2026-12-20T10:00:00Z'

it.each([
  ['a company outside the register', aCompany({ onRegister: false }), 'not on the sponsor register'],
  ['no jobs page on the website', aCompany(), 'Not found on its website.'],
  ['no website', aCompany({ website: '' }), 'its website is not known'],
  ['a page that was never read', aCompany({ jobsPage: aJobsPage({ readAt: null }) }), 'not read yet'],
  [
    'a page that fails',
    aCompany({ jobsPage: aJobsPage({ problem: '403', since }) }),
    'Could not be read since 2026-12-20: 403',
  ],
  ['a page that became empty', aCompany({ jobsPage: aJobsPage({ since }) }), 'It had 3 before.'],
  ['a page that was always empty', aCompany({ jobsPage: aJobsPage({ since, jobs: 0 }) }), 'It never had any'],
])('explains %s', (_, company, want) => {
  const status = pageStatus(company)
  expect(status.text).toContain(want)
  expect(status.bad).toBe(true)
})

it('says when all is well', () => {
  expect(pageStatus(aCompany({ jobsPage: aJobsPage() }))).toEqual({
    text: 'Read on 2026-12-31, 3 jobs found.',
    bad: false,
  })
})
