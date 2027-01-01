import { describe, expect, it } from 'vitest'

import { inOrder } from '@/inOrder'

describe('inOrder', () => {
  const dates = ['', '2026-12-01', '2026-12-20']

  it.each([
    [false, ['2026-12-01', '2026-12-20', '']],
    [true, ['2026-12-20', '2026-12-01', '']],
  ])('puts a missing value last, when down is %s', (down, want) => {
    expect(inOrder(dates, (date) => date, down)).toEqual(want)
  })

  it('keeps rows with the same value as they were', () => {
    const rows = [{ id: 'b' }, { id: 'a' }]
    expect(inOrder(rows, () => '2026-12-20', true)).toEqual(rows)
  })
})
