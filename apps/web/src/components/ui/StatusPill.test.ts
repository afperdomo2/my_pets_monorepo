// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import StatusPill from './StatusPill.vue'

describe('StatusPill', () => {
  it('renderiza label y variante de tono', () => {
    const wrapper = mount(StatusPill, { props: { label: 'Al día', tone: 'success' } })
    expect(wrapper.text()).toContain('Al día')
    expect(wrapper.classes()).toContain('status-pill--success')
  })
})
