import { defineComponent } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import AppActionMenu from './AppActionMenu.vue'

enableAutoUnmount(afterEach)
afterEach(() => document.body.replaceChildren())

function render() {
  const select = vi.fn(() => document.activeElement)
  const wrapper = mount(AppActionMenu, {
    attachTo: document.body,
    props: { label: 'Actions' },
    slots: {
      trigger: '<button>Open</button>',
      default: defineComponent({
        template: `<button role="menuitem" disabled>Disabled</button>
          <button role="menuitem" @click="select"><span>First</span></button>
          <button role="menuitem">Last</button>`,
        setup: () => ({ select }),
      }),
    },
  })
  const trigger = wrapper.get('button')
  trigger.element.focus()
  return { trigger, select }
}

async function press(key: string) {
  document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }))
  await flushPromises()
}

it('wraps focus over available items and consumes Escape before the parent window', async () => {
  const { trigger } = render()
  await press('ArrowUp')
  expect(document.activeElement?.textContent).toBe('Last')
  await press('ArrowDown')
  expect(document.activeElement?.textContent).toBe('First')
  await press('End')
  expect(document.activeElement?.textContent).toBe('Last')
  await press('Home')
  expect(document.activeElement?.textContent).toBe('First')
  const parentKey = vi.fn()
  window.addEventListener('keydown', parentKey)
  await press('Escape')
  window.removeEventListener('keydown', parentKey)
  expect(parentKey).not.toHaveBeenCalled()
  expect(document.activeElement).toBe(trigger.element)
  expect(document.querySelector('[role=menu]')).toBeNull()
})

it('executes nested targets once and dismisses outside clicks without selecting', async () => {
  const { trigger, select } = render()
  await press('ArrowDown')
  document.querySelector<HTMLElement>('[role=menuitem] span')!.click()
  await flushPromises()
  expect(select).toHaveBeenCalledOnce()
  expect(select).toHaveReturnedWith(trigger.element)
  expect(document.activeElement).toBe(trigger.element)
  expect(document.querySelector('[role=menu]')).toBeNull()
  await trigger.trigger('click')
  expect(document.querySelector('[role=menu]')).toBeTruthy()
  document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
  await flushPromises()
  expect(document.querySelector('[role=menu]')).toBeNull()
  expect(select).toHaveBeenCalledOnce()
})
