import { expect, it, vi } from 'vitest'

import { findJobs } from '@/api/actions'
import { getWork, startWork } from '@/api/work'

const serverAnswers = () => {
  const ask = vi.fn(() => Promise.resolve(new Response('[]')))
  vi.stubGlobal('fetch', ask)
  return ask
}

it('reads the work', async () => {
  const ask = serverAnswers()
  await getWork()
  expect(ask).toHaveBeenCalledWith('/api/work', { method: 'GET' })
})

it.each([
  ['email', '/api/email/check'],
  ['jobs', '/api/jobs/refresh'],
  ['websites', '/api/websites/find'],
] as const)('starts %s', async (kind, path) => {
  const ask = serverAnswers()
  await startWork(kind)
  expect(ask).toHaveBeenCalledWith(path, { method: 'POST' })
})

it('finds jobs of one type', async () => {
  const ask = vi.fn(() => Promise.resolve(new Response('{"added":3,"undatedLeft":0}')))
  vi.stubGlobal('fetch', ask)
  expect(await findJobs('data', true)).toEqual({ added: 3, undatedLeft: 0 })
  expect(ask).toHaveBeenCalledWith('/api/jobs/find?type=data&undated=true', { method: 'POST' })
})
