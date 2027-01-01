import type { Company, JobsPage } from '@/api/companies'

export function aCompany(part: Partial<Company> = {}): Company {
  return {
    id: '7',
    name: 'Example B.V.',
    otherNames: [],
    kvk: '12345678',
    onRegister: true,
    website: 'https://example.com',
    websiteIsGuess: false,
    note: '',
    lookedAt: null,
    needsCheck: false,
    jobsPage: null,
    jobs: [],
    applications: [],
    similar: [],
    ...part,
  }
}

export function aJobsPage(part: Partial<JobsPage> = {}): JobsPage {
  return {
    address: 'https://example.com/jobs',
    readAt: '2026-12-31T10:00:00Z',
    jobs: 3,
    problem: '',
    since: null,
    ...part,
  }
}
