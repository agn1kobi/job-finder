import { describe, expect, it, vi } from 'vitest'

import { checkEmail, downloadRegister, findAllWebsites, findJobs } from '@/api/actions'

function serverSends(text: string) {
  vi.stubGlobal('fetch', () => Promise.resolve(new Response(text)))
}

const ignore = () => undefined

describe('findJobs', () => {
  it('counts the new jobs', async () => {
    serverSends('{"added":["a","b"]}')
    expect(await findJobs()).toBe(2)
  })
})

describe('downloadRegister', () => {
  it('counts the companies', async () => {
    serverSends('{"companies":12}')
    expect(await downloadRegister()).toBe(12)
  })
})

describe('findAllWebsites', () => {
  function serverSendsInTurn(...texts: string[]) {
    const answers = texts.map((text) => new Response(text))
    vi.stubGlobal('fetch', () => Promise.resolve(answers.shift()))
  }

  it('goes on until every company is done', async () => {
    serverSendsInTurn('{"checked":50,"more":true}\n', '{"checked":40,"more":false}\n')
    expect(await findAllWebsites(ignore)).toBe(90)
  })

  it('counts on from the part before', async () => {
    serverSendsInTurn('{"checked":50,"more":true}\n', '{"done":40,"total":40}\n{"checked":40,"more":false}\n')
    const onProgress = vi.fn()
    await findAllWebsites(onProgress)
    expect(onProgress.mock.calls).toEqual([[90, 90]])
  })

  it('stops when the server gets nowhere', async () => {
    serverSendsInTurn('{"checked":0,"more":true}\n')
    expect(await findAllWebsites(ignore)).toBe(0)
  })
})

describe('checkEmail', () => {
  it('tells how far it is', async () => {
    serverSends('{"done":1,"total":2}\n{"added":2,"more":false}\n')
    const onProgress = vi.fn()
    await checkEmail(onProgress)
    expect(onProgress.mock.calls).toEqual([[1, 2]])
  })

  it('gives the result', async () => {
    serverSends('{"done":1,"total":2}\n{"added":2,"more":true}\n')
    expect(await checkEmail(ignore)).toEqual({ added: 2, more: true })
  })

  it.each([
    ['the server says so', '{"problem":"Gmail is down"}\n', 'Gmail is down'],
    ['the connection stops halfway', '{"done":1,"total":2}\n', 'The connection stopped.'],
  ])('fails when %s', async (_, lines, message) => {
    serverSends(lines)
    await expect(checkEmail(ignore)).rejects.toThrow(message)
  })
})
