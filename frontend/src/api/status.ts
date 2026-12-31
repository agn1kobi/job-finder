import { get } from '@/api/client'

export interface Freshness {
  text: string
  bad: boolean
}

export interface Status {
  data: Freshness[]
  proposals: number
  canUseGmail: boolean
  gmailConnected: string | null
}

export const getStatus = () => get<Status>('/status')
