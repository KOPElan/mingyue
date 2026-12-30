import { defineStore } from 'pinia'
import { shallowRef, watch } from 'vue'
import type { FileEntry } from '@/api/client'
import { t } from '@/i18n'
import { isRegularServerFile, serverFileLimit } from '@/utils/serverFiles'
import type { AgentTaskPrefill } from '@/utils/agentTasks'
import { useToastStore } from './toast'
import { useSessionStore } from './session'

// Only send server paths after the user confirms the task.
// Generic callers can only seed text and file selections, never a recipient or project.
export const useAgentTask = defineStore('agentTask', () => {
  const session = useSessionStore()
  const toast = useToastStore()
  const sourceDir = shallowRef('')
  const taskOrigin = shallowRef<{ taskId: number; dir: string }>()
  const prefill = shallowRef<AgentTaskPrefill>()
  const notice = shallowRef<{ id: number; message: string; failed: boolean }>()

  function close() {
    prefill.value = undefined
    notice.value = undefined
    sourceDir.value = ''
  }
  watch(() => session.user?.id, () => {
    close()
    taskOrigin.value = undefined
  }, { flush: 'sync' })

  function openAgentTask({ title, content, source, files, references }: AgentTaskPrefill) {
    if (prefill.value) return
    notice.value = undefined
    prefill.value = {
      title, content, source,
      ...(references?.length && { references: references.map(({ path, name, size }) => ({ path, name, size })) }),
      ...(files?.length && { files: files.map(({ source, id, name, media_type, size }) => ({ source, id, name, media_type, size })) }),
    }
  }

  function openFileTask(files: FileEntry[], dir: string) {
    if (prefill.value || !files.length) return
    if (files.length > serverFileLimit) return toast.error(t('agents.serverLimit'))
    if (!files.every(isRegularServerFile)) return toast.error(t('files.agentRegularOnly'))
    notice.value = undefined
    sourceDir.value = dir
    prefill.value = {
      source: t('app.files.title'),
      title: t('agents.fileTaskTitle'),
      content: '',
      references: files.map(({ path, name, size }) => ({ path, name, size })),
    }
  }

  return { prefill, notice, sourceDir, taskOrigin, openAgentTask, openFileTask, close }
})
