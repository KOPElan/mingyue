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
      global: {
        directives: {
          'liquid-glass': {},
        },
      },
    })

    expect(wrapper.classes()).toContain('ui-search-surface')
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

  it('renders glass variant with liquid-glass pill classes and suffix slot', () => {
    const wrapper = mount(SearchInput, {
      props: {
        modelValue: '',
        variant: 'glass',
      },
      slots: {
        suffix: '<span class="test-suffix">Sort</span>',
      },
      global: {
        directives: {
          'liquid-glass': {},
        },
      },
    })

    expect(wrapper.classes()).toContain('liquid-glass')
    expect(wrapper.classes()).toContain('liquid-pill')
    expect(wrapper.find('.test-suffix').text()).toBe('Sort')
    expect(typeof wrapper.vm.focus).toBe('function')
  })
})
