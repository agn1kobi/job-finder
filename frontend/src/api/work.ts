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

const paths = { email: '/email/check', websites: '/websites/find' }

export const getWork = () => get<Work[]>('/work')
export const startWork = (kind: keyof typeof paths) => post<Work[]>(paths[kind])

export const roleTypes = {
  '': 'all types',
  software: 'software',
  related: 'AI, product and test',
  automation: 'automation and PLC',
  data: 'data',
  platform: 'frontend and DevOps',
  embedded: 'embedded',
} as const
export type RoleType = keyof typeof roleTypes

export const findJobs = (type: RoleType) =>
  post<Work[]>(`/jobs/find?${new URLSearchParams({ type }).toString()}`)
