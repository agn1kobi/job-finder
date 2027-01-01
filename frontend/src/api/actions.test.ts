import { describe, expect, it, vi } from 'vitest'

import { downloadRegister } from '@/api/actions'

describe('downloadRegister', () => {
  it('counts the companies', async () => {
    vi.stubGlobal('fetch', () => Promise.resolve(new Response('{"companies":12}')))
    expect(await downloadRegister()).toBe(12)
  })
})
