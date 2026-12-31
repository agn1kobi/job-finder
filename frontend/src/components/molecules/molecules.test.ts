import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { anApplication } from '@/applications/builder'
import ApplicationRow from '@/components/molecules/ApplicationRow.vue'
import SortHeader from '@/components/molecules/SortHeader.vue'
import TabList from '@/components/molecules/TabList.vue'

describe('SortHeader', () => {
  it.each([
    ['-applied', 'company'],
    ['company', '-company'],
    ['-company', 'company'],
  ])('when the order is %s, a click asks for %s', async (order, want) => {
    const header = mount(SortHeader, { props: { name: 'company', order } })
    await header.get('button').trigger('click')
    expect(header.emitted('sort')).toEqual([[want]])
  })
})

describe('TabList', () => {
  const tabs = [
    { name: 'all', count: 2 },
    { name: 'applied', count: 1 },
  ]

  it('marks the current tab', () => {
    const list = mount(TabList, { props: { tabs, current: 'applied' } })
    expect(list.get('[aria-current]').text()).toBe('applied 1')
  })

  it('says which tab was clicked', async () => {
    const list = mount(TabList, { props: { tabs, current: 'all' } })
    await list.findAll('button')[1]?.trigger('click')
    expect(list.emitted('choose')).toEqual([['applied']])
  })
})

describe('ApplicationRow', () => {
  const show = (part = {}, saving = false) =>
    mount(ApplicationRow, { props: { row: anApplication(part), saving } })

  it('has a button for each stage that fits', () => {
    const buttons = show().findAll('button')
    expect(buttons.map((button) => button.text())).toEqual(['in progress', 'rejected', 'to apply'])
  })

  it('asks for the stage of the button', async () => {
    const row = show()
    await row.get('button').trigger('click')
    expect(row.emitted('move')).toEqual([['in progress']])
  })

  it('cannot be clicked while it is being saved', () => {
    expect(show({}, true).get('button').attributes('disabled')).toBeDefined()
  })

  it('links the role to the job', () => {
    expect(show({ link: 'https://example.com/1' }).get('a').attributes('href')).toBe('https://example.com/1')
  })

  it('shows the note when there is no link', () => {
    expect(show({ note: 'from Gmail' }).text()).toContain('from Gmail')
  })

  it.each([
    [1, '1 email'],
    [2, '2 emails'],
  ])('links to %i of its emails', (emails, want) => {
    expect(show({ emails }).get('small a').text()).toBe(want)
  })

  it('warns about a website that was guessed', () => {
    expect(show({ guessedWebsite: 'https://example.com' }).text()).toContain('Found by name')
  })

  it('marks a long wait', () => {
    expect(show({ waitsLong: true }).find('.late').exists()).toBe(true)
  })
})
