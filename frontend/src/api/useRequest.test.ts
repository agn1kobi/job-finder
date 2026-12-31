import { flushPromises } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import { changed } from '@/api/changes'
import { ApiError } from '@/api/client'
import { useRequest } from '@/api/useRequest'

describe('useRequest', () => {
  it('loads at once', async () => {
    const { data } = useRequest(() => Promise.resolve('answer'))
    await flushPromises()
    expect(data.value).toBe('answer')
  })

  it.each([
    ['a refused request', new ApiError(409, 'not possible'), { message: 'not possible', signedOut: false }],
    ['an ended sign-in', new ApiError(401, 'signed out'), { message: 'signed out', signedOut: true }],
    [
      'no internet',
      new TypeError('fetch failed'),
      { message: 'The server cannot be reached.', signedOut: false },
    ],
  ])('explains %s', async (_, error, want) => {
    const { problem } = useRequest(() => Promise.reject(error))
    await flushPromises()
    expect(problem.value).toEqual(want)
  })

  it('loads again after something changed', async () => {
    const ask = vi.fn().mockResolvedValueOnce('old').mockResolvedValueOnce('new')
    const { data } = useRequest(ask)
    await flushPromises()
    changed()
    await flushPromises()
    expect(data.value).toBe('new')
  })

  it('keeps the old data when loading again fails', async () => {
    const ask = vi.fn().mockResolvedValueOnce('old').mockRejectedValueOnce(new Error('down'))
    const { data, load } = useRequest(ask)
    await flushPromises()
    await load()
    expect(data.value).toBe('old')
  })

  it('forgets the problem when loading again works', async () => {
    const ask = vi.fn().mockRejectedValueOnce(new Error('down')).mockResolvedValueOnce('new')
    const { problem, load } = useRequest(ask)
    await flushPromises()
    await load()
    expect(problem.value).toBeUndefined()
  })

  it.each([
    ['answer', () => Promise.resolve('late')],
    ['problem', () => Promise.reject(new Error('late'))],
  ])('ignores a late %s to an older question', async (_, answerLate) => {
    let finish: () => void = () => undefined
    const late = new Promise<void>((resolve) => (finish = resolve)).then(answerLate)
    const ask = vi.fn().mockReturnValueOnce(late).mockResolvedValueOnce('new')
    const { data, problem, load } = useRequest(ask)
    await load()
    finish()
    await flushPromises()
    expect([data.value, problem.value]).toEqual(['new', undefined])
  })
})
