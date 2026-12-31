import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ProblemMessage from '@/components/molecules/ProblemMessage.vue'

describe('ProblemMessage', () => {
  it('says what is wrong', () => {
    const message = mount(ProblemMessage, {
      props: { problem: { message: 'It is down.', signedOut: false } },
    })
    expect(message.text()).toBe('It is down.')
  })

  it('links to the sign-in when you are signed out', () => {
    const message = mount(ProblemMessage, { props: { problem: { message: 'Signed out.', signedOut: true } } })
    expect(message.get('a').attributes('href')).toBe('/login')
  })
})
