import { post, postForFile } from '@/api/client'

export const makeBackup = () => postForFile('/backup')

export const downloadRegister = async () =>
  (await post<{ companies: number }>('/register/download')).companies
