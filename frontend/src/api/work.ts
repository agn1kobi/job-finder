import { get, post } from '@/api/client'

export type Kind = 'email' | 'jobs' | 'websites'

/** Work that a click starts, and that goes on at the server when this page is closed. */
export interface Work {
  kind: Kind
  running: boolean
  waiting: boolean
  done: number
  total: number
  found: number
  problem: string
  silent: boolean
}

const paths: Record<Kind, string> = {
  email: '/email/check',
  jobs: '/jobs/refresh',
  websites: '/websites/find',
}

export const getWork = () => get<Work[]>('/work')
export const startWork = (kind: Kind) => post<Work[]>(paths[kind])
