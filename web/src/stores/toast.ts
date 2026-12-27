import { defineStore } from 'pinia'
import { computed } from 'vue'
import { useToast as useMyToast } from '@mingyue-ui/vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'info'
  message: string
}

export const useToastStore = defineStore('toast', () => {
  const core = useMyToast()

  const items = computed<ToastItem[]>(() =>
    core.items.map((item) => ({
      id: item.id,
      type:
        item.tone === 'success'
          ? 'success'
          : item.tone === 'danger'
            ? 'error'
            : 'info',
      message: item.message,
    })),
  )

  return {
    items,
    success: (msg: string, durationMs = 3400) => core.success(msg, durationMs),
    error: (msg: string, durationMs = 4800) => core.error(msg, durationMs),
    info: (msg: string, durationMs = 3400) => core.info(msg, durationMs),
    remove: (id: number) => core.remove(id),
  }
})
