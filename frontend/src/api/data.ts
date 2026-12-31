import { get } from '@/api/client'
import type { Freshness } from '@/api/status'

export interface Data {
  data: Freshness[]
  brokenPages: { company: string; address: string; jobsBefore: number; problem: string; since: string }[]
  companyNotes: { company: string; note: string }[]
}

export const getData = () => get<Data>('/data')
