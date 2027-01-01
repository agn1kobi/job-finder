import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/api/client'
import * as api from '@/api/letters'
import LetterEditor from '@/components/organisms/LetterEditor.vue'

const aLetter = (part: Partial<api.Letter> = {}): api.Letter => ({
  company: 'Example',
  role: 'Tester',
  link: 'https://example.com/1',
  job: 'You test.',
  text: '',
  question: 'Write my letter',
  ...part,
})

async function open(part: Partial<api.Letter> = {}) {
  vi.spyOn(api, 'getLetter').mockResolvedValue(aLetter(part))
  const page = mount(LetterEditor, { props: { id: '7' } })
  await flushPromises()
  return page
}

type Page = Awaited<ReturnType<typeof open>>

const button = (page: Page, name: string) => page.findAll('button').find((one) => one.text() === name)
const jobIn = (page: Page) => page.get<HTMLTextAreaElement>('[name=job]').element.value

async function click(page: Page, name: string) {
  await button(page, name)?.trigger('click')
  await flushPromises()
}

const copy = vi.fn<(text: string) => Promise<void>>()

beforeEach(() => {
  copy.mockReset().mockResolvedValue()
  vi.stubGlobal('navigator', { clipboard: { writeText: copy } })
  vi.spyOn(api, 'readJob').mockResolvedValue(aLetter({ job: 'From the page' }))
  vi.spyOn(api, 'saveLetter').mockImplementation((_, job, text) => Promise.resolve(aLetter({ job, text })))
})

describe('the job in LetterEditor', () => {
  it('is read from its page the first time', async () => {
    expect(jobIn(await open({ job: '' }))).toBe('From the page')
  })

  it('is not read again when it is saved', async () => {
    expect(jobIn(await open())).toBe('You test.')
    expect(api.readJob).not.toHaveBeenCalled()
  })

  it('is not read without a link', async () => {
    await open({ job: '', link: '' })
    expect(api.readJob).not.toHaveBeenCalled()
  })

  it('can be pasted when its page cannot be read', async () => {
    vi.spyOn(api, 'readJob').mockRejectedValue(new ApiError(409, 'paste its text'))
    const page = await open({ job: '' })
    expect(page.get('[role=alert]').text()).toBe('paste its text')
    expect(page.find('[name=job]').exists()).toBe(true)
  })

  it('keeps a letter that is not saved when it is read again', async () => {
    const page = await open()
    await page.get('[name=letter]').setValue('Dear Example')
    await click(page, 'Read the page again')
    expect(page.get<HTMLTextAreaElement>('[name=letter]').element.value).toBe('Dear Example')
    expect(page.text()).toContain('Not saved yet')
  })
})

describe('the question in LetterEditor', () => {
  it('is copied after the job is saved', async () => {
    const page = await open()
    await page.get('[name=job]').setValue('You test a lot.')
    await click(page, 'Copy the question for Claude')
    expect(api.saveLetter).toHaveBeenCalledWith('7', 'You test a lot.', '')
    expect(copy).toHaveBeenCalledWith('Write my letter')
  })

  it('says so when the browser refuses', async () => {
    copy.mockRejectedValue(new Error('no'))
    const page = await open()
    await click(page, 'Copy the question for Claude')
    expect(page.get('[role=status]').text()).toContain('does not let this page copy')
  })

  it('needs a job', async () => {
    const page = await open({ job: '', link: '' })
    expect(button(page, 'Copy the question for Claude')?.attributes('disabled')).toBeDefined()
  })
})

describe('the letter in LetterEditor', () => {
  it('is saved', async () => {
    const page = await open()
    await page.get('[name=letter]').setValue('Dear Example')
    await click(page, 'Save')
    expect(api.saveLetter).toHaveBeenCalledWith('7', 'You test.', 'Dear Example')
    expect(page.get('[role=status]').text()).toBe('Saved.')
  })

  it('has nothing to save before it changes', async () => {
    expect(button(await open(), 'Save')?.attributes('disabled')).toBeDefined()
  })
})
