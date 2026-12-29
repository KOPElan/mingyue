import { expect, it } from 'vitest'
import { noteTaskText, type Draft } from './notes'

it('prepares editable Markdown from live lines, excluding attachments', () => {
  const blocks: Draft['blocks'] = [
    { kind: 'text', text: 'Review' },
    { kind: 'text' },
    { kind: 'check', checked: true, text: 'Done' },
    { kind: 'file', file_id: 42 },
    { kind: 'check', checked: false, text: 'Still open' },
  ]
  const task = noteTaskText({ title: 'Release', blocks })
  expect(task).toEqual({ title: 'Release', content: 'Review\n\n- [x] Done\n- [ ] Still open' })
  expect(noteTaskText({ title: '', blocks }).title).toBe('Review')
  task.content = 'New requirement'
  expect(blocks[0]?.text).toBe('Review')
})

it('keeps a long first line intact and limits only the suggested title to 160 code points', () => {
  const text = '🌙'.repeat(170)
  expect(noteTaskText({ title: '', blocks: [{ kind: 'text', text }] })).toEqual({
    title: '🌙'.repeat(160), content: text,
  })
})
