import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '@/api/actions'
import { ApiError } from '@/api/client'
import * as workApi from '@/api/work'
import type { Kind, Work } from '@/api/work'
import ActionButtons from '@/components/organisms/ActionButtons.vue'
import * as files from '@/saveFile'

const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))

const task = (kind: Kind, values: Partial<Work> = {}): Work => ({
  kind,
  running: false,
  waiting: false,
  done: 0,
  total: 0,
  found: 0,
  problem: '',
  silent: false,
  ...values,
})

async function open(...work: Work[]) {
  vi.spyOn(workApi, 'getWork').mockResolvedValue(work)
  const buttons = mount(ActionButtons)
  await flushPromises()
  return buttons
}

async function click(buttons: VueWrapper, i: number) {
  await buttons.findAll('button')[i]?.trigger('click')
  await flushPromises()
}

const messages = (buttons: VueWrapper) => buttons.findAll('[role=status]').map((message) => message.text())

describe('ActionButtons', () => {
  it('shows how far it is after the page opens again', async () => {
    const buttons = await open(task('email', { running: true, done: 5, total: 9 }))
    expect(messages(buttons)).toEqual(['5 of 9 new emails stored. You can close this page.'])
  })

  it('does not repeat what was done before', async () => {
    expect(messages(await open(task('email', { found: 3 })))).toEqual([])
  })

  it('checks the email, and cannot be clicked twice', async () => {
    const start = vi.spyOn(workApi, 'startWork').mockResolvedValue([task('email', { running: true })])
    const buttons = await open()
    await click(buttons, 0)
    expect(start).toHaveBeenCalledWith('email')
    expect(buttons.findAll('button:disabled')).toHaveLength(1)
  })

  it.each(['', 'data'] as const)('finds jobs of type "%s", and cannot be clicked twice', async (type) => {
    const find = vi.spyOn(workApi, 'findJobs').mockResolvedValue([task('jobs', { running: true })])
    const buttons = await open()
    await buttons.get('select').setValue(type)
    await click(buttons, 1)
    expect(find).toHaveBeenCalledWith(type)
    expect(buttons.findAll('button:disabled')).toHaveLength(1)
  })

  it('says what went wrong', async () => {
    vi.spyOn(workApi, 'findJobs').mockRejectedValue(new ApiError(500, 'no queue'))
    const buttons = await open()
    await click(buttons, 1)
    expect(buttons.get('[role=alert]').text()).toBe('no queue')
  })

  it('saves the backup as a file', async () => {
    const file = new Blob()
    const saveFile = vi.spyOn(files, 'saveFile').mockReturnValue()
    vi.spyOn(api, 'makeBackup').mockResolvedValue(file)
    await click(await open(), 2)
    expect(saveFile).toHaveBeenCalledWith(file, expect.stringMatching(/^job-finder-\d{4}-\d\d-\d\d\.dump$/))
  })

  it('says that the backup did not work', async () => {
    vi.spyOn(api, 'makeBackup').mockRejectedValue(new ApiError(500, 'disk full'))
    const buttons = await open()
    await click(buttons, 2)
    expect(buttons.get('[role=alert]').text()).toBe('disk full')
  })
})

describe('Find new jobs', () => {
  beforeEach(() => {
    push.mockClear()
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it.each([
    [3, [[{ path: '/', query: { show: 'to apply' } }]]],
    [0, []],
  ])('after %i new jobs, opens only the ones to apply to', async (found, want) => {
    const buttons = await open(task('jobs', { running: true }))
    vi.spyOn(workApi, 'getWork').mockResolvedValue([task('jobs', { found })])
    await vi.advanceTimersByTimeAsync(3000)
    expect(push.mock.calls).toEqual(want)
    expect(messages(buttons)).toEqual([`${String(found)} new jobs added under "to apply".`])
  })
})
