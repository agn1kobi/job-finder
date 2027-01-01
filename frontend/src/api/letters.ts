import { get } from '@/api/client'

export interface Letter {
  company: string
  role: string
  link: string
  instructions: string
}

export const getLetter = (id: string) => get<Letter>(`/applications/${id}/letter`)

export const getJobText = async (id: string) => (await get<{ text: string }>(`/applications/${id}/job`)).text
