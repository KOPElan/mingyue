import { ref, shallowRef, watch } from 'vue'
import { apiClient, type Schemas } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'

export type Job = Schemas['BackgroundJob']
export type JobKind = 'store.sync' | 'cli.install'

// Only the two interested pages fetch snapshots. SSE carries no job data.
export function useJobHistory(kind: JobKind) {
  const telemetry = useTelemetryStore()
  const session = useSessionStore()
  const jobs = shallowRef<Job[]>([])
  const unavailable = ref(false)
  const retries = ref(0)

  watch(() => session.authenticated && session.user?.id, (owner, _, cleanup) => {
    jobs.value = []
    unavailable.value = false
    if (!owner) return
    const controller = new AbortController()
    const { signal } = controller
    let pending = false
    let dirty = false
    let timer: ReturnType<typeof setTimeout>

    async function refresh() {
      clearTimeout(timer)
      if (signal.aborted || document.hidden) return
      if (pending) {
        dirty = true
        return
      }
      pending = true
      try {
        const { data } = await apiClient.GET('/api/v1/jobs', { signal, cache: 'no-store' })
        if (signal.aborted) return
        if (!data) throw new Error()
        jobs.value = (data.items ?? []).filter(j => j.kind === kind)
        unavailable.value = false
      } catch {
        if (!signal.aborted) unavailable.value = true
      } finally {
        pending = false
      }
      if (signal.aborted || document.hidden) return
      // Coalesce events during a request, but never miss the terminal update.
      if (dirty) {
        dirty = false
        void refresh()
      } else if (jobs.value.some(j => j.status === 'running') || !telemetry.sseConnected || unavailable.value) {
        timer = setTimeout(refresh, telemetry.sseConnected ? 15000 : 5000)
      }
    }

    const stop = watch([() => telemetry.jobsTick, () => telemetry.sseConnected, retries], refresh)
    document.addEventListener('visibilitychange', refresh, { signal })
    void refresh()
    cleanup(() => {
      stop()
      controller.abort()
      clearTimeout(timer)
    })
  }, { immediate: true })

  return { jobs, unavailable, retry: () => retries.value++ }
}
