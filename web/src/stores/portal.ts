import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import type { Router } from 'vue-router'
import {
  apiClient,
  extractApiError,
  type PortalApp,
  type PortalAppInput,
  type PortalSettings,
} from '@/api/client'
import { normalizeCoreAppPath } from '@/utils/coreApps'

export const usePortalStore = defineStore('portal', () => {
  const settings = ref<PortalSettings>({
    title: '明月私人云门户',
    greeting: '欢迎回来',
    clock_24h: true,
    app_launch_mode: 'modal',
  })
  const apps = ref<PortalApp[]>([])
  const loading = ref(false)
  const paletteOpen = ref(false)
  const activeModalAppPath = ref<string | null>(null)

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
      settings.value = {
        ...data.settings,
        app_launch_mode: data.settings.app_launch_mode === 'fullscreen' ? 'fullscreen' : 'modal',
      }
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

  async function unpinFromDock(app: PortalApp) {
    return updateApp(app.id, {
      title: app.title,
      subtitle: app.subtitle,
      url: app.url,
      icon: app.icon,
      accent: app.accent,
      category: app.category,
      open_mode: app.open_mode,
      is_dock: false,
      sort_order: app.sort_order,
    })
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

  function openModalApp(path: string) {
    const normalized = normalizeCoreAppPath(path)
    if (normalized) {
      activeModalAppPath.value = normalized
    }
  }

  function closeModalApp() {
    activeModalAppPath.value = null
  }

  function launchApp(app: PortalApp, router: Router) {
    const corePath = normalizeCoreAppPath(app.url)
    if (corePath) {
      if (settings.value.app_launch_mode !== 'fullscreen') {
        // 如果当前已在全屏独立页面查看其他页面，点回门户同页面或直接叠加窗口
        if (router.currentRoute.value.path === corePath) {
          closeModalApp()
          return
        }
        activeModalAppPath.value = corePath
        return
      }
      closeModalApp()
      void router.push(corePath)
      return
    }

    if (app.open_mode === 'workspace' || app.url.startsWith('/')) {
      closeModalApp()
      void router.push(app.url)
      return
    }
    if (app.open_mode === 'same_tab') {
      window.location.href = app.url
      return
    }
    window.open(app.url, '_blank', 'noopener,noreferrer')
  }

  return {
    settings,
    apps,
    loading,
    paletteOpen,
    activeModalAppPath,
    dockApps,
    categories,
    fetchHome,
    saveSettings,
    createApp,
    updateApp,
    unpinFromDock,
    deleteApp,
    applyLocalOrder,
    reorderApps,
    openModalApp,
    closeModalApp,
    launchApp,
  }
})
