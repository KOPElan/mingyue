import { mount } from '@vue/test-utils'
import { expect, it } from 'vitest'
import PathInput from './PathInput.vue'

it('applies path constraints to the native field and preserves model updates', async () => {
  const wrapper = mount(PathInput, {
    props: { modelValue: '', required: true, size: 'sm', inputClass: 'font-mono' },
  })
  const field = wrapper.get('input')
  expect(field.element.checkValidity()).toBe(false)
  expect(field.attributes('data-size')).toBe('sm')
  expect(field.classes()).toContain('font-mono')
  await field.setValue('/srv')
  expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['/srv'])
  await wrapper.setProps({ required: false, size: 'md', inputClass: '', disabled: true })
  expect(field.element.required).toBe(false)
  expect(field.element.disabled).toBe(true)
  expect(field.attributes('data-size')).toBe('md')
  expect(field.classes()).toEqual(['my-input'])
  wrapper.unmount()
})
