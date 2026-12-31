import type { Company } from '@/api/companies'

export interface PageStatus {
  text: string
  bad: boolean
}

const day = (moment: string) => moment.slice(0, 10)

export function pageStatus({ jobsPage: page, website, onRegister }: Company): PageStatus {
  if (!page) return { text: withoutPage(website, onRegister), bad: true }
  if (!page.readAt) return { text: 'Found, but not read yet.', bad: true }
  if (page.problem)
    return { text: `Could not be read since ${day(page.since ?? page.readAt)}: ${page.problem}`, bad: true }
  if (page.since)
    return {
      text: `Read on ${day(page.readAt)}, but no jobs since ${day(page.since)}. ${before(page.jobs)}`,
      bad: true,
    }
  return { text: `Read on ${day(page.readAt)}, ${String(page.jobs)} jobs found.`, bad: false }
}

function withoutPage(website: string, onRegister: boolean) {
  if (!onRegister) return 'Never searched, because this company is not on the sponsor register.'
  return website ? 'Not found on its website.' : 'Not found, because its website is not known.'
}

const before = (jobs: number) =>
  jobs ? `It had ${String(jobs)} before.` : 'It never had any, so maybe we cannot read this page.'
