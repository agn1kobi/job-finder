import { get, put, remove } from '@/api/client'

export const stages = ['to apply', 'applied', 'in progress', 'rejected', 'closed', 'skipped'] as const
export type Stage = (typeof stages)[number]

export interface Application {
  id: string
  companyId: string
  company: string
  role: string
  link: string
  guessedWebsite: string
  note: string
  stage: Stage
  nextStages: Stage[] | null
  postedOn: string
  dateApplied: string
  appliedAt: string
  daysWaiting: number | null
  waitsLong: boolean
  emails: number
  duplicates: number
  stagesThere: Stage[] | null
  similarId: string
  similarRole: string
  similarStage: string
}

export const getApplications = async () =>
  (await get<{ applications: Application[] }>('/applications')).applications

export interface Email {
  id: string
  sentAt: string
  from: string
  subject: string
  result: string
}

export interface History {
  application: Application
  duplicates: Application[]
  emails: Email[]
}

export const getHistory = (id: string) => get<History>(`/applications/${id}`)

export const moveTo = (id: string, stage: Stage) => put<Application>(`/applications/${id}/stage`, { stage })

export const markDuplicate = (id: string, original: string) =>
  put<Application>(`/applications/${id}/original`, { original })
export const unmarkDuplicate = (id: string) => remove<Application>(`/applications/${id}/original`)
