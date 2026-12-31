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
      emails: [anEmail({ subject: 'Thank you' })],
    })
    expect((await open()).get('a').text()).toBe('Thank you')
  })

  it('says so when there are none', async () => {
    vi.spyOn(api, 'getHistory').mockResolvedValue({ application: anApplication(), emails: [] })
    expect((await open()).text()).toContain('No emails')
  })

  it('says so when the application does not exist', async () => {
    vi.spyOn(api, 'getHistory').mockRejectedValue(new ApiError(404, 'this application does not exist'))
    expect((await open()).get('[role=alert]').text()).toBe('this application does not exist')
  })
})
