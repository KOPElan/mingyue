import { computed, onBeforeUnmount, ref } from 'vue'
import { apiClient, type FileEntry, type Schemas } from '@/api/client'
import { t } from '@/i18n'
import { isRegularServerFile, serverFileLimit, type ServerFile } from '@/utils/serverFiles'
import type { AgentTaskPrefill } from '@/utils/agentTasks'

type Selection = ServerFile & {
  attachment?: Schemas['AgentAttachment']
  error?: 'agents.importChanged' | 'agents.importFailed'
}

const invalidSize = (file: ServerFile) => file.size <= 0 || file.size > 25 * 1024 * 1024

// Note references are already managed. Server selections only become staged
// attachments when the user explicitly confirms the import.
export function useAgentSources(prefill?: AgentTaskPrefill) {
  const notes = ref([...(prefill?.files ?? [])])
  const server = ref<Selection[]>((prefill?.serverFiles ?? []).map(file => ({ ...file })))
  const pickerOpen = ref(false)
  const pickerDir = ref(parentOf(server.value[0]?.path))
  const remaining = computed(() => serverFileLimit - server.value.length)
  const excluded = computed(() => server.value.map(file => file.path))
  const pending = computed(() => server.value.filter(file => !file.attachment))
  const importable = computed(() => pending.value.filter(file => !invalidSize(file)))
  const progress = ref('')
  const importing = computed(() => !!progress.value)
  let activeImport: AbortController | undefined
  function cancelImport() { activeImport?.abort() }
  onBeforeUnmount(cancelImport)

  function parentOf(path?: string) {
    return path ? path.slice(0, path.lastIndexOf('/')) || '/' : ''
  }

  function addFiles(files: FileEntry[]) {
    pickerOpen.value = false
    if (!files.length || importing.value) return
    pickerDir.value = parentOf(files[0]!.path)
    const seen = new Set(excluded.value)
    for (const file of files) {
      if (seen.has(file.path) || !isRegularServerFile(file) || remaining.value <= 0) continue
      const { path, name, size, mod_time, version } = file
      server.value.push({ path, name, size, mod_time, version })
      seen.add(path)
    }
  }

  async function confirmImport() {
    if (importing.value) return
    const batch = importable.value
    activeImport = new AbortController()
    const { signal } = activeImport
    try {
      for (const [index, file] of batch.entries()) {
        if (signal.aborted) return
        progress.value = t('agents.importProgress', { current: index + 1, count: batch.length })
        file.error = undefined
        try {
          // Preserve the original timestamp string, including sub-millisecond precision.
          const { path, size, mod_time, version } = file
          if (!version) {
            file.error = 'agents.importChanged'
            continue
          }
          const { data, response } = await apiClient.POST('/api/v1/agents/attachments/import', {
            body: { path, size, mod_time, version }, signal,
          })
          if (signal.aborted) return
          if (data?.attachment) file.attachment = data.attachment
          else file.error = response?.status === 409 ? 'agents.importChanged' : 'agents.importFailed'
        } catch {
          if (!signal.aborted) file.error = 'agents.importFailed'
        }
      }
    } finally {
      activeImport = undefined
      progress.value = ''
    }
  }

  const cards = computed(() => [
    ...notes.value.map(file => {
      const url = '/api/v1/notes/files/' + file.id
      return {
        key: 'note-' + file.id, name: file.name, size: file.size, url, directory: '',
        image: /^image\/(png|gif|webp|jpeg)$/.test(file.media_type) ? url + '?preview=1' : '',
        error: '', staged: false, remove: () => { notes.value = notes.value.filter(n => n !== file) },
      }
    }),
    ...server.value.map(file => ({
      key: file.path, name: file.name, size: file.size,
      // A cross-directory selection can contain two indistinguishable basenames.
      directory: server.value.some(other => other !== file && other.name === file.name) ||
        notes.value.some(note => note.name === file.name) ? parentOf(file.path) : '',
      url: file.attachment?.url, image: file.attachment?.is_image ? file.attachment.url : '',
      error: invalidSize(file) ? t('agents.importSize') : file.error ? t(file.error) : '',
      staged: !!file.attachment, remove: () => { server.value = server.value.filter(f => f !== file) },
    })),
  ])

  // Only validated IDs leave the dialog. A source path is never task content.
  function selection() {
    return {
      ids: server.value.flatMap(file => file.attachment ? [file.attachment.id] : []),
      refs: notes.value.map(({ source, id }) => ({ source, id })),
    }
  }

  return {
    cards, pickerOpen, pickerDir, remaining, excluded, pending, progress, importing, importable,
    addFiles, confirmImport, cancelImport, selection,
  }
}
