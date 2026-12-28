import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, expect, it } from 'vitest'
import AgentMentionEditor from './AgentMentionEditor.vue'

enableAutoUnmount(afterEach)
afterEach(() => document.body.replaceChildren())

it('keeps the caret and ignores composition Enter while choosing a mention', async () => {
  const w = mount(AgentMentionEditor, {
    attachTo: document.body,
    props: {
      modelValue: '',
      profiles: [{ name: 'Review', slug: 'review', enabled: true, cli_type: 'codex' }],
    },
  })
  const editor = w.get('[role=textbox]')
  await w.findAll('button').find(button => button.text().includes('提及')).trigger('mousedown')
  const list = document.getElementById(editor.attributes('aria-controls'))
  expect(list.getAttribute('role')).toBe('listbox')
  expect(list.querySelector('[aria-selected=true]').id).toBe(editor.attributes('aria-activedescendant'))
  await editor.trigger('compositionstart')
  await editor.trigger('keydown', { key: 'Enter', ctrlKey: true })
  expect(w.emitted('submit')).toBeUndefined()
  expect(list.isConnected).toBe(true)
  await editor.trigger('compositionend')
  await editor.trigger('keydown', { key: 'Enter' })
  expect(list.isConnected).toBe(false)
  expect(w.emitted('update:modelValue').at(-1)[0]).toContain('@{agent:review}')
})
