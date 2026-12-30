import { onAppLaunch } from '@/composables/useAppLaunch'
import { onBeforeUnmount, ref, shallowRef, watch, type Ref } from 'vue'
import { apiClient, type Schemas } from '@/api/client'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useToastStore } from '@/stores/toast'
import { confirmAction } from './useAppDialog'
import { useFloatingNoteStore } from '@/stores/floatingNote'
import { asDraft, noteName, noteReferenceURLs, saveIssue, type Draft } from '@/utils/notes'

type Note = Schemas['Note']
type Summary = Schemas['NoteSummary']
type NoteRequest = Record<string, string> | null

// A modal may close and reopen as a full page before its last HTTP request completes.
const closingSaves = new Map<string, Promise<boolean>>()

function blankNote(): Draft {
  const id = Array.from(crypto.getRandomValues(new Uint8Array(16)), n => n.toString(16).padStart(2, '0')).join('')
  return { id, revision: 0, title: '', blocks: [{ kind: 'text' }], files: [], pinned: false, archived: false, updated_at: 0 }
}

export function useNotes(
  narrow: Ref<boolean>,
  checkInEditor?: (index: number) => void,
  readRecord: () => NoteRequest = () => ({}),
) {
  const floating = useFloatingNoteStore()
  let disconnect: (() => void) | undefined
  const toast = useToastStore()
  const session = useSessionStore()
  const user = session.user
  const sameAccount = () => user?.id === session.user?.id && user?.created_at === session.user?.created_at
  const recoveryKey = 'mingyue.notes.pending.' + user?.id + '.' + user?.created_at
  const query = ref('')
  const archived = ref(false)
  const list = shallowRef<Summary[]>([])
  const current = shallowRef<Draft | null>(null)
  const referenceURLs = shallowRef(new Map<string, string>())
  const loading = ref(false)
  const loadFailed = ref(false)
  const busy = ref(false)
  const opening = ref('')
  const uploading = ref(false)
  const dirty = ref(false)
  const saving = ref(false)
  const issue = ref<ReturnType<typeof saveIssue> | null>(null)
  const editorKey = ref(0)
  let saveTimer: ReturnType<typeof setTimeout>
  let searchTimer: ReturnType<typeof setTimeout>
  let request = 0
  let disposed = false
  let pending: Promise<boolean> | undefined
  let ready = false
  let reading: AbortController | undefined
  let queued: NoteRequest | undefined

  async function fetchList(signal?: AbortSignal) {
    clearTimeout(searchTimer)
    const token = ++request
    loading.value = true
    loadFailed.value = false
    try {
      const { data } = await apiClient.GET('/api/v1/notes', {
        params: { query: { archived: archived.value, q: query.value.trim().slice(0, 256) } },
        signal,
      })
      if (request !== token || signal?.aborted) return
      if (!data) throw new Error()
      list.value = data.notes ?? []
    } catch {
      if (request === token && !signal?.aborted) loadFailed.value = true
    } finally {
      if (request === token) loading.value = false
    }
  }

  watch(query, () => {
    ++request
    clearTimeout(searchTimer)
    searchTimer = setTimeout(fetchList, 200)
  }, { flush: 'sync' })

  function updateList(row: Summary) {
    if (disposed) return
    if (query.value.trim() || loading.value || loadFailed.value) {
      void fetchList()
      return
    }
    const rest = list.value.filter(n => n.id !== row.id)
    if (row.archived === archived.value) rest.push(row)
    list.value = rest.sort((a, b) => Number(b.pinned) - Number(a.pinned) || b.updated_at - a.updated_at)
  }

  // Only retain an unsynced draft in this tab on interruption or failure, never the full notebook.
  function remember() {
    try {
      if (dirty.value && current.value) sessionStorage.setItem(recoveryKey, JSON.stringify(current.value))
      else sessionStorage.removeItem(recoveryKey)
    } catch { /* Saving to the server still works with browser storage disabled. */ }
  }

  function setCurrent(note: Note | null, recovered = false) {
    current.value = note && asDraft(note)
    referenceURLs.value = noteReferenceURLs(recovered ? null : current.value)
    editorKey.value++
    dirty.value = false
    issue.value = null
  }

  function edit(patch: Partial<Pick<Draft, 'title' | 'blocks' | 'files' | 'pinned' | 'archived'>>) {
    if (!current.value) return
    const draft = current.value = { ...current.value, ...patch }
    dirty.value = !!(draft.revision || saving.value || draft.title.trim() || draft.files.length
      || draft.blocks.some(b => b.kind === 'reference' || b.text?.trim()))
    clearTimeout(saveTimer)
    if (issue.value === 'conflict') return
    if (dirty.value) saveTimer = setTimeout(flush, 450)
    else {
      issue.value = null
      remember()
    }
  }

  // Serialize writes. A reply updates the revision, never the text typed while the request was in flight.
  async function drain() {
    while (dirty.value && current.value) {
      if (!sameAccount()) return false
      const snapshot = current.value
      const { id, revision, title, blocks, pinned, archived } = snapshot
      const { data, response } = await apiClient.PUT('/api/v1/notes/{id}', {
        params: { path: { id } }, body: { revision, title, blocks, pinned, archived },
      })
      if (!sameAccount()) return false
      if (!data) {
        issue.value = saveIssue(response.status)
        return false
      }
      issue.value = null
      dirty.value = current.value !== snapshot
      current.value = { ...current.value, revision: data.revision, updated_at: data.updated_at }
      const saved = { ...snapshot, revision: data.revision, updated_at: data.updated_at }
      referenceURLs.value = noteReferenceURLs(saved)
      floating.receive(saved)
      updateList(data)
    }
    return true
  }

  function flush(): Promise<boolean> {
    clearTimeout(saveTimer)
    if (pending) return pending
    if (issue.value === 'conflict') return Promise.resolve(false)
    if (!dirty.value) return Promise.resolve(true)
    saving.value = true
    pending = drain().catch(() => {
      issue.value = 'saveFailed'
      return false
    }).finally(() => {
      saving.value = false
      pending = undefined
      remember()
    })
    return pending
  }

  // A newer link may replace a read, never a write or an upload. flush() is shared
  // across successive requests and only the last reader may unlock the editor.
  async function navigate(action: (signal?: AbortSignal) => void | Promise<void>, readOnly = false) {
    if (uploading.value || (busy.value && !(readOnly && reading))) return
    reading?.abort()
    reading = readOnly ? new AbortController() : undefined
    const signal = reading?.signal
    busy.value = true
    try {
      if (await flush() && !disposed && !signal?.aborted) await action(signal)
    } catch {
      if (!disposed && !signal?.aborted) toast.error(t('notes.loadFailed'))
    } finally {
      if (!signal?.aborted) {
        reading = undefined
        opening.value = ''
        busy.value = false
      }
    }
  }

  async function load(id?: string, signal?: AbortSignal, direct = false) {
    if (disposed || signal?.aborted) return
    if (!id) return setCurrent(null)
    // Lock only the target sticky while transitioning to the editor. A new
    // toggle between waiting for its writer and loading it would race the GET.
    opening.value = id
    await floating.waitForWrite(id)
    if (disposed || signal?.aborted || !sameAccount()) return
    const result = await apiClient.GET('/api/v1/notes/{id}', { params: { path: { id } }, signal }).catch(() => undefined)
    if (disposed || signal?.aborted || !sameAccount()) return
    // A late editor event (e.g. finishing IME composition) can arrive after the initial flush.
    if (dirty.value || uploading.value) {
      if (direct) queued = { note: id }
      return
    }
    const data = result?.data
    if (data?.id === id) {
      if (direct) {
        archived.value = data.archived
        query.value = ''
        list.value = []
        void fetchList()
      }
      setCurrent(data)
      floating.receive(asDraft(data))
    } else {
      const status = result?.response?.status
      const missing = status === 404 || status === 403
      if (missing) {
        floating.close(id)
        if (current.value?.id === id) setCurrent(null)
      }
      if (direct || missing) void fetchList()
      toast.error(t(missing ? 'notes.unavailable' : 'notes.loadFailed'))
    }
  }

  async function first(signal?: AbortSignal) {
    if (!narrow.value && !loadFailed.value) await load(list.value[0]?.id, signal)
  }

  function open(id?: string) {
    if (id && current.value?.id === id) return
    return navigate(signal => load(id, signal), true)
  }

  function showFloating() {
    const id = current.value?.id
    if (!id) return
    function show() {
      if (!sameAccount() || !current.value || current.value.id !== id) return
      const instance = floating.show(current.value)
      if (instance && !instance.above) toast.info(t('notes.onDesktop'))
    }
    if (floating.has(id)) return show()
    return navigate(show)
  }

  function startBlank(refreshList = false) {
    if (refreshList || archived.value || query.value) {
      archived.value = false
      query.value = ''
      list.value = []
      void fetchList()
    }
    if (current.value?.revision !== 0) setCurrent(blankNote())
  }

  function create() {
    return navigate(() => startBlank())
  }

  function requestRecord(target: NoteRequest) {
    if (disposed || (target && !target.note && !target.new)) return
    if (!ready || uploading.value || (busy.value && !reading)) {
      queued = target
      return
    }
    queued = undefined
    return navigate(signal => {
      if (!target) {
        toast.error(t('notes.unavailable'))
        void fetchList()
      } else if (target.new) {
        startBlank(true)
      } else {
        return load(target.note, signal, true)
      }
    }, true)
  }

  watch([busy, uploading], () => {
    if (ready && !busy.value && !uploading.value && queued !== undefined) void requestRecord(queued)
  })

  function changeTab(value: boolean) {
    if (archived.value === value) return
    return navigate(async () => {
      setCurrent(null)
      archived.value = value
      list.value = []
      await fetchList()
      await first()
    })
  }

  function refresh() {
    return navigate(async signal => {
      await fetchList(signal)
      if (loadFailed.value || signal?.aborted) return
      if (current.value?.revision) await load(current.value.id, signal)
      else if (!current.value) await first(signal)
    }, true)
  }

  function toggleFlag(flag: 'pinned' | 'archived') {
    return navigate(async () => {
      if (!current.value?.revision) return
      edit({ [flag]: !current.value[flag] })
      if (await flush() && flag === 'archived') {
        setCurrent(null)
        await fetchList()
        await first()
      }
    })
  }

  async function remove() {
    const note = current.value
    if (!note || !await confirmAction(t('notes.confirmDelete', { name: noteName(note).slice(0, 64) }))) return
    await navigate(async () => {
      if (note.id !== current.value?.id) return
      if (current.value.revision) {
        const { response } = await apiClient.DELETE('/api/v1/notes/{id}', {
          params: { path: { id: note.id }, query: { revision: current.value.revision } },
        })
        if (response.status === 409) issue.value = 'conflict'
        if (!response.ok) return void toast.error(t('notes.deleteFailed'))
        if (sameAccount()) floating.close(note.id)
      }
      setCurrent(null)
      await fetchList()
      await first()
    })
  }

  async function reload() {
    if (busy.value || !current.value || !await confirmAction(t('notes.discard'))) return
    const id = current.value.id
    setCurrent(null)
    remember()
    await navigate(async () => {
      await fetchList()
      if (list.value.some(n => n.id === id)) await load(id)
      else await first()
    })
  }

  function leaving(event: BeforeUnloadEvent) {
    if (!dirty.value && !uploading.value) return
    remember()
    event.preventDefault()
    event.returnValue = true
  }
  function background() {
    if (document.hidden && dirty.value) {
      remember()
      void flush()
    }
  }
  onAppLaunch(async () => {
    document.addEventListener('visibilitychange', background)
    window.addEventListener('beforeunload', leaving)
    const previous = closingSaves.get(recoveryKey)
    if (previous) {
      busy.value = true
      await previous
      busy.value = false
      if (disposed) return
    }
    if (!sameAccount()) return
    disconnect = floating.connect({
      current: () => current.value,
      opening: () => opening.value,
      locked: () => busy.value || !!issue.value || uploading.value,
      toggle(index) {
        checkInEditor?.(index)
        void flush()
      },
      updateList,
    })
    ready = true
    const target = queued !== undefined ? queued : readRecord()
    queued = undefined
    try {
      const saved = sessionStorage.getItem(recoveryKey)
      if (saved) {
        const note: Draft = JSON.parse(saved)
        archived.value = note.archived
        setCurrent(note, true)
        dirty.value = true
        toast.info(t('notes.recovered'))
        void fetchList()
        // Never replace a recovered draft with a fresh blank from a reloaded ?new=1.
        if (!target?.note || target.note === note.id) return void flush()
      }
    } catch { /* No usable draft. */ }
    if (!target || target.new || target.note) await requestRecord(target)
    else await refresh()
  })
  onBeforeUnmount(() => {
    disposed = true
    reading?.abort()
    clearTimeout(searchTimer)
    document.removeEventListener('visibilitychange', background)
    window.removeEventListener('beforeunload', leaving)
    clearTimeout(saveTimer)
    if (dirty.value) {
      // Keep the widget on the current draft and lock its toggles until the last write returns.
      busy.value = true
      remember()
      const lastSave = flush()
      closingSaves.set(recoveryKey, lastSave)
      void lastSave.finally(() => {
        disconnect?.()
        if (closingSaves.get(recoveryKey) === lastSave) closingSaves.delete(recoveryKey)
      })
    } else disconnect?.()
  })

  return {
    query, archived, list, current, referenceURLs, editorKey, loading, loadFailed, busy, uploading, saving, dirty,
    issue, flush, open, create, edit, showFloating, changeTab, refresh, toggleFlag, remove, reload, requestRecord,
  }
}
