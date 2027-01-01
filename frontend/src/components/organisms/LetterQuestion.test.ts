import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'
import * as api from '@/api/letters'
import LetterQuestion from '@/components/organisms/LetterQuestion.vue'

const copy = vi.fn<(text: string) => Promise<void>>()

async function open() {
  const page = mount(LetterQuestion, { props: { id: '7' } })
  await flushPromises()
  return page
}

beforeEach(() => {
  copy.mockReset().mockResolvedValue()
  vi.stubGlobal('navigator', { clipboard: { writeText: copy } })
  vi.spyOn(api, 'getJobText').mockResolvedValue('You test.')
  vi.spyOn(api, 'getLetter').mockResolvedValue({
    company: 'Example',
    role: 'Tester',
    link: 'https://example.com/1',
    instructions: 'Write my letter',
  })
})

describe('LetterQuestion', () => {
  it('shows what the page of the job says', async () => {
    expect((await open()).get('textarea').element.value).toBe('You test.')
  })

  it('has the button above the job, so that I do not have to scroll', async () => {
    const parts = (await open()).findAll('button, textarea').map((part) => part.element.tagName)
    expect(parts).toEqual(['BUTTON', 'TEXTAREA'])
  })

  it('copies the instructions with the job', async () => {
    const page = await open()
    await page.get('button').trigger('click')
    expect(copy).toHaveBeenCalledWith('Write my letter\n\n<job>\nYou test.\n</job>')
  })

  it('copies what I changed', async () => {
    const page = await open()
    await page.get('textarea').setValue('You test a lot.')
    await page.get('button').trigger('click')
    expect(copy.mock.calls[0]?.[0]).toContain('You test a lot.')
  })

  it('says so when the browser refuses to copy', async () => {
    copy.mockRejectedValue(new Error('no'))
    const page = await open()
    await page.get('button').trigger('click')
    await flushPromises()
    expect(page.get('[role=status]').text()).toContain('does not let this page copy')
  })

  it('asks for the text when the page cannot be read', async () => {
    vi.spyOn(api, 'getJobText').mockRejectedValue(new ApiError(409, 'paste its text'))
    const page = await open()
    expect(page.get('[role=alert]').text()).toBe('paste its text')
    expect(page.get('button').attributes('disabled')).toBeDefined()
  })
})
