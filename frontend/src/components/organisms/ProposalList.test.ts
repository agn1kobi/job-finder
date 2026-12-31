import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'
import * as api from '@/api/proposals'
import { anApplication } from '@/applications/builder'
import ProposalList from '@/components/organisms/ProposalList.vue'
import { anEmail, aProposal } from '@/proposals/builder'

const first = aProposal({ company: 'First', emails: [anEmail({ id: 'a' })] })
const second = aProposal({ company: 'Second', emails: [anEmail({ id: 'b' })] })

async function open() {
  const list = mount(ProposalList)
  await flushPromises()
  return list
}

async function click(list: VueWrapper, name: string) {
  await list
    .findAll('button')
    .find((button) => button.text() === name)
    ?.trigger('click')
  await flushPromises()
}

describe('ProposalList', () => {
  beforeEach(() => {
    vi.spyOn(api, 'getProposals').mockResolvedValueOnce([first, second]).mockResolvedValue([second])
    vi.spyOn(api, 'accept').mockResolvedValue(anApplication({ company: 'First', stage: 'rejected' }))
    vi.spyOn(api, 'reject').mockResolvedValue({})
  })

  it.each([
    ['Accept', 'Saved: First: Developer is now "rejected".'],
    ['Reject', 'Rejected. These emails will not propose this again.'],
  ])('%s takes the proposal away and says so', async (button, message) => {
    const list = await open()
    await click(list, button)
    expect(list.findAll('h2').map((title) => title.text())).toEqual(['Second: Developer'])
    expect(list.get('[role=status]').text()).toBe(message)
  })

  it('keeps the proposal when the server refuses', async () => {
    vi.spyOn(api, 'accept').mockRejectedValue(new ApiError(409, 'nothing to change'))
    const list = await open()
    await click(list, 'Accept')
    expect(list.findAll('article')).toHaveLength(2)
    expect(list.get('[role=alert]').text()).toBe('nothing to change')
  })

  it('says so when there is nothing to decide', async () => {
    vi.spyOn(api, 'getProposals').mockReset().mockResolvedValue([])
    expect((await open()).text()).toContain('Nothing to decide.')
  })
})
