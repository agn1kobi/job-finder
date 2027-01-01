import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { changes } from '@/api/changes'
import { useWork } from '@/api/useWork'
import * as api from '@/api/work'

const email = (running: boolean): api.Work => ({
  kind: 'email',
  running,
  waiting: false,
  done: 0,
  total: 0,
  found: 1,
  problem: '',
  silent: false,
})

async function follow(onDone = vi.fn()) {
  let work!: ReturnType<typeof useWork>
  const page = mount({
    setup() {
      work = useWork(['email'], onDone)
      return () => null
    },
  })
  await flushPromises()
  return { work, page, onDone }
}

describe('useWork', () => {
  beforeEach(() => {
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows work that was started before the page opened', async () => {
    vi.spyOn(api, 'getWork').mockResolvedValue([email(true)])
    expect((await follow()).work.isRunning('email')).toBe(true)
  })

  it('leaves out other kinds of work', async () => {
    vi.spyOn(api, 'getWork').mockResolvedValue([{ ...email(true), kind: 'jobs' }])
    expect((await follow()).work.all.value).toEqual([])
  })

  it('asks again until the work is done', async () => {
    const ask = vi
      .spyOn(api, 'getWork')
      .mockResolvedValueOnce([email(true)])
      .mockResolvedValue([email(false)])
    await follow()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(ask).toHaveBeenCalledTimes(2)
  })

  it('tells when the work is done, and loads the page again', async () => {
    vi.spyOn(api, 'getWork')
      .mockResolvedValueOnce([email(true)])
      .mockResolvedValue([email(false)])
    const before = changes.value
    const { onDone } = await follow()
    await vi.advanceTimersByTimeAsync(3000)
    expect(onDone).toHaveBeenCalledWith(email(false))
    expect(changes.value).toBe(before + 1)
  })

  it('says nothing about work that ended before the page opened', async () => {
    vi.spyOn(api, 'getWork').mockResolvedValue([email(false)])
    const { onDone, work } = await follow()
    expect(onDone).not.toHaveBeenCalled()
    expect(work.justEnded.value).toEqual([])
  })

  it('stops asking when the page closes', async () => {
    const ask = vi.spyOn(api, 'getWork').mockResolvedValue([email(true)])
    const { page } = await follow()
    page.unmount()
    await vi.advanceTimersByTimeAsync(60_000)
    expect(ask).toHaveBeenCalledTimes(1)
  })

  it('goes on after the server could not be reached', async () => {
    vi.spyOn(api, 'getWork')
      .mockResolvedValueOnce([email(true)])
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValue([email(false)])
    const { work } = await follow()
    await vi.advanceTimersByTimeAsync(3000)
    expect(work.problem.value?.message).toBe('The server cannot be reached.')
    await vi.advanceTimersByTimeAsync(3000)
    expect(work.problem.value).toBeUndefined()
  })
})
