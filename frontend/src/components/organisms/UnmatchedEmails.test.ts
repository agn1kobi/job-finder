import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { changes } from '@/api/changes'
import { ApiError } from '@/api/client'
import * as api from '@/api/proposals'
import { anApplication } from '@/applications/builder'
import UnmatchedEmails from '@/components/organisms/UnmatchedEmails.vue'
import { anUnmatchedEmail } from '@/proposals/builder'

async function click(list: VueWrapper, name: string) {
  await list
    .findAll('button')
    .find((button) => button.text() === name)
    ?.trigger('click')
  await flushPromises()
}

async function open(part: Partial<api.UnmatchedEmail> = {}) {
  const list = mount(UnmatchedEmails, {
    props: {
      emails: [anUnmatchedEmail(part)],
      applications: [
        anApplication({ id: '1', company: 'Zebra' }),
        anApplication({ id: '2', company: 'Alpha' }),
        anApplication({ id: '3', company: 'Example' }),
      ],
    },
  })
  await click(list, 'Choose an application')
  return list
}

const messageOf = (list: VueWrapper) => list.get('[role=status]').text()

describe('UnmatchedEmails', () => {
  it.each([
    [0, false],
    [1, true],
  ])('with %i emails, it is there: %s', (count, want) => {
    const emails = Array.from({ length: count }, () => anUnmatchedEmail())
    expect(
      mount(UnmatchedEmails, { props: { emails, applications: [] } })
        .find('details')
        .exists(),
    ).toBe(want)
  })
})

describe('a choice in UnmatchedEmails', () => {
  beforeEach(() => {
    vi.spyOn(api, 'placeEmail').mockResolvedValue(anApplication({ stage: 'rejected' }))
    vi.spyOn(api, 'addFromEmail').mockResolvedValue(anApplication({ role: '' }))
    vi.spyOn(api, 'ignoreEmail').mockResolvedValue({})
  })

  it('puts the applications at that company first, and the others by name', async () => {
    const options = (await open({ applications: ['3'] })).findAll('optgroup option')
    expect(options.map((option) => option.attributes('value'))).toEqual(['3', '2', '1'])
  })

  it('suggests an application at that company', async () => {
    const list = await open({ applications: ['3'] })
    await click(list, 'It is this one')
    expect(api.placeEmail).toHaveBeenCalledWith('which', '3')
    expect(messageOf(list)).toBe('Saved at Example: Developer, which is "rejected".')
  })

  it('takes the application that I choose', async () => {
    const list = await open()
    await list.get('select').setValue('1')
    await click(list, 'It is this one')
    expect(api.placeEmail).toHaveBeenCalledWith('which', '1')
  })

  it('cannot save without an application', async () => {
    expect((await open()).get('button:disabled').text()).toBe('It is this one')
  })

  it('adds a new application with what I typed', async () => {
    const list = await open()
    await list.get('input[aria-label=Role]').setValue('Tester')
    await click(list, 'Add as a new one')
    expect(api.addFromEmail).toHaveBeenCalledWith('which', 'Example', 'Tester')
    expect(messageOf(list)).toContain('(no role)')
  })

  it('ignores an email', async () => {
    const list = await open()
    await click(list, 'Ignore this email')
    expect(api.ignoreEmail).toHaveBeenCalledWith('which')
    expect(messageOf(list)).toBe('Ignored.')
  })

  it('makes the rest of the page load again', async () => {
    const before = changes.value
    await click(await open(), 'Ignore this email')
    expect(changes.value).toBe(before + 1)
  })

  it('says what went wrong', async () => {
    vi.spyOn(api, 'addFromEmail').mockRejectedValue(new ApiError(409, 'fill in the company'))
    const list = await open()
    await click(list, 'Add as a new one')
    expect(list.get('[role=alert]').text()).toBe('fill in the company')
  })
})
