import { flushPromises } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '@/api/applications'
import { ApiError } from '@/api/client'
import { anApplication } from '@/applications/builder'
import { useApplications } from '@/applications/useApplications'

const first = anApplication({ id: '1' })
const second = anApplication({ id: '2' })

async function loaded() {
  const list = useApplications()
  await flushPromises()
  return list
}

describe('useApplications', () => {
  beforeEach(() => {
    vi.spyOn(api, 'getApplications').mockResolvedValue([first, second])
  })

  it('puts the answer of the server in place of the row', async () => {
    const changed = anApplication({ id: '1', stage: 'rejected' })
    vi.spyOn(api, 'moveTo').mockResolvedValue(changed)
    const { rows, move } = await loaded()
    await move(first, 'rejected')
    expect(rows.value).toEqual([changed, second])
  })

  it('says what changed', async () => {
    vi.spyOn(api, 'moveTo').mockResolvedValue(anApplication({ stage: 'rejected' }))
    const { message, move } = await loaded()
    await move(first, 'rejected')
    expect(message.value).toBe('Example: Developer is now "rejected".')
  })

  it('keeps the row when the server refuses', async () => {
    vi.spyOn(api, 'moveTo').mockRejectedValue(new ApiError(409, 'not possible'))
    const { rows, problem, move } = await loaded()
    await move(first, 'skipped')
    expect(rows.value).toEqual([first, second])
    expect(problem.value?.message).toBe('not possible')
  })
})
