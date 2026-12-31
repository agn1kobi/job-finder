import { shallowMount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import MainTemplate from '@/components/templates/MainTemplate.vue'
import ApplicationsPage from '@/pages/ApplicationsPage.vue'

describe('ApplicationsPage', () => {
  it('has a title', () => {
    expect(shallowMount(ApplicationsPage).getComponent(MainTemplate).props('title')).toBe('My applications')
  })
})
