import { defineStore } from 'pinia'
import { shallowRef, watch } from 'vue'
import type { AgentTaskPrefill } from '@/utils/agentTasks'
import { useSessionStore } from './session'

// Apps may supply editable text only. Never persist the snapshot or put it in a URL.
export const useAgentTask = defineStore('agentTask', () => {
  const session = useSessionStore()
  const prefill = shallowRef<AgentTaskPrefill>()
  const notice = shallowRef<{ id: number; message: string; failed: boolean }>()

  function close() {
    prefill.value = undefined
    notice.value = undefined
  }
  watch(() => session.user?.id, close, { flush: 'sync' })

  function openAgentTask({ title, content, source }: AgentTaskPrefill) {
    if (prefill.value) return
    notice.value = undefined
    prefill.value = { title, content, source }
  }

  return { prefill, notice, openAgentTask, close }
})
