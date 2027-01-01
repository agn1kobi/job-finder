import { ApiError, post, postForFile, postForLines } from '@/api/client'

type OnProgress = (done: number, total: number) => void

export const findJobs = async () => (await post<{ added: string[] }>('/jobs/find')).added.length

export const makeBackup = () => postForFile('/backup')

export const downloadRegister = async () =>
  (await post<{ companies: number }>('/register/download')).companies

export const checkEmail = (onProgress: OnProgress) =>
  postWithProgress<{ added: number; more: boolean }>('/email/check', onProgress)

const findWebsites = (onProgress: OnProgress) =>
  postWithProgress<{ checked: number; more: boolean }>('/websites/find', onProgress)

async function postWithProgress<T extends object>(path: string, onProgress: OnProgress): Promise<T> {
  let result: T | undefined
  await postForLines(path, (received) => {
    const line = received as { done: number; total: number } | { problem: string } | T
    if ('problem' in line) throw new ApiError(500, line.problem)
    if ('done' in line) onProgress(line.done, line.total)
    else result = line
  })
  if (!result)
    throw new ApiError(500, 'The connection stopped. Everything so far is kept, so click again to go on.')
  return result
}

/** The server stops after a few minutes, so this asks again until every company is done. */
export async function findAllWebsites(onProgress: OnProgress): Promise<number> {
  let before = 0
  for (;;) {
    const start = before
    const { checked, more } = await findWebsites((done, total) => {
      onProgress(start + done, start + total)
    })
    before += checked
    if (!more || checked === 0) return before
  }
}
