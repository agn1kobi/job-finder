import type { Application } from '@/api/applications'
import { get } from '@/api/client'

export interface JobsPage {
  address: string
  readAt: string | null
  jobs: number
  problem: string
  since: string | null
}

export interface Company {
  id: string
  name: string
  kvk: string
  onRegister: boolean
  website: string
  websiteIsGuess: boolean
  note: string
  jobsPage: JobsPage | null
  jobs: { id: string; role: string; link: string; location: string; postedOn: string }[]
  applications: Application[]
}

export const getCompany = (id: string) => get<Company>(`/companies/${id}`)
