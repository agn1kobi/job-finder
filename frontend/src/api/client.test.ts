import { describe, expect, it, vi } from 'vitest'

import { get, post, postForFile, postForLines, put } from '@/api/client'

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

describe('postForLines', () => {
  it('gives each line, also when it arrives in two parts', async () => {
    const parts = ['{"done":1}\n{"do', 'ne":2}\n']
    const body = new ReadableStream<Uint8Array>({
      start(stream) {
        for (const part of parts) stream.enqueue(new TextEncoder().encode(part))
        stream.close()
      },
    })
    vi.stubGlobal('fetch', () => Promise.resolve(new Response(body)))
    const lines: unknown[] = []
    await postForLines('/email/check', (line) => lines.push(line))
    expect(lines).toEqual([{ done: 1 }, { done: 2 }])
  })
})

describe('postForFile', () => {
  it('gives the file', async () => {
    serverAnswers('all rows')
    expect(await (await postForFile('/backup')).text()).toBe('all rows')
  })
})
