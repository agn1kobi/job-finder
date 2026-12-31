import { ApiError, post, postForFile, postForLines } from '@/api/client'

export const findJobs = async () => (await post<{ added: string[] }>('/jobs/find')).added.length

export const makeBackup = () => postForFile('/backup')

type EmailLine = { done: number; total: number } | { added: number; more: boolean } | { problem: string }

export async function checkEmail(onProgress: (done: number, total: number) => void) {
  let result: { added: number; more: boolean } | undefined
  await postForLines('/email/check', (received) => {
    const line = received as EmailLine
    if ('problem' in line) throw new ApiError(500, line.problem)
    if ('added' in line) result = line
    else onProgress(line.done, line.total)
  })
  if (!result)
    throw new ApiError(500, 'The connection stopped. Everything so far is kept, so click again to go on.')
  return result
}
