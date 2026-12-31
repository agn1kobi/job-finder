import { get, put } from '@/api/client'

export const stages = ['to apply', 'applied', 'in progress', 'rejected', 'closed', 'skipped'] as const
export type Stage = (typeof stages)[number]

export interface Application {
  id: string
  company: string
  role: string
  link: string
  guessedWebsite: string
  note: string
  stage: Stage
  nextStages: Stage[] | null
  dateApplied: string
  daysWaiting: number | null
  waitsLong: boolean
  emails: number
}

export const getApplications = async () =>
  (await get<{ applications: Application[] }>('/applications')).applications

export const moveTo = (id: string, stage: Stage) => put<Application>(`/applications/${id}/stage`, { stage })
