import { expect, it } from 'vitest'

import type { Work } from '@/api/work'
import { workText } from '@/workText'

const work = (values: Partial<Work>): Work => ({
  kind: 'email',
  running: false,
  waiting: false,
  done: 0,
  total: 0,
  found: 0,
  problem: '',
  silent: false,
  ...values,
})

it.each<[string, Partial<Work>]>([
  ['Looking for new emails… You can close this page.', { running: true }],
  ['5 of 9 new emails stored. You can close this page.', { running: true, done: 5, total: 9 }],
  [
    '5 of 9 new emails stored. It tries again after a problem: down',
    { running: true, done: 5, total: 9, problem: 'down' },
  ],
  ['"Check email" went quiet. Click it again to go on.', { running: true, silent: true }],
  [
    '"Check email" waits until other work is done. You can close this page.',
    { running: true, waiting: true },
  ],
  ['"Check email" stopped: down', { problem: 'down' }],
  ['Done: 1 new email.', { found: 1 }],
  ['Done: 2 new emails.', { found: 2 }],
  ['Done: jobs of 7 companies saved. "Find new jobs" picks from them.', { kind: 'jobs', found: 7 }],
  ['The jobs of every company were already saved in the last 12 hours.', { kind: 'jobs' }],
  ['Done: 7 companies checked.', { kind: 'websites', found: 7 }],
  ['Every company was already checked.', { kind: 'websites' }],
])('says: %s', (want, values) => {
  expect(workText(work(values))).toBe(want)
})
