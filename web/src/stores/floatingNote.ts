import { computed, shallowReactive, shallowRef, watch } from 'vue'
import { defineStore } from 'pinia'
import { apiClient, type Schemas } from '@/api/client'
import { asDraft, noteReferenceURLs, saveIssue, type Draft } from '@/utils/notes'
import { useWidgetStore } from './widgets'

interface Editor {
  current: () => Draft | null
  opening: () => string
  locked: () => boolean
  toggle: (index: number) => void
  updateList: (row: Schemas['NoteSummary']) => void
}

interface Sticky {
  saved: Draft | null
  issue: ReturnType<typeof saveIssue> | 'loadFailed' | 'changed' | null
  read?: AbortController
  pending?: Promise<void>
}

export const useFloatingNoteStore = defineStore('floatingNote', () => {
  const widgets = useWidgetStore()
  const editor = shallowRef<Editor | null>(null)
  const editingID = computed(() => editor.value?.current()?.id)
  const entries = shallowReactive(new Map<string, Sticky>())
  let adding: Draft | undefined

  function live(id: string) {
    return editingID.value === id ? editor.value : null
  }

  function locked(id: string, state: Sticky) {
    return !!(state.read || state.pending || live(id)?.locked() || editor.value?.opening?.() === id)
  }

  function get(id: string) {
    const state = entries.get(id)
    if (!state) return
    return {
      note: live(id)?.current() ?? state.saved,
      referenceURLs: noteReferenceURLs(state.saved),
      issue: state.issue,
      loading: !!state.read,
      locked: locked(id, state),
    } as const
  }

  function show(draft: Draft) {
    if (draft.archived || !draft.revision) return
    // Only seed new instances. Showing an existing note must not promote an
    // unsaved editor revision to the saved attachment/reference mapping.
    adding = draft
    try {
      widgets.add('note', draft.id)
      return widgets.get('note', draft.id)
    } finally {
      adding = undefined
    }
  }

  function close(id: string) {
    if (entries.has(id)) widgets.close('note', id)
  }

  function receive(draft: Draft) {
    const state = entries.get(draft.id)
    if (!state || draft.revision < (state.saved?.revision ?? 0)) return
    if (draft.archived) return close(draft.id)
    state.read?.abort()
    state.read = undefined
    state.saved = draft
    state.issue = null
  }

  async function refresh(id: string, conflict = false) {
    const state = entries.get(id)
    if (!state || live(id) || (state.pending && !conflict)) return
    state.read?.abort()
    const reader = state.read = new AbortController()
    const { signal } = reader
    try {
      const { data, response } = await apiClient.GET('/api/v1/notes/{id}', {
        params: { path: { id } }, signal, cache: 'no-store',
      })
      if (signal.aborted || live(id)) return
      if (data?.id === id) receive(asDraft(data))
      else if (response?.status === 404) close(id)
      else {
        if (response?.status === 401 || response?.status === 403) state.saved = null
        state.issue = 'loadFailed'
      }
    } catch {
      if (!signal.aborted) state.issue = 'loadFailed'
    } finally {
      if (state.read === reader) state.read = undefined
    }
  }

  // The widget store owns presentation and persistence. Keep only the data
  // of currently open notes, and never reuse a previous account's requests.
  watch([() => widgets.account, () => widgets.items.filter(w => w.kind === 'note').map(w => w.target)],
    ([owner, ids], [previous]) => {
      if (owner !== previous) editor.value = null
      const open = new Set(ids)
      for (const [id, state] of entries) {
        if (owner !== previous || !open.has(id)) {
          state.read?.abort()
          entries.delete(id)
        }
      }
      if (!owner) return
      for (const id of open) {
        if (entries.has(id)) continue
        const saved = adding?.id === id ? adding : null
        entries.set(id, shallowReactive<Sticky>({ saved, issue: null }))
        if (!saved) void refresh(id)
      }
    }, { immediate: true, flush: 'sync' })

  function connect(actions: Editor) {
    editor.value = actions
    return () => { if (editor.value === actions) editor.value = null }
  }

  async function saveToggle(state: Sticky, draft: Draft, index: number) {
    const { id, revision, title, archived, pinned } = draft
    const blocks = draft.blocks.map((b, i) => i === index ? { ...b, checked: !b.checked } : b)
    state.issue = null
    try {
      const { data, response } = await apiClient.PUT('/api/v1/notes/{id}', {
        params: { path: { id } }, body: { revision, title, blocks, pinned, archived },
      })
      if (entries.get(id) !== state) return
      if (data?.id === id) {
        receive({ ...draft, blocks, revision: data.revision, updated_at: data.updated_at })
        editor.value?.updateList(data)
      } else {
        state.issue = saveIssue(response.status)
      }
    } catch {
      state.issue = 'saveFailed'
    }
    if (entries.get(id) === state && state.issue === 'conflict') {
      await refresh(id, true)
      if (!state.issue) state.issue = 'changed'
    }
  }

  function toggle(id: string, index: number) {
    const state = entries.get(id)
    if (!state || locked(id, state)) return
    const active = live(id)
    const note = active?.current() ?? state.saved
    if (note?.blocks[index]?.kind !== 'check') return
    // Only this note's editor owns its transaction history and save queue.
    if (active) return active.toggle(index)
    state.pending = saveToggle(state, note, index).finally(() => { state.pending = undefined })
    return state.pending
  }

  function waitForWrite(id: string) {
    return entries.get(id)?.pending
  }

  return { get, has: (id: string) => entries.has(id), show, close, receive, refresh, connect, toggle, waitForWrite }
})
