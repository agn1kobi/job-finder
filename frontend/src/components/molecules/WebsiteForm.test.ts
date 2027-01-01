import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'

import WebsiteForm from '@/components/molecules/WebsiteForm.vue'

const show = (website: string, busy = false) => mount(WebsiteForm, { props: { website, busy } })

it('starts with the website that is known', () => {
  expect(show('https://example.com').get('input').element.value).toBe('https://example.com')
})

it('gives what I typed', async () => {
  const form = show('')
  await form.get('input').setValue('example.org')
  await form.get('form').trigger('submit')
  expect(form.emitted('save')).toEqual([['example.org']])
})

it('cannot be sent twice', () => {
  expect(show('', true).get('button').attributes('disabled')).toBeDefined()
})
