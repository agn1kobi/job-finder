import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '@/api/actions'
import { changes } from '@/api/changes'
import { ApiError } from '@/api/client'
import SponsorButtons from '@/components/organisms/SponsorButtons.vue'

const messageOf = (buttons: VueWrapper) => buttons.get('[role=status]').text()

async function click(buttons: VueWrapper, i: number) {
  await buttons.findAll('button')[i]?.trigger('click')
  await flushPromises()
}

describe('SponsorButtons', () => {
  let buttons: VueWrapper

  beforeEach(() => {
    buttons = mount(SponsorButtons)
  })

  it('says how many companies are on the register', async () => {
    vi.spyOn(api, 'downloadRegister').mockResolvedValue(12)
    await click(buttons, 0)
    expect(messageOf(buttons)).toContain('12 companies are on the register.')
  })

  it('shows how far the search is', async () => {
    vi.spyOn(api, 'findWebsites').mockImplementation((onProgress) => {
      onProgress(50, 90)
      return new Promise(() => undefined)
    })
    await click(buttons, 1)
    expect(messageOf(buttons)).toContain('50 of 90 companies checked')
  })

  it.each([
    [0, false, 'Every company was already checked.'],
    [7, false, 'Done: 7 companies checked.'],
    [50, true, '50 companies checked, and there are more. Click "Find websites" again to go on.'],
  ])('after %i companies, more: %s', async (checked, more, want) => {
    vi.spyOn(api, 'findWebsites').mockResolvedValue({ checked, more })
    await click(buttons, 1)
    expect(messageOf(buttons)).toBe(want)
  })

  it('cannot be clicked twice', async () => {
    vi.spyOn(api, 'downloadRegister').mockReturnValue(new Promise(() => undefined))
    await click(buttons, 0)
    expect(buttons.findAll('button:disabled')).toHaveLength(2)
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'downloadRegister').mockRejectedValue(new ApiError(409, 'still busy'))
    await click(buttons, 0)
    expect(buttons.get('[role=alert]').text()).toBe('still busy')
  })

  it('makes the rest of the page load again', async () => {
    vi.spyOn(api, 'downloadRegister').mockResolvedValue(1)
    const before = changes.value
    await click(buttons, 0)
    expect(changes.value).toBe(before + 1)
  })
})
