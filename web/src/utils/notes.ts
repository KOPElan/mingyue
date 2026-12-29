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
