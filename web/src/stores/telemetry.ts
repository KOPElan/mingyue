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
  const featuresTick = ref(0)
  const cronTick = ref(0)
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
  let dockerLastFetchedAt = 0
  let dockerInFlight: Promise<void> | null = null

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
      notifications.value = data.items ?? []
      unreadNotifications.value = data.unread_count ?? 0
    }
  }

  async function markAllNotificationsRead() {
    const { error } = await apiClient.POST('/api/v1/notifications/read', {
      body: { all: true },
    })
    if (!error) {
      unreadNotifications.value = 0
      notifications.value = notifications.value.map((n) => ({ ...n, read: true }))
    }
  }

  async function clearNotifications(readOnly = false) {
    const { error } = await apiClient.DELETE('/api/v1/notifications', {
      params: { query: { read_only: readOnly } },
    })
    if (!error) {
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

    source.addEventListener('cron.updated', () => {
      cronTick.value++
    })

    source.addEventListener('notification.created', (ev) => {
      try {
        const parsed = JSON.parse((ev as MessageEvent).data) as NotificationItem
        notifications.value = [parsed, ...notifications.value].slice(0, 50)
        unreadNotifications.value++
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
    featuresTick,
    cronTick,
    history,
    notifications,
    unreadNotifications,
    dockerCounts,
    fetchInitialOverview,
    fetchFeatures,
    fetchDockerCounts,
    fetchNotifications,
    markAllNotificationsRead,
    clearNotifications,
    connectSSE,
    disconnectSSE,
  }
})
