import { expect, it, vi } from 'vitest'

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
  ['jobs', '/api/jobs/find'],
  ['websites', '/api/websites/find'],
] as const)('starts %s', async (kind, path) => {
  const ask = serverAnswers()
  await startWork(kind)
  expect(ask).toHaveBeenCalledWith(path, { method: 'POST' })
})
