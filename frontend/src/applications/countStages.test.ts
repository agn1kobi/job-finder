import { expect, it } from 'vitest'

import { countStages } from '@/applications/countStages'

it('counts each stage, in the usual order', () => {
  expect(countStages(['rejected', 'applied', 'rejected'])).toBe('1 applied, 2 rejected')
})
