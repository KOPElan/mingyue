import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import {
  apiClient,
  extractApiError,
  type PortalApp,
  type PortalAppInput,
  type PortalSettings,
} from '@/api/client'

export const usePortalStore = defineStore('portal', () => {
  const settings = ref<PortalSettings>({
    title: '明月私人云门户',
    greeting: '欢迎回来',
    clock_24h: true,
  })
  const apps = ref<PortalApp[]>([])
  const loading = ref(false)
  const paletteOpen = ref(false)

  const dockApps = computed(() =>
    apps.value
      .filter((a) => a.is_dock)
      .slice()
      .sort((a, b) => a.dock_order - b.dock_order || a.sort_order - b.sort_order || a.id - b.id),
  )

  const categories = computed(() => {
    const set = new Set<string>()
    for (const a of apps.value) {
      set.add(a.category || '常用服务')
    }
    return Array.from(set)
  })

  async function fetchHome() {
    loading.value = true
    try {
      const { data, error } = await apiClient.GET('/api/v1/portal/home')
      if (error || !data) {
        throw new Error(extractApiError(error, '加载门户数据失败'))
      }
      settings.value = data.settings
      apps.value = data.apps ?? []
    } finally {
      loading.value = false
    }
  }

  async function saveSettings(next: PortalSettings) {
    const { data, error } = await apiClient.PUT('/api/v1/portal/settings', {
      body: next,
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '保存门户设置失败'))
    }
    settings.value = data
  }

  async function createApp(input: PortalAppInput) {
    const { data, error } = await apiClient.POST('/api/v1/portal/apps', {
      body: input,
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '创建快捷方式失败'))
    }
    apps.value.push(data)
    apps.value.sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
    return data
  }

  async function updateApp(id: number, input: PortalAppInput) {
    const { data, error } = await apiClient.PUT('/api/v1/portal/apps/{id}', {
      params: { path: { id } },
      body: input,
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '更新快捷方式失败'))
    }
    const idx = apps.value.findIndex((a) => a.id === id)
    if (idx >= 0) {
      apps.value[idx] = data
    }
    apps.value.sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
    return data
  }

  async function deleteApp(id: number) {
    const { error } = await apiClient.DELETE('/api/v1/portal/apps/{id}', {
      params: { path: { id } },
    })
    if (error) {
      throw new Error(extractApiError(error, '删除快捷方式失败'))
    }
    apps.value = apps.value.filter((a) => a.id !== id)
  }

  function applyLocalOrder(target: 'desktop' | 'dock', orderedIds: number[]) {
    const rank = new Map<number, number>()
    orderedIds.forEach((id, idx) => rank.set(id, (idx + 1) * 10))
    for (const app of apps.value) {
      const nextOrder = rank.get(app.id)
      if (nextOrder !== undefined) {
        if (target === 'desktop') {
          app.sort_order = nextOrder
        } else {
          app.dock_order = nextOrder
        }
      }
    }
    if (target === 'desktop') {
      apps.value.sort((a, b) => a.sort_order - b.sort_order || a.id - b.id)
    }
  }

  async function reorderApps(target: 'desktop' | 'dock', orderedIds: number[]) {
    const snapshot = apps.value.map((a) => ({ ...a }))
    applyLocalOrder(target, orderedIds)
    const { data, error } = await apiClient.PUT('/api/v1/portal/apps/reorder', {
      body: { target, ordered_ids: orderedIds },
    })
    if (error || !data) {
      apps.value = snapshot
      throw new Error(extractApiError(error, '保存排序失败'))
    }
    apps.value = data.apps ?? []
  }

  return {
    settings,
    apps,
    loading,
    paletteOpen,
    dockApps,
    categories,
    fetchHome,
    saveSettings,
    createApp,
    updateApp,
    deleteApp,
    applyLocalOrder,
    reorderApps,
  }
})
