import { onScopeDispose, reactive, watch } from 'vue'
import { defineStore } from 'pinia'
import { apiClient, type Schemas } from '@/api/client'
import { useSessionStore } from './session'

type TaskEvent = Schemas['Event']
type Listener = (event: TaskEvent) => void

// The task endpoint replays the running entry on connection. Keep a bounded
// preview for late widget subscribers, never a second copy of the event log.
function connect(taskId: number, entryId: number, rebalance: () => void) {
  const details = new Set<Listener>()
  const progress = reactive({ text: '', step: '', count: 0, ended: false, offline: false })
  let source: EventSource | undefined
  let lastSeq = 0

  function stop() {
    source?.close()
    source = undefined
  }

  function start() {
    if (source || progress.ended) return
    const src = new EventSource('/api/v1/agents/tasks/' + taskId + '/stream')
    source = src
    src.addEventListener('error', () => {
      if (source !== src) return
      progress.offline = true
      // Do not repeatedly replay an entire run in an unattended widget.
      if (!details.size) rebalance()
    })
    src.addEventListener('open', () => {
      if (source === src) progress.offline = false
    })
    src.addEventListener('agent.event', raw => {
      if (source !== src) return
      let ev: TaskEvent
      try {
        ev = JSON.parse((raw as MessageEvent).data)
      } catch { return }
      if (!ev || (ev.entry_id && ev.entry_id !== entryId) || (ev.task_id && ev.task_id !== taskId)) return
      if (ev.seq && ev.seq <= lastSeq) return
      lastSeq = ev.seq || lastSeq
      progress.offline = false
      if (ev.type === 'text_delta' && typeof ev.text === 'string') {
        progress.text = (progress.text + ev.text).slice(-320)
        progress.step = ''
      } else if (ev.type === 'item_started' || ev.type === 'item_completed') {
        if (ev.type === 'item_started') progress.count++
        // Some CLIs put the actual shell command in the tool title.
        const label = ev.command ? ev.item_kind : ev.title || ev.item_kind
        progress.step = typeof label === 'string' ? label.slice(0, 100) : ''
      } else if (ev.type === 'status' && ['completed', 'failed', 'cancelled', 'interrupted'].includes(ev.status ?? '')) {
        progress.ended = true
        rebalance()
      }
      details.forEach(receive => receive(ev))
    })
  }

  function subscribe(receive?: Listener) {
    if (receive) {
      // A detail page joining mid-run needs the full server replay. Replace the
      // preview-only connection once, without keeping parallel streams open.
      if (!details.size && lastSeq && !progress.ended) {
        stop()
        lastSeq = progress.count = 0
        progress.text = progress.step = ''
      }
      details.add(receive)
    }
    return () => {
      if (receive) details.delete(receive)
    }
  }
  return { subscribe, progress, details, stop, start }
}

export const useAgentTaskStreams = defineStore('agentTaskStreams', () => {
  const session = useSessionStore()
  const streams = new Map<string, ReturnType<typeof connect> & { count: number }>()
  // Leave capacity for portal SSE, the active page and ordinary API calls.
  // Other running widgets still get status changes from the portal event bus.
  function rebalance() {
    let available = document.hidden ? 0 : 2
    for (const stream of streams.values()) {
      if (stream.progress.ended) stream.stop()
      else if (stream.details.size) stream.start()
      else if (!stream.progress.offline && available > 0) {
        available--
        stream.start()
      } else stream.stop()
    }
  }

  // Widgets opened together share the same in-flight feature check. An
  // individual abort must not cancel the check for another visible task.
  function checkFeature(version: number) {
    const controller = new AbortController()
    const result = apiClient.GET('/api/v1/agents/summary', { signal: controller.signal, cache: 'no-store' })
    return { controller, result, version, users: 0 }
  }
  let check: ReturnType<typeof checkFeature> | undefined
  async function enabled(version: number, signal: AbortSignal) {
    if (!check || version !== check.version) check = checkFeature(version)
    const pending = check
    pending.users++
    function release() {
      if (--pending.users === 0) {
        if (signal.aborted) pending.controller.abort()
        if (check === pending) check = undefined
      }
    }
    signal.addEventListener('abort', release, { once: true })
    try {
      const { data } = await pending.result
      if (!data || signal.aborted || pending.controller.signal.aborted) throw new Error('Unavailable')
      return data.enabled
    } finally {
      signal.removeEventListener('abort', release)
      if (!signal.aborted) release()
    }
  }

  function reset() {
    check?.controller.abort()
    check = undefined
    for (const stream of streams.values()) stream.stop()
    streams.clear()
  }
  watch([() => session.authenticated, () => session.user?.id, () => session.user?.created_at], reset, { flush: 'sync' })
  onScopeDispose(reset)

  function follow(taskId: number, entryId: number, receive?: Listener) {
    const key = taskId + '/' + entryId
    let stream = streams.get(key)
    if (!stream) {
      stream = { ...connect(taskId, entryId, rebalance), count: 0 }
      streams.set(key, stream)
    }
    const current = stream
    current.count++
    const unsubscribe = current.subscribe(receive)
    rebalance()
    let closed = false
    return {
      progress: current.progress,
      close() {
        if (closed) return
        closed = true
        unsubscribe()
        if (--current.count === 0) {
          current.stop()
          if (streams.get(key) === current) streams.delete(key)
        }
        // Let other widgets dismissed in the same render release their slots.
        queueMicrotask(rebalance)
      },
    }
  }
  return { follow, enabled }
})
