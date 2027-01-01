import { expect, it, vi } from 'vitest'

import { findJobs, getWork, startWork } from '@/api/work'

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
  ['websites', '/api/websites/find'],
] as const)('starts %s', async (kind, path) => {
  const ask = serverAnswers()
  await startWork(kind)
  expect(ask).toHaveBeenCalledWith(path, { method: 'POST' })
})

it('finds jobs of one type', async () => {
  const ask = serverAnswers()
  await findJobs('data')
  expect(ask).toHaveBeenCalledWith('/api/jobs/find?type=data', { method: 'POST' })
})
