import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { defineComponent, nextTick, ref } from 'vue'
import AppImagePreview from './AppImagePreview.vue'

enableAutoUnmount(afterEach)
afterEach(() => document.body.replaceChildren())

it('scopes navigation keys and the original link to the active preview', async () => {
  const step = vi.fn()
  const page = mount(defineComponent({
    components: { AppImagePreview },
    setup: () => ({ visible: ref(false), step }),
    template: `<button @click="visible = true">View</button>
      <AppImagePreview v-if="visible" src="/screenshot.png" :index="1" :count="3"
        show-original @step="step" @close="visible = false" />`,
  }), { attachTo: document.body })
  const trigger = page.get('button')
  trigger.element.focus()
  await trigger.trigger('click')
  const dialog = document.querySelector<HTMLElement>('[role=dialog]')!
  expect(dialog.textContent).toContain('2 / 3')
  expect(dialog.querySelector('a')?.getAttribute('href')).toBe('/screenshot.png')
  await trigger.trigger('keydown', { key: 'ArrowLeft' })
  expect(step).not.toHaveBeenCalled()
  for (const key of ['ArrowLeft', 'ArrowRight', 'Escape']) {
    dialog.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
  }
  await nextTick()
  expect(dialog.isConnected).toBe(false)
  expect(document.activeElement).toBe(trigger.element)
  document.body.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowLeft', bubbles: true }))
  expect(step.mock.calls).toEqual([[-1], [1]])
})
