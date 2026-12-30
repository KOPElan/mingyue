import { afterEach, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { t } from '@/i18n'
import DelegateAgentButton from './DelegateAgentButton.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.useRealTimers())

it('labels an icon-only action, showing the same tooltip on hover and keyboard focus', async () => {
  vi.useFakeTimers()
  const wrapper = mount(DelegateAgentButton, { attachTo: document.body })
  const button = wrapper.get('button')
  expect(button.text()).toBe('')
  expect(button.attributes('aria-label')).toBe(t('agents.delegate'))
  expect(button.attributes('aria-haspopup')).toBe('dialog')
  await wrapper.get('span').trigger('mouseenter')
  await vi.advanceTimersByTimeAsync(150)
  const tooltip = () => document.body.querySelector('[role=tooltip]')
  expect(tooltip()?.textContent).toBe(t('agents.delegate'))
  await wrapper.get('span').trigger('mouseleave')
  expect(tooltip()).toBeNull()
  await button.trigger('focusin')
  expect(tooltip()?.textContent).toBe(t('agents.delegate'))
  await button.trigger('focusout')
  expect(tooltip()).toBeNull()
  await button.trigger('click')
  expect(wrapper.emitted('click')).toHaveLength(1)
})
