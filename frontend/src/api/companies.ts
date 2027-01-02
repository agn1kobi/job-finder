import type { Application } from '@/api/applications'
import { get, post, put, remove } from '@/api/client'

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
  otherNames: string[]
  kvk: string
  onRegister: boolean
  website: string
  websiteIsGuess: boolean
  note: string
  lookedAt: string | null
  needsCheck: boolean
  jobsPage: JobsPage | null
  jobs: { id: string; role: string; link: string; location: string; postedOn: string }[]
  applications: Application[]
  similar: { id: string; name: string; kvk: string }[]
}

export const groups = ['all', 'refused', 'mine', 'toCheck', 'broken'] as const
export type Group = (typeof groups)[number]

export type CompanyList = Record<Group, number> & { pageSize: number; companies: Company[] }

export const getCompanies = (show: Group, search: string, page: number) =>
  get<CompanyList>(`/companies?${new URLSearchParams({ show, search, page: String(page) }).toString()}`)

export const getCompany = (id: string) => get<Company>(`/companies/${id}`)

export const join = (id: string, into: string) => post<Company>(`/companies/${id}/join`, { into })

export const lookAt = (id: string) => put<Company>(`/companies/${id}/looked-at`, {})

export const forgetLook = (id: string) => remove<Company>(`/companies/${id}/looked-at`)

export const correctWebsite = (id: string, website: string) =>
  put<Company>(`/companies/${id}/website`, { website })
