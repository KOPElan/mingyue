import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  apiClient,
  type DistroInfo,
  type FeatureStatus,
  type MetricPoint,
  type NotificationItem,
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
  const anydropOpen = ref(false)
  const anydropUnread = ref(0)
  const featuresTick = ref(0)
  const cronTick = ref(0)
  const agentsTick = ref(0)
  const history = ref<MetricPoint[]>([])
  const notifications = ref<NotificationItem[]>([])
  const unreadNotifications = ref(0)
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
  let dockerLastFetchedAt = 0
  let dockerInFlight: Promise<void> | null = null
  let agentsLastFetchedAt = 0
  let agentsInFlight: Promise<void> | null = null
  let svcLastFetchedAt = 0
  let svcInFlight: Promise<void> | null = null
  let procsLastFetchedAt = 0
  let procsInFlight: Promise<void> | null = null

  let source: EventSource | null = null

  async function fetchInitialOverview() {
    const [ov, hist] = await Promise.all([
      apiClient.GET('/api/v1/system/overview'),
      apiClient.GET('/api/v1/system/metrics/history'),
    ])
    if (ov.data) {
      snapshot.value = ov.data
    }
    if (hist.data?.points) {
      history.value = hist.data.points
    }
  }

  async function fetchNotifications() {
    const { data } = await apiClient.GET('/api/v1/notifications', {
      params: { query: { limit: 40 } },
    })
    if (data) {
      const localAnydrop = notifications.value.filter((n) => n.source === 'anydrop')
      const merged = [...localAnydrop, ...(data.items ?? [])]
        .sort((a, b) => new Date(b.created_at).getTime() - new Date(a.created_at).getTime())
        .slice(0, 50)
      notifications.value = merged
      const localUnread = localAnydrop.filter((n) => !n.read).length
      unreadNotifications.value = (data.unread_count ?? 0) + localUnread
    }
  }

  async function markNotificationRead(item: NotificationItem) {
    if (item.read) return
    const target = notifications.value.find((n) => n.id === item.id && n.source === item.source)
    if (target) {
      target.read = true
    } else {
      item.read = true
    }
    unreadNotifications.value = Math.max(0, unreadNotifications.value - 1)
    if (item.source === 'anydrop') {
      anydropUnread.value = Math.max(0, anydropUnread.value - 1)
      return
    }
    await apiClient.POST('/api/v1/notifications/read', {
      body: { ids: [item.id], all: false },
    })
  }

  async function markAllNotificationsRead() {
    const { error } = await apiClient.POST('/api/v1/notifications/read', {
      body: { all: true },
    })
    if (!error) {
      unreadNotifications.value = 0
      anydropUnread.value = 0
      notifications.value = notifications.value.map((n) => ({ ...n, read: true }))
    }
  }

  async function clearNotifications(readOnly = false) {
    const { error } = await apiClient.DELETE('/api/v1/notifications', {
      params: { query: { read_only: readOnly } },
    })
    if (!error) {
      if (readOnly) {
        notifications.value = notifications.value.filter((n) => n.source !== 'anydrop' || !n.read)
      } else {
        notifications.value = notifications.value.filter((n) => n.source !== 'anydrop')
        anydropUnread.value = 0
      }
      await fetchNotifications()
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

  async function fetchDockerCounts(force = false) {
    const now = Date.now()
    if (!force && dockerCounts.value.loaded && now - dockerLastFetchedAt < 20_000) {
      return
    }
    if (dockerInFlight) return dockerInFlight
    dockerInFlight = (async () => {
      try {
        const { data } = await apiClient.GET('/api/v1/docker/summary')
        if (data) {
          const list = data.containers ?? []
          let runningCount = 0
          for (const c of list) {
            if (c.state === 'running') runningCount++
          }
          dockerCounts.value = {
            loaded: true,
            enabled: Boolean(data.enabled),
            running: Boolean(data.running),
            runningCount,
            stoppedCount: Math.max(0, list.length - runningCount),
            total: list.length,
          }
          dockerLastFetchedAt = Date.now()
        }
      } catch {
        dockerCounts.value = {
          ...dockerCounts.value,
          loaded: true,
        }
      } finally {
        dockerInFlight = null
      }
    })()
    return dockerInFlight
  }

  async function fetchAgentsSummary(force = false) {
    const now = Date.now()
    if (!force && agentsSummary.value.loaded && now - agentsLastFetchedAt < 15_000) {
      return
    }
    if (agentsInFlight) return agentsInFlight
    agentsInFlight = (async () => {
      try {
        const { data } = await apiClient.GET('/api/v1/agents/summary')
        if (data) {
          agentsSummary.value = {
            loaded: true,
            enabled: Boolean(data.enabled),
            projectCount: data.summary?.project_count ?? 0,
            openCount: data.summary?.open_count ?? 0,
            runningCount: data.summary?.running_count ?? 0,
            waitingApprovalCount: data.summary?.waiting_approval_count ?? 0,
            inReviewCount: data.summary?.in_review_count ?? 0,
            closedCount: data.summary?.closed_count ?? 0,
          }
          agentsLastFetchedAt = Date.now()
        }
      } catch {
        agentsSummary.value = {
          ...agentsSummary.value,
          loaded: true,
        }
      } finally {
        agentsInFlight = null
      }
    })()
    return agentsInFlight
  }

  async function fetchServicesCounts(force = false) {
    const now = Date.now()
    if (!force && servicesCounts.value.loaded && now - svcLastFetchedAt < 25_000) return
    if (svcInFlight) return svcInFlight
    svcInFlight = (async () => {
      try {
        const { data } = await apiClient.GET('/api/v1/ops/services')
        if (data) {
          const list = data.services ?? []
          let activeCount = 0
          let failedCount = 0
          for (const s of list) {
            if (s.active_state === 'active') activeCount++
            else if (s.active_state === 'failed') failedCount++
          }
          servicesCounts.value = {
            loaded: true,
            supported: Boolean(data.supported),
            enabled: Boolean(data.ops_feature_enabled),
            activeCount,
            failedCount,
            total: list.length,
          }
          svcLastFetchedAt = Date.now()
        }
      } catch {
        servicesCounts.value = { ...servicesCounts.value, loaded: true }
      } finally {
        svcInFlight = null
      }
    })()
    return svcInFlight
  }

  async function fetchTopProcesses(force = false) {
    const now = Date.now()
    if (!force && topProcesses.value.loaded && now - procsLastFetchedAt < 10_000) return
    if (procsInFlight) return procsInFlight
    procsInFlight = (async () => {
      try {
        const { data } = await apiClient.GET('/api/v1/ops/processes')
        if (data) {
          const sorted = [...(data.processes ?? [])]
            .sort((a, b) => b.cpu_percent - a.cpu_percent || b.mem_percent - a.mem_percent)
            .slice(0, 4)
            .map((p) => ({
              pid: p.pid,
              name: p.name,
              cpu_percent: p.cpu_percent,
              mem_percent: p.mem_percent,
            }))
          topProcesses.value = { loaded: true, items: sorted }
          procsLastFetchedAt = Date.now()
        }
      } catch {
        topProcesses.value = { ...topProcesses.value, loaded: true }
      } finally {
        procsInFlight = null
      }
    })()
    return procsInFlight
  }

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

    source.addEventListener('anydrop.created', (ev) => {
      anydropTick.value++
      if (anydropOpen.value) return
      try {
        const msg = JSON.parse((ev as MessageEvent).data) as {
          id?: number
          kind?: string
          content?: string
          file_name?: string
          device_label?: string
          created_at?: string
        }
        const preview =
          msg.kind === 'text' || msg.kind === 'link'
            ? (msg.content || '').slice(0, 80)
            : msg.file_name || msg.content || ''
        const body = msg.device_label ? `${msg.device_label}: ${preview}` : preview
        notifications.value = [
          {
            id: Date.now(),
            level: 'info',
            category: 'anydrop',
            source: 'anydrop',
            title: 'Anydrop',
            message: body || 'New message received',
            link: '/apps/anydrop',
            read: false,
            created_at: msg.created_at || new Date().toISOString(),
          },
          ...notifications.value,
        ].slice(0, 50)
        unreadNotifications.value++
        anydropUnread.value++
      } catch {
        // ignore malformed frame
      }
    })

    source.addEventListener('anydrop.deleted', () => {
      anydropTick.value++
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

    source.addEventListener('notification.created', (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data) as NotificationItem
        notifications.value = [parsed, ...notifications.value].slice(0, 50)
        unreadNotifications.value++
        if (parsed.source === 'anydrop') {
          anydropUnread.value++
        }
      } catch {
        void fetchNotifications()
      }
    })
  }

  function disconnectSSE() {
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
    anydropOpen,
    anydropUnread,
    featuresTick,
    cronTick,
    agentsTick,
    history,
    notifications,
    unreadNotifications,
    dockerCounts,
    agentsSummary,
    servicesCounts,
    topProcesses,
    fetchInitialOverview,
    fetchFeatures,
    fetchDockerCounts,
    fetchAgentsSummary,
    fetchServicesCounts,
    fetchTopProcesses,
    fetchNotifications,
    markNotificationRead,
    markAllNotificationsRead,
    clearNotifications,
    connectSSE,
    disconnectSSE,
  }
})
