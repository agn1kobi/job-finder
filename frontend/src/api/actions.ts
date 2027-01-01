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

export const findJobs = async (type: RoleType, undated: boolean) =>
  (
    await post<{ added: number }>(
      `/jobs/find?${new URLSearchParams({ type, undated: String(undated) }).toString()}`,
    )
  ).added
