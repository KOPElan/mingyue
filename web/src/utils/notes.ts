import type { AgentTaskPrefill, TaskSourceFile } from './agentTasks'
import type { Schemas } from '@/api/client'
import { t } from '@/i18n'

type Note = Schemas['Note']
export type Draft = Omit<Note, 'blocks' | 'files'> & {
  blocks: Schemas['NoteBlock'][]
  files: Schemas['NoteFile'][]
}
type Summary = Schemas['NoteSummary']

export function saveIssue(status: number) {
  switch (status) {
    case 409: return 'conflict'
    case 413: case 422: return 'limit'
    case 401: return 'sessionExpired'
    case 403: return 'denied'
    default: return status >= 500 ? 'serverError' : 'saveFailed'
  }
}

export function noteName(note: Summary | Draft) {
  const line = 'preview' in note ? note.preview.split('\n')[0] :
    note.blocks.map(b => b.text?.trim() || note.files.find(f => f.id === b.file_id)?.name).find(Boolean)
  return note.title.trim() || line || t('notes.untitled')
}

export function asDraft(note: Note): Draft {
  return { ...note, blocks: note.blocks ?? [], files: note.files ?? [] }
}

// Keep the editable text separate from structured file references.
export function noteTaskText(note: Pick<Draft, 'title' | 'blocks'>) {
  const lines = note.blocks.filter(block => block.kind !== 'file')
  const first = lines.find(block => block.text?.trim())?.text?.trim() ?? ''
  const title = note.title.trim() || Array.from(first).slice(0, 160).join('')
  const content = lines.map(block => {
    const text = block.text ?? ''
    return block.kind === 'check' ? (block.checked ? '- [x] ' : '- [ ] ') + text : text
  }).join('\n')
  return { title, content }
}

// Follow the live block order, excluding removed files held for editor undo.
export function noteTaskSnapshot(note: Pick<Draft, 'title' | 'blocks' | 'files'>): AgentTaskPrefill {
  const files: TaskSourceFile[] = []
  for (const block of note.blocks) {
    if (block.kind !== 'file' || !block.file_id) continue
    const file = note.files.find(f => f.id === block.file_id)
    files.push({ source: 'note', id: block.file_id, name: file?.name ?? t('notes.attach'),
      media_type: file?.media_type ?? '', size: file?.size ?? 0 })
  }
  const { title, content } = noteTaskText(note)
  return {
    title: title || Array.from(files[0]?.name ?? '').slice(0, 160).join(''),
    content, files, source: t('app.notes.title'),
  }
}
