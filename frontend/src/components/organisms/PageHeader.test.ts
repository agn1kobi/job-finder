import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'
import * as api from '@/api/status'
import PageHeader from '@/components/organisms/PageHeader.vue'

async function show(...data: api.Freshness[]) {
  vi.spyOn(api, 'getStatus').mockResolvedValue({
    data,
    proposals: 0,
    canUseGmail: false,
    gmailConnected: null,
  })
  const status = mount(PageHeader, { global: { stubs: { RouterLink: RouterLinkStub } } })
  await flushPromises()
  return status
}

describe('PageHeader', () => {
  it('says what needs attention', async () => {
    const header = await show(
      { text: 'Jobs: too old', bad: true },
      { text: 'Email: just updated', bad: false },
    )
    expect(header.findAll('li').map((item) => item.text())).toEqual(['Jobs: too old'])
  })

  it('has no bar when all is well', async () => {
    expect((await show({ text: 'Jobs: just updated', bad: false })).find('.status').exists()).toBe(false)
  })

  it('says so when it cannot load', async () => {
    vi.spyOn(api, 'getStatus').mockRejectedValue(new ApiError(500, 'It is down.'))
    const status = mount(PageHeader, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(status.get('[role=alert]').text()).toBe('It is down.')
  })

  async function showGmail(gmailConnected: string | null, ...data: api.Freshness[]) {
    vi.spyOn(api, 'getStatus').mockResolvedValue({ data, proposals: 0, canUseGmail: true, gmailConnected })
    const header = mount(PageHeader, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    return header
  }

  it('asks to connect Gmail', async () => {
    expect((await showGmail(null)).get('li a').text()).toBe('Connect Gmail')
  })

  it('says nothing about Gmail when it is connected and all is well', async () => {
    expect((await showGmail('2026-12-31T10:00:00Z')).find('.status').exists()).toBe(false)
  })

  it('lets you connect again when something is wrong', async () => {
    const header = await showGmail('2026-12-31T10:00:00Z', { text: 'Email: failed', bad: true })
    expect(header.get('li a').text()).toBe('Connect again')
  })
})
