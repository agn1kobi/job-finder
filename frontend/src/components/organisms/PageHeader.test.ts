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
  it('says how old the data is', async () => {
    const status = await show({ text: 'Jobs: just updated', bad: false, found: 1, failed: 0 })
    expect(status.get('li').text()).toBe('Jobs: just updated')
  })

  it.each([
    [true, 'bad'],
    [false, 'good'],
  ])('when bad is %s, the lamp is %s', async (bad, lamp) => {
    const status = await show({ text: 'Jobs', bad, found: 1, failed: 0 })
    expect(status.get('.lamp').classes()).toContain(lamp)
  })

  it('says so when it cannot load', async () => {
    vi.spyOn(api, 'getStatus').mockRejectedValue(new ApiError(500, 'It is down.'))
    const status = mount(PageHeader, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(status.get('[role=alert]').text()).toBe('It is down.')
  })

  it.each([
    [null, 'Connect Gmail'],
    ['2026-12-31T10:00:00Z', 'Connect again'],
  ])('when Gmail is connected since %s, the link says %s', async (gmailConnected, want) => {
    vi.spyOn(api, 'getStatus').mockResolvedValue({
      data: [],
      proposals: 0,
      canUseGmail: true,
      gmailConnected,
    })
    const status = mount(PageHeader, { global: { stubs: { RouterLink: RouterLinkStub } } })
    await flushPromises()
    expect(status.get('li a').text()).toBe(want)
  })
})
