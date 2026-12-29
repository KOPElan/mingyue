import { defineStore } from 'pinia'
import { shallowRef, watch } from 'vue'
import type { AgentTaskPrefill } from '@/utils/agentTasks'
import { useSessionStore } from './session'

// Keep the editable snapshot in memory. Never accept a path, recipient or project from the source app.
export const useAgentTask = defineStore('agentTask', () => {
  const session = useSessionStore()
  const prefill = shallowRef<AgentTaskPrefill>()
  const notice = shallowRef<{ id: number; message: string; failed: boolean }>()

  function close() {
    prefill.value = undefined
    notice.value = undefined
  }
  watch(() => session.user?.id, close, { flush: 'sync' })

  function openAgentTask({ title, content, source, files }: AgentTaskPrefill) {
    if (prefill.value) return
    notice.value = undefined
    prefill.value = {
      title, content, source,
      ...(files?.length && { files: files.map(({ source, id, name, media_type, size }) => ({ source, id, name, media_type, size })) }),
    }
  }

  return { prefill, notice, openAgentTask, close }
})
