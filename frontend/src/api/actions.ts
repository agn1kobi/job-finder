import { post, postForFile } from '@/api/client'

export const makeBackup = () => postForFile('/backup')

export const downloadRegister = async () =>
  (await post<{ companies: number }>('/register/download')).companies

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

export type FoundJobs = { added: number; undatedLeft: number }

export const findJobs = (type: RoleType, undated: boolean) =>
  post<FoundJobs>(`/jobs/find?${new URLSearchParams({ type, undated: String(undated) }).toString()}`)
