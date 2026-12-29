import { t } from '@/i18n'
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
  expect(editor.attributes('aria-label')).toBeTruthy()
  await w.findAll('button').find(button => button.text().includes(t('agents.insertMention'))).trigger('mousedown')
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

it('allows a pointer selection without moving focus and cancels suggestions on Escape', async () => {
  const w = mount(AgentMentionEditor, {
    attachTo: document.body,
    props: {
      modelValue: '',
      profiles: ['docs', 'review'].map(slug => ({ name: slug, slug, enabled: true, cli_type: 'codex' })),
    },
  })
  const editor = w.get('[role=textbox]')
  expect(editor.attributes('aria-label')).toBeTruthy()
  const mention = w.findAll('button').find(button => button.text().includes(t('agents.insertMention')))
  await mention.trigger('mousedown')
  await editor.trigger('keydown', { key: 'ArrowDown' })
  expect(document.getElementById(editor.attributes('aria-activedescendant')).textContent).toContain('@review')
  await editor.trigger('keydown', { key: 'Escape' })
  expect(document.querySelector('[role=listbox]')).toBeNull()
  await mention.trigger('mousedown')
  const option = document.querySelector('[role=option]')
  const down = new MouseEvent('mousedown', { cancelable: true, bubbles: true })
  option.dispatchEvent(down)
  expect(down.defaultPrevented).toBe(true)
  option.click()
  await w.vm.$nextTick()
  expect(w.emitted('update:modelValue').at(-1)[0]).toContain('@{agent:docs}')
  expect(document.querySelector('[role=listbox]')).toBeNull()
})
