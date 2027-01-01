import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '@/api/actions'
import { changes } from '@/api/changes'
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

  it('refreshes the jobs, and cannot be clicked twice', async () => {
    const start = vi.spyOn(workApi, 'startWork').mockResolvedValue([task('jobs', { running: true })])
    const buttons = await open()
    await click(buttons, 1)
    expect(start).toHaveBeenCalledWith('jobs')
    expect(buttons.findAll('button:disabled').map((button) => button.text())).toEqual(['Refresh jobs'])
  })

  it('says what went wrong', async () => {
    vi.spyOn(workApi, 'startWork').mockRejectedValue(new ApiError(500, 'no queue'))
    const buttons = await open()
    await click(buttons, 1)
    expect(buttons.get('[role=alert]').text()).toBe('no queue')
  })

  it('saves the backup as a file', async () => {
    const file = new Blob()
    const saveFile = vi.spyOn(files, 'saveFile').mockReturnValue()
    vi.spyOn(api, 'makeBackup').mockResolvedValue(file)
    await click(await open(), 3)
    expect(saveFile).toHaveBeenCalledWith(file, expect.stringMatching(/^job-finder-\d{4}-\d\d-\d\d\.dump$/))
  })

  it('says that the backup did not work', async () => {
    vi.spyOn(api, 'makeBackup').mockRejectedValue(new ApiError(500, 'disk full'))
    const buttons = await open()
    await click(buttons, 3)
    expect(buttons.get('[role=alert]').text()).toBe('disk full')
  })
})

const find = async (added: number, ...work: Work[]) => {
  vi.spyOn(api, 'findJobs').mockResolvedValue({ added, undatedLeft: 0 })
  const buttons = await open(...work)
  await click(buttons, 2)
  return buttons
}

describe('Find new jobs', () => {
  beforeEach(() => push.mockClear())

  it.each(['', 'data'] as const)('looks for type "%s"', async (type) => {
    const ask = vi.spyOn(api, 'findJobs').mockResolvedValue({ added: 1, undatedLeft: 0 })
    const buttons = await open()
    await buttons.get('select').setValue(type)
    await click(buttons, 2)
    expect(ask).toHaveBeenCalledWith(type, false)
  })

  it('looks for jobs without a date when I choose that', async () => {
    const ask = vi.spyOn(api, 'findJobs').mockResolvedValue({ added: 1, undatedLeft: 0 })
    const buttons = await open()
    await buttons.get('[aria-label="Date of the job"]').setValue('undated')
    await click(buttons, 2)
    expect(ask).toHaveBeenCalledWith('', true)
  })

  it.each([
    [1, '1 new job added under "to apply".'],
    [15, '15 new jobs added under "to apply".'],
  ])('opens the %i jobs to apply to', async (added, message) => {
    expect(messages(await find(added))).toEqual([message])
    expect(push).toHaveBeenCalledWith({ path: '/', query: { show: 'to apply' } })
  })

  it('loads the list again', async () => {
    const before = changes.value
    await find(1)
    expect(changes.value).toBe(before + 1)
  })

  it('also works during a refresh', async () => {
    await find(1, task('jobs', { running: true }))
    expect(push).toHaveBeenCalled()
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'findJobs').mockRejectedValue(new ApiError(500, 'down'))
    const buttons = await open()
    await click(buttons, 2)
    expect(buttons.get('[role=alert]').text()).toBe('down')
  })
})

describe('Find new jobs when nothing is left', () => {
  beforeEach(() => push.mockClear())

  it('advises a refresh when nothing is left', async () => {
    expect(messages(await find(0))[0]).toContain('Click "Refresh jobs"')
    expect(push).not.toHaveBeenCalled()
  })

  it('says how many jobs without a date are left', async () => {
    vi.spyOn(api, 'findJobs').mockResolvedValue({ added: 0, undatedLeft: 4 })
    const buttons = await open()
    await click(buttons, 2)
    expect(messages(buttons)[0]).toContain('Without a date: 4 left')
  })

  it('does not advise jobs without a date when there are none', async () => {
    expect(messages(await find(0))[0]).not.toContain('Without a date')
  })

  it('says so when no jobs without a date could be added', async () => {
    vi.spyOn(api, 'findJobs').mockResolvedValue({ added: 0, undatedLeft: 4 })
    const buttons = await open()
    await buttons.get('[aria-label="Date of the job"]').setValue('undated')
    await click(buttons, 2)
    expect(messages(buttons)[0]).toContain('without a date could be added')
  })
})
