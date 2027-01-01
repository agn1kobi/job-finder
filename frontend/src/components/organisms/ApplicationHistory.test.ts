import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import * as api from '@/api/applications'
import { ApiError } from '@/api/client'
import { anApplication } from '@/applications/builder'
import ApplicationHistory from '@/components/organisms/ApplicationHistory.vue'
import { anEmail } from '@/proposals/builder'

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
