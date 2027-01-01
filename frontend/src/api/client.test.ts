import { afterEach, describe, expect, it, vi } from 'vitest'

import { get, post, postForFile, put } from '@/api/client'

function serverAnswers(body: string, status = 200) {
  vi.stubGlobal(
    'fetch',
    vi.fn(() => Promise.resolve(new Response(body, { status }))),
  )
}

describe('get', () => {
  it('asks the API', async () => {
    serverAnswers('{}')
    await get('/status')
    expect(fetch).toHaveBeenCalledWith('/api/status', { method: 'GET' })
  })

  it('gives the answer', async () => {
    serverAnswers('{"proposals":2}')
    expect(await get('/status')).toEqual({ proposals: 2 })
  })

  it.each([
    ['the problem that the server names', '{"problem":"not possible"}', 409, 'not possible'],
    ['a server that names no problem', '{}', 500, 'The server answered with 500.'],
    ['an answer that is not JSON', '<html>', 502, 'The server answered with 502.'],
    ['an ended sign-in', 'Sign in first', 401, 'You are signed out.'],
  ])('fails with %s', async (_, body, status, message) => {
    serverAnswers(body, status)
    await expect(get('/status')).rejects.toMatchObject({ status, message })
  })
})

describe('a server that is too busy', () => {
  function serverIsBusy(times: number) {
    vi.useFakeTimers()
    const ask = vi.fn(() =>
      Promise.resolve(new Response('{"proposals":2}', { status: times-- > 0 ? 429 : 200 })),
    )
    vi.stubGlobal('fetch', ask)
    return ask
  }
  afterEach(() => {
    vi.useRealTimers()
  })

  it('is asked again', async () => {
    serverIsBusy(2)
    const answer = get('/status')
    await vi.runAllTimersAsync()
    expect(await answer).toEqual({ proposals: 2 })
  })

  it('is not asked forever', async () => {
    const ask = serverIsBusy(99)
    const answer = expect(get('/status')).rejects.toMatchObject({ status: 429 })
    await vi.runAllTimersAsync()
    await answer
    expect(ask).toHaveBeenCalledTimes(5)
  })
})

describe.each([
  ['PUT', put],
  ['POST', post],
])('%s', (method, send) => {
  it('sends JSON', async () => {
    serverAnswers('{}')
    await send('/applications/1/stage', { stage: 'applied' })
    expect(fetch).toHaveBeenCalledWith('/api/applications/1/stage', {
      method,
      body: '{"stage":"applied"}',
    })
  })
})

describe('postForFile', () => {
  it('gives the file', async () => {
    serverAnswers('all rows')
    expect(await (await postForFile('/backup')).text()).toBe('all rows')
  })
})
