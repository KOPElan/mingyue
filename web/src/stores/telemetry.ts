import { defineStore } from 'pinia'
import { ref } from 'vue'
import {
  apiClient,
  type DistroInfo,
  type FeatureStatus,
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

  let source: EventSource | null = null

  async function fetchInitialOverview() {
    const { data } = await apiClient.GET('/api/v1/system/overview')
    if (data) {
      snapshot.value = data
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
    fetchInitialOverview,
    fetchFeatures,
    connectSSE,
    disconnectSSE,
  }
})
