import type { Application } from '@/api/applications'

const day = new Intl.DateTimeFormat('sv-SE', { dateStyle: 'short' })
const time = new Intl.DateTimeFormat('en-GB', { timeStyle: 'short' })

export function momentApplied({ appliedAt, dateApplied }: Application) {
  if (!appliedAt) return { day: dateApplied, time: '' }
  const moment = new Date(appliedAt)
  return { day: day.format(moment), time: time.format(moment) }
}
