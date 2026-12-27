import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import SearchInput from './SearchInput.vue'

describe('SearchInput', () => {
  it('renders surface variant, emits updates, shows shortcut when empty, and clears cleanly', async () => {
    const wrapper = mount(SearchInput, {
      props: {
        modelValue: '',
        placeholder: 'Search apps',
        shortcut: '/',
      },
    })

    expect(wrapper.classes()).toContain('my-search')
    expect(wrapper.find('kbd').text()).toBe('/')
    expect(wrapper.find('button').exists()).toBe(false)

    await wrapper.find('input').setValue('docker')
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['docker'])

    await wrapper.setProps({ modelValue: 'docker' })
    expect(wrapper.find('kbd').exists()).toBe(false)
    const clearBtn = wrapper.find('button')
    expect(clearBtn.exists()).toBe(true)

    await clearBtn.trigger('click')
    expect(wrapper.emitted('update:modelValue')?.[1]).toEqual([''])
    expect(wrapper.emitted('clear')).toHaveLength(1)
  })

  it('applies custom classes to the current input across variant changes', async () => {
    const wrapper = mount(SearchInput, { props: { modelValue: '', inputClass: 'font-mono' } })
    await wrapper.vm.$nextTick()
    expect(wrapper.get('input').classes()).toContain('font-mono')
    await wrapper.setProps({ inputClass: 'text-sm', variant: 'glass' })
    expect(wrapper.get('input').classes()).toContain('text-sm')
    expect(wrapper.get('input').classes()).not.toContain('font-mono')
    wrapper.unmount()
  })

  it('renders glass variant with my-glass pill classes and suffix slot', () => {
    const wrapper = mount(SearchInput, {
      props: {
        modelValue: '',
        variant: 'glass',
      },
      slots: {
        suffix: '<span class="test-suffix">Sort</span>',
      },
    })

    expect(wrapper.classes()).toContain('my-glass')
    expect(wrapper.classes()).toContain('my-pill')
    expect(wrapper.find('.test-suffix').text()).toBe('Sort')
    expect(typeof wrapper.vm.focus).toBe('function')
  })
})
