import { computed, onScopeDispose, watch, type Ref } from 'vue'
import { useSessionStore } from '@/stores/session'

interface CardSource<T> {
  intervalMs: number
  freshMs: number
  read: (signal: AbortSignal) => Promise<T | undefined>
  key?: () => string
  cacheable?: (value: T) => boolean
  onError?: (previous: T) => T
}

export function usePortalCardAccount() {
  const session = useSessionStore()
  return computed(() => session.authenticated && session.user
    ? session.user.id + '.' + session.user.created_at
    : '')
}

// Create once per data source in its owning Pinia store. Cards share both the
// in-flight request and the next refresh, including one-off store refreshes.
export function usePortalCardSource<T>(data: Ref<T>, source: CardSource<T>) {
  const account = usePortalCardAccount()
  const identity = computed(() => {
    const key = source.key?.() ?? 'default'
    return account.value && key ? account.value + ':' + key : ''
  })
  const initial = data.value
  let subscribers = 0
  let updatedAt = -Infinity
  let timer: ReturnType<typeof setTimeout> | undefined
  let pending: { controller: AbortController; done: Promise<void> } | undefined

  function pause() {
    clearTimeout(timer)
    timer = undefined
  }

  function cancel() {
    pause()
    pending?.controller.abort()
    pending = undefined
  }

  function schedule(delay = source.intervalMs) {
    pause()
    if (subscribers && identity.value && !document.hidden) {
      timer = setTimeout(() => void refresh(true), delay)
    }
  }

  async function refresh(force = false) {
    if (!identity.value) return
    if (pending) return pending.done
    const age = Date.now() - updatedAt
    if (!force && age < source.freshMs) {
      if (timer === undefined) schedule(source.intervalMs - age)
      return
    }
    pause()
    const controller = new AbortController()
    const { signal } = controller
    const done = source.read(signal).catch(() => undefined).then(result => {
      if (signal.aborted) return
      if (result === undefined) {
        if (source.onError) data.value = source.onError(data.value)
        return
      }
      data.value = result
      updatedAt = source.cacheable?.(result) === false ? -Infinity : Date.now()
    }).finally(() => {
      if (signal.aborted) return
      pending = undefined
      schedule()
    })
    pending = { controller, done }
    return done
  }

  function visibilityChanged() {
    if (document.hidden) pause()
    else void refresh(true)
  }

  function subscribe() {
    if (++subscribers === 1) {
      document.addEventListener('visibilitychange', visibilityChanged)
      if (!document.hidden) void refresh()
    }
    return () => {
      if (--subscribers === 0) {
        document.removeEventListener('visibilitychange', visibilityChanged)
        cancel()
      }
    }
  }

  watch(identity, () => {
    cancel()
    data.value = initial
    updatedAt = -Infinity
    if (subscribers && !document.hidden) void refresh()
  }, { flush: 'sync' })
  onScopeDispose(() => {
    cancel()
    document.removeEventListener('visibilitychange', visibilityChanged)
  })
  return { refresh, subscribe }
}
