import type { Application, Email } from '@/api/applications'
import { get, post, put } from '@/api/client'

export interface UnclearEmail extends Email {
  company: string
  role: string
  applications: string[]
}

export const getUnclearEmails = () => get<UnclearEmail[]>('/emails/unclear')

export const placeEmail = (id: string, application: string) =>
  put<Application>(`/emails/${id}/application`, { application })
export const addFromEmail = (id: string, company: string, role: string) =>
  post<Application>(`/emails/${id}/application`, { company, role })
export const ignoreEmail = (id: string) => post<unknown>(`/emails/${id}/ignore`)
