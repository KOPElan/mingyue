import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, expect, it } from 'vitest'
import AppImagePreview from './AppImagePreview.vue'

enableAutoUnmount(afterEach)
afterEach(() => document.body.replaceChildren())

it('scopes navigation keys and the original link to the active preview', () => {
  const w = mount(AppImagePreview, {
    attachTo: document.body,
    props: { src: '/screenshot.png', index: 1, count: 3, showOriginal: true },
  })
  const dialog = document.querySelector<HTMLElement>('[role=dialog]')!
  expect(dialog.textContent).toContain('2 / 3')
  expect(dialog.querySelector('a')?.getAttribute('href')).toBe('/screenshot.png')
  for (const key of ['ArrowLeft', 'ArrowRight', 'Escape']) {
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
  }
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }))
  expect(w.emitted('step')).toEqual([[-1], [1]])
  expect(w.emitted('close')).toHaveLength(1)
})
