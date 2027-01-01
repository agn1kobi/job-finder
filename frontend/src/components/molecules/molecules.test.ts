import { mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import { anApplication } from '@/applications/builder'
import ApplicationRow from '@/components/molecules/ApplicationRow.vue'
import EmailLine from '@/components/molecules/EmailLine.vue'
import MainMenu from '@/components/molecules/MainMenu.vue'
import ProposalCard from '@/components/molecules/ProposalCard.vue'
import SortHeader from '@/components/molecules/SortHeader.vue'
import TabList from '@/components/molecules/TabList.vue'
import { anEmail, aProposal } from '@/proposals/builder'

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
    const list = mount(TabList, { props: { label: 'Which', tabs, current: 'applied' } })
    expect(list.get('[aria-current]').text()).toBe('applied 1')
  })

  it('says which tab was clicked', async () => {
    const list = mount(TabList, { props: { label: 'Which', tabs, current: 'all' } })
    await list.findAll('button')[1]?.trigger('click')
    expect(list.emitted('choose')).toEqual([['applied']])
  })
})

describe('ApplicationRow', () => {
  const show = (part = {}, saving = false) =>
    mount(ApplicationRow, {
      props: { row: anApplication(part), saving },
      global: { stubs: { RouterLink: RouterLinkStub } },
    })

  it('says what I already have at that company', () => {
    expect(show({ stagesThere: ['rejected'] }).text()).toContain('I already have there: 1 rejected')
  })

  it('links to an application that looks the same', () => {
    const row = show({ similarId: '5', similarRole: 'Backend Engineer', similarStage: 'applied' })
    expect(row.text()).toMatch(/Looks like\s*Backend Engineer\s*\(applied\)/)
  })

  it('has a button for each stage that fits', () => {
    const buttons = show().findAll('button')
    expect(buttons.map((button) => button.text())).toEqual([
      'in progress',
      'rejected',
      'to apply',
      'duplicate',
    ])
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
    expect(show({ link: 'https://example.com/1' }).get('a[target]').attributes('href')).toBe(
      'https://example.com/1',
    )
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

  it.each([
    [1, '1 duplicate'],
    [2, '2 duplicates'],
  ])('links to %i of its duplicates', (duplicates, want) => {
    expect(show({ duplicates }).get('small a').text()).toBe(want)
  })

  it('warns about a website that was guessed', () => {
    expect(show({ guessedWebsite: 'https://example.com' }).text()).toContain('Found by name')
  })

  it('marks a long wait', () => {
    expect(show({ waitsLong: true }).find('.late').exists()).toBe(true)
  })
})

describe('MainMenu', () => {
  const show = (proposals: number) =>
    mount(MainMenu, { props: { proposals }, global: { stubs: { RouterLink: RouterLinkStub } } })

  it('counts the proposals', () => {
    expect(show(2).get('strong').text()).toBe('2')
  })

  it('has no number without proposals', () => {
    expect(show(0).find('strong').exists()).toBe(false)
  })
})

describe('EmailLine', () => {
  it('links to the email', () => {
    const line = mount(EmailLine, { props: { email: anEmail({ id: 'abc' }) } })
    expect(line.get('a').attributes('href')).toBe('https://mail.google.com/mail/#all/abc')
  })

  it('has something to click without a subject', () => {
    expect(
      mount(EmailLine, { props: { email: anEmail({ subject: '' }) } })
        .get('a')
        .text(),
    ).toBe('(no subject)')
  })
})

describe('ProposalCard', () => {
  const show = (part = {}, saving = false) =>
    mount(ProposalCard, { props: { proposal: aProposal(part), saving } })

  it('shows the old and the new stage', () => {
    expect(
      show()
        .findAll('.stage')
        .map((stage) => stage.text()),
    ).toEqual(['applied', 'rejected'])
  })

  it('shows a new date', () => {
    const card = show({ after: { role: 'Developer', stage: 'applied', dateApplied: '2026-12-03' } })
    expect(card.text()).toContain('Applied on: 2026-12-01 → 2026-12-03')
  })

  it('says that an application is new', () => {
    expect(show({ before: null }).text()).toContain('not in your list yet')
  })

  it('says when the email tells the role', () => {
    const card = show({ before: { role: '', stage: 'applied', dateApplied: '2026-12-01' } })
    expect(card.text()).toContain('Role: unknown → Developer')
  })

  it('shows HTML in an email as text', () => {
    expect(
      show({ emails: [anEmail({ text: '<b>Hi</b>' })] })
        .get('.text')
        .text(),
    ).toBe('<b>Hi</b>')
  })

  it.each([
    [0, 'accept'],
    [1, 'reject'],
  ])('button %i asks to %s', async (i, want) => {
    const card = show()
    await card.findAll('button')[i]?.trigger('click')
    expect(card.emitted()).toHaveProperty(want)
  })

  it('cannot be clicked while something is being saved', () => {
    expect(show({}, true).findAll('button:disabled')).toHaveLength(2)
  })
})
