import { computed, ref, shallowRef, watch } from 'vue'
import { defineStore } from 'pinia'
import { apiClient, type Schemas } from '@/api/client'
import { asDraft, saveIssue, type Draft } from '@/utils/notes'
import { useSessionStore } from './session'

type Position = { x: number; y: number }
interface Editor {
  current: () => Draft | null
  locked: () => boolean
  toggle: (index: number) => void
  open: (id: string) => void
  updateList: (row: Schemas['NoteSummary']) => void
}

export const useFloatingNoteStore = defineStore('floatingNote', () => {
  const session = useSessionStore()
  const key = computed(() => session.user && 'mingyue.sticky.' + session.user.id + '.' + session.user.created_at)
  const id = ref('')
  const position = ref<Position | null>(null)
  const collapsed = ref(false)
  const above = ref(false)
  const saved = shallowRef<Draft | null>(null)
  const editor = shallowRef<Editor | null>(null)
  const live = computed(() => editor.value?.current()?.id === id.value ? editor.value : null)
  const note = computed(() => live.value?.current() ?? saved.value)
  const issue = ref<ReturnType<typeof saveIssue> | 'loadFailed' | 'changed' | null>(null)
  const loading = ref(false)
  const writing = ref(false)
  const locked = computed(() => writing.value || loading.value || !!live.value?.locked())
  let request = 0
  let wanted = ''
  let pending: Promise<void> | undefined

  function reset() {
    ++request
    wanted = ''
    id.value = ''
    saved.value = null
    issue.value = null
    loading.value = false
    collapsed.value = false
    position.value = null
  }

  // Only presentation preferences and an opaque ID are stored on the device.
  function remember() {
    if (!key.value) return
    try {
      if (id.value) localStorage.setItem(key.value, JSON.stringify({
        id: id.value, position: position.value, collapsed: collapsed.value,
      }))
      else localStorage.removeItem(key.value)
    } catch { /* Private browsing can disable local storage. */ }
  }

  function close() {
    reset()
    remember()
  }

  function show(draft: Draft) {
    if (draft.archived || !draft.revision) return
    const previous = position.value
    reset()
    position.value = previous
    id.value = draft.id
    saved.value = draft
    remember()
  }

  function move(point: Position) {
    position.value = point
    remember()
  }

  function fold() {
    collapsed.value = !collapsed.value
    remember()
  }

  function toggleLayer() {
    above.value = !above.value
    if (!key.value) return
    try {
      localStorage.setItem(key.value + '.layer', above.value ? 'pinned' : 'desktop')
    } catch { /* The layer still changes for this session. */ }
  }

  function receive(draft: Draft) {
    if (draft.id !== id.value || draft.revision < (saved.value?.revision ?? 0)) return
    if (draft.archived) return close()
    saved.value = draft
    issue.value = null
  }

  async function refresh() {
    if (!id.value || live.value || writing.value) return
    const token = ++request
    loading.value = true
    try {
      const { data, response } = await apiClient.GET('/api/v1/notes/{id}', { params: { path: { id: id.value } } })
      if (token !== request || live.value) return
      if (data) receive(asDraft(data))
      else if (response.status === 404) close()
      else {
        if (response.status === 401 || response.status === 403) saved.value = null
        issue.value = 'loadFailed'
      }
    } catch {
      if (token === request) issue.value = 'loadFailed'
    } finally {
      if (token === request) loading.value = false
    }
  }

  watch(key, account => {
    reset()
    editor.value = null
    above.value = false
    if (!account) return
    try {
      above.value = localStorage.getItem(account + '.layer') === 'pinned'
      const raw = localStorage.getItem(account)
      if (!raw) return
      const prefs = JSON.parse(raw)
      if (!/^[a-f0-9]{32}$/.test(prefs.id)) return
      id.value = prefs.id
      collapsed.value = prefs.collapsed === true
      const point = prefs.position
      if (Number.isFinite(point?.x) && Number.isFinite(point?.y)) position.value = point
      void refresh()
    } catch { /* Ignore invalid or unavailable preferences. */ }
  }, { immediate: true, flush: 'sync' })

  function connect(actions: Editor) {
    editor.value = actions
    return () => { if (editor.value === actions) editor.value = null }
  }

  function requestOpen() {
    if (editor.value) editor.value.open(id.value)
    else wanted = id.value
  }

  function takeRequest() {
    const target = wanted
    wanted = ''
    return target
  }

  async function saveToggle(draft: Draft, index: number) {
    const { id: target, revision, title, archived, pinned } = draft
    const blocks = draft.blocks.map((b, i) => i === index ? { ...b, checked: !b.checked } : b)
    const token = ++request
    writing.value = true
    issue.value = null
    try {
      const { data, response } = await apiClient.PUT('/api/v1/notes/{id}', {
        params: { path: { id: target } }, body: { revision, title, blocks, pinned, archived },
      })
      if (token !== request) return
      if (data) {
        receive({ ...draft, blocks, revision: data.revision, updated_at: data.updated_at })
        editor.value?.updateList(data)
      } else {
        issue.value = saveIssue(response.status)
      }
    } catch {
      if (token === request) issue.value = 'saveFailed'
    } finally {
      writing.value = false
    }
    if (token === request && issue.value === 'conflict') {
      await refresh()
      if (id.value === target && !issue.value) issue.value = 'changed'
    }
  }

  function toggle(index: number) {
    if (locked.value || note.value?.blocks[index]?.kind !== 'check') return
    // The live editor owns its transaction history and save queue. Do not start a second writer.
    if (live.value) return live.value.toggle(index)
    if (saved.value) pending = saveToggle(saved.value, index)
    return pending
  }

  function waitForWrite(target: string) {
    return id.value === target && writing.value ? pending : undefined
  }

  return {
    id, position, collapsed, above, note, issue, loading, locked,
    show, close, move, fold, toggleLayer, receive, refresh, connect, requestOpen, takeRequest, toggle, waitForWrite,
  }
})
