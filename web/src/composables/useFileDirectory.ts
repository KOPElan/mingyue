import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { actionError, apiClient, type FileEntry } from '@/api/client'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'

export function rawUrl(path: string, download: boolean) {
  const params = new URLSearchParams({ path })
  if (download) params.set('download', '1')
  return `/api/v1/files/raw?${params}`
}

// Each view owns its navigation and requests. Opening the widget must not
// cancel a File Manager navigation or change its current selection.
export function useFileDirectory({ keepPrevious = false } = {}) {
  const session = useSessionStore()
  const currentPath = ref('')
  const parentPath = ref('')
  const entries = shallowRef<FileEntry[]>([])
  const loading = ref(false)
  const errorMsg = ref('')
  let request: AbortController | undefined
  let disposed = false

  function cancel() {
    request?.abort()
    request = undefined
    loading.value = false
  }

  function clear() {
    currentPath.value = ''
    parentPath.value = ''
    entries.value = []
    errorMsg.value = ''
  }

  async function load(path: string) {
    if (disposed) return
    cancel()
    request = new AbortController()
    const { signal } = request
    if (!keepPrevious) clear()
    loading.value = true
    errorMsg.value = ''
    try {
      const { data, error } = await apiClient.GET('/api/v1/files/list', {
        params: { query: { path } }, signal, cache: 'no-store',
      })
      if (signal.aborted) return
      if (error || !data) throw error
      currentPath.value = data.path
      parentPath.value = data.parent
      entries.value = data.entries ?? []
      return { signal, path: data.path, entries: entries.value }
    } catch (error) {
      if (!signal.aborted) errorMsg.value = actionError(error, t('files.readFailed'))
    } finally {
      if (!signal.aborted) loading.value = false
    }
  }

  watch(() => session.user && `${session.user.id}.${session.user.created_at}`, () => {
    cancel()
    clear()
  }, { flush: 'sync' })
  onBeforeUnmount(() => {
    disposed = true
    cancel()
  })

  // Keep the completed signal until the next navigation. A pending confirmation
  // must also be invalidated when the same directory is reloaded.
  return { currentPath, parentPath, entries, loading, errorMsg, load, cancel, get signal() { return request?.signal } }
}
