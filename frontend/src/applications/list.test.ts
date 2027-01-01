import { describe, expect, it } from 'vitest'

import { anApplication } from '@/applications/builder'
import { isIn, sorted } from '@/applications/list'

describe('isIn', () => {
  it.each([
    ['all', true],
    ['applied', true],
    ['rejected', false],
    ['waits long', false],
  ])('an applied one in %s: %s', (group, want) => {
    expect(isIn(group, anApplication())).toBe(want)
  })

  it('finds those that wait long', () => {
    expect(isIn('waits long', anApplication({ waitsLong: true }))).toBe(true)
  })
})

describe('sorted', () => {
  const a = anApplication({
    id: 'a',
    company: 'alpha',
    role: 'Tester',
    stage: 'rejected',
    postedOn: '2026-10-01',
    dateApplied: '2026-11-01',
    daysWaiting: 9,
  })
  const b = anApplication({
    id: 'b',
    company: 'Beta',
    role: 'Developer',
    postedOn: '2026-10-20',
    dateApplied: '2026-12-01',
    daysWaiting: 100,
  })
  const missing = anApplication({ id: 'missing', company: '', role: '', dateApplied: '', daysWaiting: null })

  it.each([
    ['company', 'a b missing'],
    ['-company', 'b a missing'],
    ['role', 'b a missing'],
    ['posted', 'a b missing'],
    ['-posted', 'b a missing'],
    ['applied', 'a b missing'],
    ['-applied', 'b a missing'],
    ['days', 'a b missing'],
    ['-days', 'b a missing'],
  ])('by %s: %s', (order, want) => {
    const got = sorted([missing, b, a], order)
    expect(got.map((row) => row.id).join(' ')).toBe(want)
  })

  it('by stage', () => {
    expect(sorted([a, b], 'stage')[0]).toBe(b)
  })

  it('by the last one applied to, when they were posted on the same day', () => {
    const early = anApplication({ id: 'early', postedOn: '2026-12-20', dateApplied: '2026-12-21' })
    const late = anApplication({ id: 'late', postedOn: '2026-12-20', dateApplied: '2026-12-22' })
    expect(sorted([early, late], '-posted')).toEqual([late, early])
  })

  it('by time on the same day, and those without a time below them', () => {
    const early = anApplication({ id: 'early', appliedAt: '2026-12-02T08:00:00Z' })
    const late = anApplication({ id: 'late', appliedAt: '2026-12-02T21:00:00Z' })
    const unknown = anApplication({ id: 'unknown' })
    const got = sorted([unknown, early, late], '-applied')
    expect(got.map((row) => row.id)).toEqual(['late', 'early', 'unknown'])
  })
})
