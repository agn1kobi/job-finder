import { expect, it } from 'vitest'

import { anApplication } from '@/applications/builder'
import { momentApplied } from '@/applications/momentApplied'

it('has the day and time of here', () => {
  const row = anApplication({ appliedAt: new Date(2026, 11, 31, 22, 5).toISOString() })
  expect(momentApplied(row)).toEqual({ day: '2026-12-31', time: '22:05' })
})

it('has only the day when the time is not known', () => {
  expect(momentApplied(anApplication({ dateApplied: '2026-12-02' }))).toEqual({ day: '2026-12-02', time: '' })
})
