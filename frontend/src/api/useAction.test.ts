import { describe, expect, it } from 'vitest'

import { useAction } from '@/api/useAction'

const works = () => Promise.resolve('Saved.')
const fails = () => Promise.reject(new Error('down'))

describe('useAction', () => {
  it('says what was done', async () => {
    const { message, run } = useAction()
    await run('save', works)
    expect(message.value).toBe('Saved.')
  })

  it('says what went wrong', async () => {
    const { problem, run } = useAction()
    await run('save', fails)
    expect(problem.value?.message).toBe('The server cannot be reached.')
  })

  it('knows what is running, until it ends', async () => {
    const { running, run } = useAction()
    const done = run('save', works)
    expect(running.value).toBe('save')
    await done
    expect(running.value).toBe('')
  })

  it('forgets the problem of the time before', async () => {
    const { problem, run } = useAction()
    await run('save', fails)
    await run('save', works)
    expect(problem.value).toBeUndefined()
  })
})
