import { get, post, put } from '@/api/client'

export interface Letter {
  company: string
  role: string
  link: string
  job: string
  text: string
  question: string
}

export const getLetter = (id: string) => get<Letter>(`/applications/${id}/letter`)

export const saveLetter = (id: string, job: string, text: string) =>
  put<Letter>(`/applications/${id}/letter`, { job, text })

export const readJob = (id: string) => post<Letter>(`/applications/${id}/letter/job`)
