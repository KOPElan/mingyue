import { mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { useKeyboardViewport } from './useKeyboardViewport'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  document.body.replaceChildren()
})

it('tracks keyboard occlusion only while editing and clears offsets on zoom, blur and unmount', () => {
  vi.useFakeTimers()
  const viewport = Object.assign(new EventTarget(), { height: 420, offsetTop: 32, scale: 1 })
  vi.stubGlobal('innerHeight', 800)
  vi.stubGlobal('visualViewport', viewport)
  const wrapper = mount({ template: '<textarea />', setup() { useKeyboardViewport() } }, { attachTo: document.body })
  const root = document.documentElement
  const input = wrapper.get('textarea').element
  const sync = () => vi.advanceTimersByTime(30)
  sync()
  expect(root.dataset.keyboard).toBeUndefined()
  input.focus()
  sync()
  expect(root.style.getPropertyValue('--keyboard-height')).toBe('420px')
  expect(root.style.getPropertyValue('--keyboard-top')).toBe('32px')
  viewport.scale = 2
  viewport.dispatchEvent(new Event('resize'))
  sync()
  expect(root.dataset.keyboard).toBeUndefined()
  viewport.scale = 1
  viewport.offsetTop = 10
  viewport.dispatchEvent(new Event('scroll'))
  sync()
  expect(root.style.getPropertyValue('--keyboard-top')).toBe('10px')
  input.blur()
  sync()
  expect(root.dataset.keyboard).toBeUndefined()
  input.focus()
  sync()
  wrapper.unmount()
  expect(root.style.getPropertyValue('--keyboard-height')).toBe('')
})
