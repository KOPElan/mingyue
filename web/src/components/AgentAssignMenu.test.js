import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, expect, it } from 'vitest'
import AgentAssignMenu from './AgentAssignMenu.vue'

enableAutoUnmount(afterEach)
afterEach(() => document.body.replaceChildren())

it('opens the last profile by keyboard, dismisses on Escape and assigns by slug', async () => {
  const w = mount(AgentAssignMenu, {
    attachTo: document.body,
    props: {
      open: false, busy: false,
      profiles: ['docs', 'review'].map(slug => ({ name: slug, slug, cli_type: 'codex', model: 'demo' })),
      'onUpdate:open': open => w.setProps({ open }),
    },
  })
  const trigger = w.get('button')
  trigger.element.focus()
  await trigger.trigger('keydown', { key: 'ArrowUp' })
  await flushPromises()
  expect(document.activeElement.textContent).toContain('@review')
  document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
  await flushPromises()
  expect(document.activeElement).toBe(trigger.element)
  expect(w.emitted('assign')).toBeUndefined()
  await trigger.trigger('click')
  await flushPromises()
  document.querySelector('[role=menuitem] span').click()
  await flushPromises()
  expect(w.emitted('assign')).toEqual([['docs']])
  expect(document.querySelector('[role=menu]')).toBeNull()
})
