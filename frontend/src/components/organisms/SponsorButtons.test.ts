import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import * as api from '@/api/actions'
import { changes } from '@/api/changes'
import { ApiError } from '@/api/client'
import * as workApi from '@/api/work'
import type { Kind, Work } from '@/api/work'
import SponsorButtons from '@/components/organisms/SponsorButtons.vue'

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
  const buttons = mount(SponsorButtons)
  await flushPromises()
  return buttons
}

async function click(buttons: VueWrapper, i: number) {
  await buttons.findAll('button')[i]?.trigger('click')
  await flushPromises()
}

const messageOf = (buttons: VueWrapper) => buttons.get('[role=status]').text()

describe('SponsorButtons', () => {
  it('says how many companies are on the register', async () => {
    vi.spyOn(api, 'downloadRegister').mockResolvedValue(12)
    const buttons = await open()
    await click(buttons, 0)
    expect(messageOf(buttons)).toContain('12 companies are on the register.')
  })

  it('starts the search, and cannot be clicked twice', async () => {
    const start = vi.spyOn(workApi, 'startWork').mockResolvedValue([task('websites', { running: true })])
    const buttons = await open()
    await click(buttons, 1)
    expect(start).toHaveBeenCalledWith('websites')
    expect(buttons.findAll('button:disabled')).toHaveLength(1)
  })

  it('shows how a search ended while the page was closed', async () => {
    expect(messageOf(await open(task('websites', { found: 7 })))).toBe('Done: 7 companies checked.')
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'downloadRegister').mockRejectedValue(new ApiError(409, 'still busy'))
    const buttons = await open()
    await click(buttons, 0)
    expect(buttons.get('[role=alert]').text()).toBe('still busy')
  })

  it('says that the search could not start', async () => {
    vi.spyOn(workApi, 'startWork').mockRejectedValue(new ApiError(500, 'no queue'))
    const buttons = await open()
    await click(buttons, 1)
    expect(buttons.get('[role=alert]').text()).toBe('no queue')
  })

  it('makes the rest of the page load again', async () => {
    vi.spyOn(api, 'downloadRegister').mockResolvedValue(1)
    const before = changes.value
    await click(await open(), 0)
    expect(changes.value).toBe(before + 1)
  })
})
