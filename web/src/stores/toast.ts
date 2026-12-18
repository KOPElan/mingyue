import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ToastItem {
  id: number
  type: 'success' | 'error' | 'info'
  message: string
}

export const useToastStore = defineStore('toast', () => {
  const items = ref<ToastItem[]>([])
  let seq = 1

  function push(type: ToastItem['type'], message: string, durationMs = 3400) {
    const id = seq++
    items.value.push({ id, type, message })
    if (durationMs > 0) {
      setTimeout(() => remove(id), durationMs)
    }
  }

  function remove(id: number) {
    items.value = items.value.filter((t) => t.id !== id)
  }

  return {
    items,
    success: (msg: string) => push('success', msg),
    error: (msg: string) => push('error', msg, 4800),
    info: (msg: string) => push('info', msg),
    remove,
  }
})
