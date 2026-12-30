import { Fragment, Schema, Slice, type Node } from 'prosemirror-model'
import { EditorState, Plugin, TextSelection, type Command } from 'prosemirror-state'
import { baseKeymap } from 'prosemirror-commands'
import { history, redo, undo } from 'prosemirror-history'
import { keymap } from 'prosemirror-keymap'
import type { Schemas } from '@/api/client'
import type { FileReference } from '@/utils/serverFiles'

export type Block = Schemas['NoteBlock']
export type NoteFile = Schemas['NoteFile']

// A line has three states: plain (null), unchecked and checked. Never store HTML.
const schema = new Schema({
  nodes: {
    doc: { content: 'block+' },
    paragraph: {
      group: 'block', content: 'text*', marks: '', whitespace: 'pre',
      attrs: { check: { default: null } },
      parseDOM: [{ tag: 'p' }],
      toDOM: () => ['p', 0],
    },
    file: {
      group: 'block', atom: true, attrs: { id: { default: null }, reference: { default: null } },
      toDOM: () => ['div', { contenteditable: 'false' }],
    },
    text: {},
  },
})

const { paragraph, file } = schema.nodes

function line(text = '', check: boolean | null = null) {
  return paragraph.create({ check }, text ? schema.text(text) : null)
}

export function toBlocks(doc: Node): Block[] {
  const blocks: Block[] = []
  doc.forEach(node => {
    if (node.attrs.reference) blocks.push({ kind: 'reference', reference: node.attrs.reference })
    else if (node.type === file) blocks.push({ kind: 'file', file_id: node.attrs.id })
    else if (node.attrs.check === null) blocks.push({ kind: 'text', text: node.textContent })
    else blocks.push({ kind: 'check', text: node.textContent, checked: node.attrs.check })
  })
  return blocks
}

export function isChecklist(state: EditorState) {
  return state.selection.$from.parent.attrs.check != null
}

export const toggleChecklist: Command = (state, dispatch) => {
  const { $from, to } = state.selection
  const check = isChecklist(state) ? null : false
  const tr = state.tr
  state.doc.nodesBetween($from.pos, to, (node, pos) => {
    if (node.type === paragraph && (node.attrs.check == null) !== (check == null)) {
      tr.setNodeMarkup(pos, undefined, { check })
    }
  })
  if (!tr.docChanged) return false
  dispatch?.(tr.scrollIntoView())
  return true
}

const nextCheck: Command = (state, dispatch) => {
  if (!isChecklist(state)) return false
  if (state.selection.empty && !state.selection.$from.parent.content.size) {
    return toggleChecklist(state, dispatch)
  }
  const tr = state.tr.deleteSelection()
  if (!tr.selection.$from.parent.isTextblock) return false
  tr.split(tr.selection.from, 1, [{ type: paragraph, attrs: { check: false } }])
  dispatch?.(tr.scrollIntoView())
  return true
}

export function createEditorState(blocks: Block[]) {
  const content = blocks.map(b => b.kind === 'file' || b.kind === 'reference'
    ? file.create({ id: b.file_id, reference: b.reference })
    : line(b.text, b.kind === 'check' ? !!b.checked : null))
  if (!content.length || content.at(-1)?.type === file) content.push(line())
  return EditorState.create({
    doc: schema.topNodeType.create(null, content),
    plugins: [
      history(),
      keymap({
        'Mod-z': undo, 'Mod-y': redo, 'Mod-Shift-z': redo,
        Enter: nextCheck,
        Backspace: (state, dispatch) => state.selection.empty && !state.selection.$from.parentOffset
          && isChecklist(state) && toggleChecklist(state, dispatch),
      }),
      keymap(baseKeymap),
      // Even after deleting a range ending at the final attachment, allow typing below it.
      new Plugin({
        appendTransaction: (_, __, state) => state.doc.lastChild?.type === file
          ? state.tr.insert(state.doc.content.size, line()) : null,
      }),
    ],
  })
}

export function insertFiles(state: EditorState, pos: number, items: (number | FileReference)[]) {
  const selection = TextSelection.near(state.doc.resolve(pos))
  const tr = state.tr.setSelection(selection)
  const files = Fragment.fromArray(items.map(item => file.create(
    typeof item === 'number' ? { id: item } : { reference: item },
  )))
  const { $from } = selection
  if ($from.parent.attrs.check != null && $from.parent.content.size) {
    // An attachment is a separate block. Never turn one task into two by dropping on its label.
    tr.insert($from.parentOffset ? $from.after() : $from.before(), files)
  } else {
    tr.replaceSelection(new Slice(files, 0, 0))
  }
  if (tr.doc.lastChild?.type === file) tr.insert(tr.doc.content.size, line())
  tr.doc.forEach((node, offset) => {
    if (node === files.lastChild) {
      tr.setSelection(TextSelection.near(tr.doc.resolve(offset + node.nodeSize)))
    }
  })
  return tr.scrollIntoView()
}

// Preserve line breaks, but never accept foreign markup or attachment IDs from the clipboard.
export function pasteText(state: EditorState, text: string) {
  const lines = text.split(/\r\n?|\n/)
  return (lines.length === 1 ? state.tr.insertText(text) :
    state.tr.replaceSelection(new Slice(Fragment.fromArray(lines.map(s => line(s))), 1, 1))).scrollIntoView()
}
