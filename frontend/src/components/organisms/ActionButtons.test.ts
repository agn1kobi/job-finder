import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '@/api/actions'
import { changes } from '@/api/changes'
import { ApiError } from '@/api/client'
import ActionButtons from '@/components/organisms/ActionButtons.vue'
import * as files from '@/saveFile'

const push = vi.fn()
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))

const click = (buttons: VueWrapper, i: number) => buttons.findAll('button')[i]?.trigger('click')
const messageOf = (buttons: VueWrapper) => buttons.get('[role=status]').text()

describe('ActionButtons', () => {
  let buttons: VueWrapper

  beforeEach(() => {
    buttons = mount(ActionButtons)
  })

  it('shows how far the email is', async () => {
    vi.spyOn(api, 'checkEmail').mockImplementation((onProgress) => {
      onProgress(5, 9)
      return new Promise(() => undefined)
    })
    await click(buttons, 0)
    expect(messageOf(buttons)).toContain('5 of 9 new emails stored')
  })

  it.each([
    [1, false, 'Done: 1 new email.'],
    [2, false, 'Done: 2 new emails.'],
    [2, true, '2 emails stored, and there are more. Click "Check email" again to go on.'],
  ])('after %i emails, more: %s', async (added, more, want) => {
    vi.spyOn(api, 'checkEmail').mockResolvedValue({ added, more })
    await click(buttons, 0)
    await flushPromises()
    expect(messageOf(buttons)).toBe(want)
  })

  it('saves the backup as a file', async () => {
    const file = new Blob()
    const saveFile = vi.spyOn(files, 'saveFile').mockReturnValue()
    vi.spyOn(api, 'makeBackup').mockResolvedValue(file)
    await click(buttons, 2)
    await flushPromises()
    expect(saveFile).toHaveBeenCalledWith(file, expect.stringMatching(/^job-finder-\d{4}-\d\d-\d\d\.dump$/))
  })

  it('cannot be clicked twice', async () => {
    vi.spyOn(api, 'findJobs').mockReturnValue(new Promise(() => undefined))
    await click(buttons, 1)
    expect(buttons.findAll('button:disabled')).toHaveLength(3)
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'findJobs').mockRejectedValue(new ApiError(409, 'still busy'))
    await click(buttons, 1)
    await flushPromises()
    expect(buttons.get('[role=alert]').text()).toBe('still busy')
  })

  it('makes the rest of the page load again', async () => {
    vi.spyOn(api, 'findJobs').mockResolvedValue(1)
    const before = changes.value
    await click(buttons, 1)
    await flushPromises()
    expect(changes.value).toBe(before + 1)
  })
})

describe('Find new jobs', () => {
  let buttons: VueWrapper

  beforeEach(() => {
    push.mockClear()
    buttons = mount(ActionButtons)
  })

  it('says how many jobs are new', async () => {
    vi.spyOn(api, 'findJobs').mockResolvedValue(3)
    await click(buttons, 1)
    await flushPromises()
    expect(messageOf(buttons)).toBe('3 new jobs added under "to apply".')
  })

  it.each([
    [3, [[{ path: '/', query: { show: 'to apply' } }]]],
    [0, []],
  ])('after %i new jobs, opens only the ones to apply to', async (added, want) => {
    vi.spyOn(api, 'findJobs').mockResolvedValue(added)
    await click(buttons, 1)
    await flushPromises()
    expect(push.mock.calls).toEqual(want)
  })
})
