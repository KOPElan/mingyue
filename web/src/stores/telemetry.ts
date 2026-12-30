import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { usePortalCardAccount, usePortalCardSource } from '@/composables/usePortalCardSource'
import { useNotificationInbox } from '@/composables/useNotificationInbox'
import {
  apiClient,
  type DistroInfo,
  type FeatureStatus,
  type MetricPoint,
  type SystemSnapshot,
} from '@/api/client'

export const useTelemetryStore = defineStore('telemetry', () => {
  const snapshot = ref<SystemSnapshot | null>(null)
  const distro = ref<DistroInfo | null>(null)
  const features = ref<FeatureStatus[]>([])
  const featuresFile = ref('')
  const helperSocket = ref('')
  const helperReachable = ref(false)
  const helperEuid = ref(-1)
  const sseConnected = ref(false)
  const anydropTick = ref(0)
  const featuresTick = ref(0)
  const cronTick = ref(0)
  const jobsTick = ref(0)
  const agentsTick = ref(0)
  const history = ref<MetricPoint[]>([])
  const { subscribe, resetInbox, ...inbox } = useNotificationInbox()
  const dockerCounts = ref({
    loaded: false,
    enabled: false,
    running: false,
    runningCount: 0,
    stoppedCount: 0,
    total: 0,
  })
  const agentsSummary = ref({
    loaded: false,
    enabled: false,
    projectCount: 0,
    openCount: 0,
    runningCount: 0,
    waitingApprovalCount: 0,
    inReviewCount: 0,
    closedCount: 0,
  })
  const servicesCounts = ref({
    loaded: false,
    supported: false,
    enabled: false,
    activeCount: 0,
    failedCount: 0,
    total: 0,
  })
  const topProcesses = ref<{
    loaded: boolean
    items: { pid: number; name: string; cpu_percent: number; mem_percent: number }[]
  }>({
    loaded: false,
    items: [],
  })
  let source: EventSource | null = null

  let overviewVersion = 0
  watch(usePortalCardAccount(), () => {
    overviewVersion++
    snapshot.value = null
    history.value = []
  }, { flush: 'sync' })

  async function fetchInitialOverview() {
    const version = ++overviewVersion
    const [ov, hist] = await Promise.all([
      apiClient.GET('/api/v1/system/overview'),
      apiClient.GET('/api/v1/system/metrics/history'),
    ])
    if (version !== overviewVersion) return
    if (ov.data) {
      snapshot.value = ov.data
    }
    if (hist.data?.points) {
      history.value = hist.data.points
    }
  }

  async function fetchFeatures() {
    const { data } = await apiClient.GET('/api/v1/system/features')
    if (data) {
      distro.value = data.distro
      featuresFile.value = data.features_file
      helperSocket.value = data.helper_socket
      helperReachable.value = data.helper_reachable
      helperEuid.value = data.helper_euid
      features.value = data.features ?? []
    }
  }

  const docker = usePortalCardSource(dockerCounts, {
    intervalMs: 30_000, freshMs: 20_000,
    async read(signal) {
      const { data } = await apiClient.GET('/api/v1/docker/summary', { signal })
      if (!data) return
      const list = data.containers ?? []
      const runningCount = list.filter(c => c.state === 'running').length
      return {
        loaded: true,
        enabled: Boolean(data.enabled),
        running: Boolean(data.running),
        runningCount,
        stoppedCount: list.length - runningCount,
        total: list.length,
      }
    },
    onError: previous => ({ ...previous, loaded: true }),
  })

  const agents = usePortalCardSource(agentsSummary, {
    intervalMs: 30_000, freshMs: 15_000,
    async read(signal) {
      const { data } = await apiClient.GET('/api/v1/agents/summary', { signal })
      if (!data) return
      return {
        loaded: true,
        enabled: Boolean(data.enabled),
        projectCount: data.summary?.project_count ?? 0,
        openCount: data.summary?.open_count ?? 0,
        runningCount: data.summary?.running_count ?? 0,
        waitingApprovalCount: data.summary?.waiting_approval_count ?? 0,
        inReviewCount: data.summary?.in_review_count ?? 0,
        closedCount: data.summary?.closed_count ?? 0,
      }
    },
    onError: previous => ({ ...previous, loaded: true }),
  })

  const services = usePortalCardSource(servicesCounts, {
    intervalMs: 30_000, freshMs: 25_000,
    async read(signal) {
      const { data } = await apiClient.GET('/api/v1/ops/services', { signal })
      if (!data) return
      const list = data.services ?? []
      return {
        loaded: true,
        supported: Boolean(data.supported),
        enabled: Boolean(data.ops_feature_enabled),
        activeCount: list.filter(s => s.active_state === 'active').length,
        failedCount: list.filter(s => s.active_state === 'failed').length,
        total: list.length,
      }
    },
    onError: previous => ({ ...previous, loaded: true }),
  })

  const processes = usePortalCardSource(topProcesses, {
    intervalMs: 10_000, freshMs: 10_000,
    async read(signal) {
      const { data } = await apiClient.GET('/api/v1/ops/processes', { signal })
      if (!data) return
      const items = [...(data.processes ?? [])]
        .sort((a, b) => b.cpu_percent - a.cpu_percent || b.mem_percent - a.mem_percent)
        .slice(0, 4)
        .map(({ pid, name, cpu_percent, mem_percent }) => ({ pid, name, cpu_percent, mem_percent }))
      return { loaded: true, items }
    },
    onError: previous => ({ ...previous, loaded: true }),
  })

  function connectSSE() {
    if (source) return

    source = new EventSource('/api/v1/events', { withCredentials: true })

    source.onopen = () => {
      sseConnected.value = true
    }

    source.onerror = () => {
      sseConnected.value = false
    }

    source.addEventListener('system.metrics', (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data) as SystemSnapshot
        snapshot.value = parsed
        sseConnected.value = true
        history.value = [
          ...history.value.slice(-59),
          {
            timestamp: parsed.timestamp,
            cpu_percent: parsed.cpu_percent,
            mem_percent: parsed.mem_percent,
            disk_percent: parsed.disk_percent,
            net_rx: parsed.net_rx_bytes_per_sec,
            net_tx: parsed.net_tx_bytes_per_sec,
          },
        ]
      } catch {
        // ignore malformed frame
      }
    })

    source.addEventListener('feature.updated', (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data) as {
          distro?: DistroInfo
          features?: FeatureStatus[]
        }
        if (parsed.distro) distro.value = parsed.distro
        if (parsed.features) features.value = parsed.features
        featuresTick.value++
      } catch {
        // ignore
      }
    })

    source.addEventListener('anydrop.created', () => {
      anydropTick.value++
    })

    source.addEventListener('anydrop.deleted', () => {
      anydropTick.value++
    })

    source.addEventListener('jobs.changed', () => {
      jobsTick.value++
    })

    source.addEventListener('cron.updated', () => {
      cronTick.value++
    })

    source.addEventListener('agent.summary.updated', (ev) => {
      agentsTick.value++
      try {
        const s = JSON.parse((ev as MessageEvent).data) as {
          project_count?: number
          open_count?: number
          running_count?: number
          waiting_approval_count?: number
          in_review_count?: number
          closed_count?: number
        }
        agentsSummary.value = {
          ...agentsSummary.value,
          loaded: true,
          enabled: true,
          projectCount: s.project_count ?? 0,
          openCount: s.open_count ?? 0,
          runningCount: s.running_count ?? 0,
          waitingApprovalCount: s.waiting_approval_count ?? 0,
          inReviewCount: s.in_review_count ?? 0,
          closedCount: s.closed_count ?? 0,
        }
      } catch {
        // ignore
      }
    })

    source.addEventListener('agent.task.updated', () => {
      agentsTick.value++
    })

    subscribe(source)
  }

  function disconnectSSE() {
    resetInbox()
    if (source) {
      source.close()
      source = null
    }
    sseConnected.value = false
  }

  return {
    snapshot,
    distro,
    features,
    featuresFile,
    helperSocket,
    helperReachable,
    helperEuid,
    sseConnected,
    anydropTick,
    ...inbox,
    featuresTick,
    cronTick,
    jobsTick,
    agentsTick,
    history,
    dockerCounts,
    agentsSummary,
    servicesCounts,
    topProcesses,
    fetchInitialOverview,
    fetchFeatures,
    fetchDockerCounts: docker.refresh,
    subscribeDockerCounts: docker.subscribe,
    fetchAgentsSummary: agents.refresh,
    subscribeAgentsSummary: agents.subscribe,
    fetchServicesCounts: services.refresh,
    subscribeServicesCounts: services.subscribe,
    fetchTopProcesses: processes.refresh,
    subscribeTopProcesses: processes.subscribe,
    connectSSE,
    disconnectSSE,
  }
})
