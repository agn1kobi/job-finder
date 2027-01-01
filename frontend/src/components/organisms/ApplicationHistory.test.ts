import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import * as api from '@/api/applications'
import { ApiError } from '@/api/client'
import * as emails from '@/api/emails'
import { anApplication } from '@/applications/builder'
import ApplicationHistory from '@/components/organisms/ApplicationHistory.vue'
import { anEmail } from '@/emails/builder'

async function open() {
  const history = mount(ApplicationHistory, { props: { id: '1' } })
  await flushPromises()
  return history
}

describe('ApplicationHistory', () => {
  it('shows the emails', async () => {
    vi.spyOn(api, 'getHistory').mockResolvedValue({
      application: anApplication(),
      duplicates: [],
      emails: [anEmail({ subject: 'Thank you' })],
    })
    expect((await open()).get('a').text()).toBe('Thank you')
  })

  it('says so when there are none', async () => {
    vi.spyOn(api, 'getHistory').mockResolvedValue({
      application: anApplication(),
      duplicates: [],
      emails: [],
    })
    expect((await open()).text()).toContain('No emails')
  })

  it('says so when the application does not exist', async () => {
    vi.spyOn(api, 'getHistory').mockRejectedValue(new ApiError(404, 'this application does not exist'))
    expect((await open()).get('[role=alert]').text()).toBe('this application does not exist')
  })

  it('puts a duplicate back in the list', async () => {
    vi.spyOn(api, 'getHistory').mockResolvedValue({
      application: anApplication(),
      duplicates: [anApplication({ id: '2', role: 'Tester' })],
      emails: [],
    })
    vi.spyOn(api, 'unmarkDuplicate').mockResolvedValue(anApplication({ id: '2' }))
    const history = await open()
    await history.get('button').trigger('click')
    await flushPromises()
    expect(api.unmarkDuplicate).toHaveBeenCalledWith('2')
    expect(history.get('[role=status]').text()).toBe('Example: Tester is back in your list.')
  })

  it('says why a duplicate could not go back', async () => {
    vi.spyOn(api, 'getHistory').mockResolvedValue({
      application: anApplication(),
      duplicates: [anApplication({ id: '2', link: 'https://example.com/2' })],
      emails: [],
    })
    vi.spyOn(api, 'unmarkDuplicate').mockRejectedValue(new ApiError(404, 'gone'))
    const history = await open()
    await history.get('button').trigger('click')
    await flushPromises()
    expect(history.get('[role=alert]').text()).toBe('gone')
  })
})

describe('an email at the wrong application', () => {
  async function openMove(part = {}) {
    vi.spyOn(api, 'getHistory').mockResolvedValue({
      application: anApplication({ id: '1', companyId: '7' }),
      duplicates: [],
      emails: [anEmail({ id: 'no', ...part })],
    })
    vi.spyOn(api, 'getApplications').mockResolvedValue([
      anApplication({ id: '1', companyId: '7' }),
      anApplication({ id: '2', companyId: '7', role: 'Tester' }),
      anApplication({ id: '3', companyId: '8', company: 'Another' }),
    ])
    const history = await open()
    const button = history.findAll('button').find((one) => one.text() === 'Not about this application')
    await button?.trigger('click')
    await flushPromises()
    return history
  }

  const click = async (history: Awaited<ReturnType<typeof open>>, name: string) => {
    await history
      .findAll('button')
      .find((button) => button.text() === name)
      ?.trigger('click')
    await flushPromises()
  }

  it('offers the others at that company first, and not this one', async () => {
    const options = (await openMove()).findAll('optgroup option')
    expect(options.map((option) => option.attributes('value'))).toEqual(['2', '3'])
  })

  it('moves to the one that I choose', async () => {
    vi.spyOn(emails, 'placeEmail').mockResolvedValue(anApplication({ role: 'Tester', stage: 'rejected' }))
    const history = await openMove()
    await click(history, 'It is this one')
    expect(emails.placeEmail).toHaveBeenCalledWith('no', '2')
    expect(history.get('[role=status]').text()).toContain('Saved at Example: Tester')
  })

  it('moves to a new one', async () => {
    vi.spyOn(emails, 'addFromEmail').mockResolvedValue(anApplication())
    const history = await openMove()
    await click(history, 'Add as a new one')
    expect(emails.addFromEmail).toHaveBeenCalledWith('no', 'Example', '')
  })

  it('says what went wrong', async () => {
    vi.spyOn(emails, 'placeEmail').mockRejectedValue(new ApiError(409, 'not possible'))
    const history = await openMove()
    await click(history, 'It is this one')
    expect(history.get('[role=alert]').text()).toBe('not possible')
  })

  it('cannot be moved when it says nothing', async () => {
    expect((await openMove({ result: '' })).find('button').exists()).toBe(false)
  })
})
