import { describe, expect, it } from 'vitest'
import { TextSelection } from 'prosemirror-state'
import { undo } from 'prosemirror-history'
import { createEditorState, insertFiles, pasteText, toBlocks, toggleChecklist, type Block } from './editor'

describe('notes editor', () => {
  it('round-trips lines, check states and file positions without parsing HTML', () => {
    const blocks: Block[] = [
      { kind: 'text', text: '<b>明月</b>  ' },
      { kind: 'check', text: '交接', checked: true },
      { kind: 'file', file_id: 9 },
      { kind: 'check', text: '', checked: false },
    ]
    expect(toBlocks(createEditorState(blocks).doc)).toEqual(blocks)
  })

  it('toggles empty lines and a multiline selection without losing text', () => {
    let state = createEditorState([])
    toggleChecklist(state, tr => { state = state.apply(tr) })
    expect(toBlocks(state.doc)).toEqual([{ kind: 'check', text: '', checked: false }])
    toggleChecklist(state, tr => { state = state.apply(tr) })
    state = state.apply(pasteText(state, '准备\r\n出发'))
    state = state.apply(state.tr.setSelection(TextSelection.create(state.doc, 1, state.doc.content.size - 1)))
    toggleChecklist(state, tr => { state = state.apply(tr) })
    expect(toBlocks(state.doc)).toEqual([
      { kind: 'check', text: '准备', checked: false },
      { kind: 'check', text: '出发', checked: false },
    ])
  })

  it('does not split a checklist item into two when a file lands on its label', () => {
    const task: Block = { kind: 'check', text: '整理更新日志', checked: true }
    const state = createEditorState([task])
    const inserted = state.apply(insertFiles(state, 2, [8]))
    expect(toBlocks(inserted.doc)).toEqual([task, { kind: 'file', file_id: 8 }, { kind: 'text', text: '' }])
  })

  it('inserts files at the cursor, preserves both sides and supports undo', () => {
    let state = createEditorState([{ kind: 'text', text: 'AB' }])
    state = state.apply(insertFiles(state, 2, [4, 6]))
    expect(toBlocks(state.doc)).toEqual([
      { kind: 'text', text: 'A' }, { kind: 'file', file_id: 4 },
      { kind: 'file', file_id: 6 }, { kind: 'text', text: 'B' },
    ])
    expect(state.selection.$from.parent.textContent).toBe('B')
    undo(state, tr => { state = state.apply(tr) })
    expect(toBlocks(state.doc)).toEqual([{ kind: 'text', text: 'AB' }])
  })

  it('round-trips live references independently of uploaded files and restores the exact checklist on undo', () => {
    const task: Block = { kind: 'check', text: 'Ship', checked: false }
    const ref = { path: '/home/plan', name: 'plan', size: 10 }
    let state = createEditorState([task])
    state = state.apply(insertFiles(state, 2, [7, ref]))
    const blocks: Block[] = [task, { kind: 'file', file_id: 7 }, { kind: 'reference', reference: ref }, { kind: 'text', text: '' }]
    expect(toBlocks(state.doc)).toEqual(blocks)
    expect(toBlocks(createEditorState(blocks).doc)).toEqual(blocks)
    undo(state, tr => { state = state.apply(tr) })
    expect(toBlocks(state.doc)).toEqual([task])
  })
})
