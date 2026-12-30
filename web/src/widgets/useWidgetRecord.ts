import { computed, onScopeDispose, ref, shallowRef, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore, type WidgetInstance } from '@/stores/widgets'
import { validTarget } from './registry'

type RecordOptions<T> = {
  widget: () => WidgetInstance
  load: (id: number, signal: AbortSignal) => Promise<T>
  tick: () => number
  invalidate?: () => unknown
  reset?: () => void
  interval?: (value: NoInfer<T> | undefined) => number
}

// A record widget keeps only its target ID in the layout. Resolve the content
// in the current account, aborting old requests when its target or scope changes.
export function useWidgetRecord<T>(options: RecordOptions<T>) {
  const session = useSessionStore()
  const widgets = useWidgetStore()
  const telemetry = useTelemetryStore()
  const route = useRoute()
  const owner = widgets.account
  const authorized = computed(() => !!owner && widgets.account === owner && session.authenticated)
  const target = computed(() => options.widget().target)
  const visible = ref(!document.hidden)
  const active = computed(() => {
    const widget = options.widget()
    return authorized.value && visible.value && !widget.collapsed &&
      (widget.above || route.path === '/') && validTarget(widget.kind, target.value)
  })
  const data = shallowRef<T>()
  const busy = ref(false)
  const failed = ref(false)
  let request: AbortController | undefined
  let poll: ReturnType<typeof setTimeout> | undefined
  let debounce: ReturnType<typeof setTimeout> | undefined
  let queued = false

  function stop() {
    clearTimeout(poll)
    clearTimeout(debounce)
    debounce = undefined
    request?.abort()
    request = undefined
    busy.value = queued = false
  }

  function schedule() {
    clearTimeout(poll)
    if (!active.value || request) return
    const interval = options.interval?.(data.value) || 0
    const delay = telemetry.sseConnected ? interval : Math.min(interval || 30000, 30000)
    if (delay > 0) poll = setTimeout(reload, delay)
  }

  async function reload() {
    if (!active.value) return
    if (request) {
      queued = true
      return
    }
    clearTimeout(poll)
    request = new AbortController()
    const { signal } = request
    busy.value = true
    failed.value = false
    try {
      const result = await options.load(Number(target.value), signal)
      if (!signal.aborted) data.value = result
    } catch {
      if (!signal.aborted) {
        data.value = undefined
        failed.value = true
      }
    } finally {
      if (!signal.aborted) {
        request = undefined
        busy.value = false
        if (queued) {
          queued = false
          void reload()
        } else schedule()
      }
    }
  }

  function refresh() {
    stop()
    return reload()
  }

  // A burst of updates during a slow request needs just one follow-up.
  watch(options.tick, () => {
    if (!active.value || debounce !== undefined) return
    debounce = setTimeout(() => {
      debounce = undefined
      void reload()
    }, 120)
  })
  watch(() => telemetry.sseConnected, connected => {
    if (connected) void refresh()
    else schedule()
  })
  watch([target, active, () => options.invalidate?.(), authorized], ([id, enabled, version, ok], prev) => {
    stop()
    if (!ok || id !== prev[0] || version !== prev[2]) {
      data.value = undefined
      failed.value = false
      options.reset?.()
    }
    if (enabled) void reload()
  }, { immediate: true, flush: 'sync' })

  function visibilityChanged() { visible.value = !document.hidden }
  document.addEventListener('visibilitychange', visibilityChanged)
  onScopeDispose(() => {
    document.removeEventListener('visibilitychange', visibilityChanged)
    stop()
  })
  return { data, busy, failed, active, refresh }
}
