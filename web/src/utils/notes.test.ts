import { expect, it } from 'vitest'
import { noteName, noteTaskText, noteTaskSnapshot, type Draft } from './notes'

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

it('delegates file-only notes in block order and leaves removed files out', () => {
  const files = [1, 2, 3].map(id => ({ id, name: 'shot-' + id, size: 30, media_type: 'image/png' }))
  const task = noteTaskSnapshot({ title: '', blocks: [{ kind: 'file', file_id: 2 }, { kind: 'file', file_id: 1 }], files })
  expect(task.title).toBe('shot-2')
  expect(task.files?.map(f => [f.source, f.id])).toEqual([['note', 2], ['note', 1]])
  expect(task.content).toBe('')
  files[1]!.name = 'later'
  expect(task.files?.[0]?.name).toBe('shot-2')
})

it('delegates live references separately without leaking paths into the task text or title', () => {
  const ref = { path: '/private/plan.md', name: 'plan.md', size: 20 }
  const note: Draft = {
    id: 'a', title: '', revision: 1, pinned: false, archived: false, updated_at: 0,
    blocks: [{ kind: 'reference', reference: ref }, { kind: 'file', file_id: 8 }],
    files: [{ id: 8, name: 'img.png', media_type: 'image/png', size: 16 }],
  }
  expect(noteName(note)).toBe('plan.md')
  const task = noteTaskSnapshot(note)
  expect(task.title).toBe('plan.md')
  expect(task.content).toBe('')
  expect(task.references).toEqual([ref])
  expect(task.files).toMatchObject([{ source: 'note', id: 8 }])
  ref.path = '/other/path'
  expect(task.references?.[0]?.path).toBe('/private/plan.md')
})
