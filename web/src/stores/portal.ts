import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import type { Router } from 'vue-router'
import { usePortalCardSource } from '@/composables/usePortalCardSource'
import {
  apiClient,
  extractApiError,
  type PortalApp,
  type PortalAppInput,
  type PortalSettings,
  type PortalWidget,
} from '@/api/client'
import { normalizeCoreAppPath } from '@/utils/coreApps'
import { applyLocaleToDOM, initCachedLocale, normalizeLocale, type Locale } from '@/i18n'
import {
  applyAccentColorToDOM,
  applyGlassVarsToDOM,
  applyThemeToDOM,
  initCachedTheme,
  normalizeAccentColor,
  normalizeThemeMode,
  resolveTheme,
  type ResolvedTheme,
} from '@/utils/theme'

export interface FilesReturnContext {
  path: string
  label: string
  inModal: boolean
}

export interface FilesLaunchTarget {
  dir: string
  filePath?: string
  returnTo?: FilesReturnContext
}

const MOBILE_QUERY = '(max-width: 767px)'

export const usePortalStore = defineStore('portal', () => {
  const cached = initCachedTheme()
  const cachedLocale = initCachedLocale()

  const settings = ref<PortalSettings>({
    title: '明月私人云门户',
    logo_icon: '',
    greeting: '欢迎回来',
    clock_24h: true,
    app_launch_mode: 'modal',
    dock_auto_hide: false,
    theme_mode: cached.mode,
    accent_color: cached.accent,
    locale: cachedLocale,
    wallpaper_url: '',
    wallpaper_blur: 0,
    wallpaper_dim: 35,
    glass_blur: 4,
    glass_opacity: 16,
    glass_refraction: 22,
    glass_chroma: 30,
    weather_enabled: false,
    weather_city: '',
    weather_lat: 0,
    weather_lon: 0,
    widgets: [
      { id: 'w-cpu-load', type: 'cpu_load', span: 2 },
      { id: 'w-mem-storage', type: 'mem_storage', span: 2 },
      { id: 'w-network-io', type: 'network_io', span: 2 },
    ],
  })
  const resolvedTheme = ref<ResolvedTheme>(resolveTheme(cached.mode))
  const isMobile = ref<boolean>(
    typeof window !== 'undefined' && window.matchMedia ? window.matchMedia(MOBILE_QUERY).matches : false,
  )
  const apps = ref<PortalApp[]>([])
  const appStackStatuses = ref<Record<string, 'running' | 'stopped'>>({})
  const stackStatusesLoaded = ref(false)
  const pendingStoreApp = ref<{ app: PortalApp; state: 'stopped' | 'missing' } | null>(null)
  const loading = ref(false)
  const weather = ref<{
    available: boolean
    city?: string
    temp_c: number
    feels_like_c: number
    humidity: number
    wind_kmh: number
    temp_min_c: number
    temp_max_c: number
    weather_code: number
    is_day: boolean
    updated_at?: string
    error?: string
  } | null>(null)
  const paletteOpen = ref(false)
  const customizeMode = ref(false)
  const activeModalAppPath = ref<string | null>(null)
  const modalAppRequest = ref<Record<string, string>>({})
  const modalAppQuery = ref<Record<string, string>>({})
  const modalMaximized = ref(false)
  const filesLaunchTarget = ref<FilesLaunchTarget | null>(null)
  const filesReturnContext = ref<FilesReturnContext | null>(null)
  const lastOpenedFilesDir = ref<string>('')

  function syncThemeDOM() {
    const mode = normalizeThemeMode(settings.value.theme_mode)
    const accent = normalizeAccentColor(settings.value.accent_color)
    resolvedTheme.value = applyThemeToDOM(mode)
    applyAccentColorToDOM(accent, resolvedTheme.value)
  }

  watch(
    () => [settings.value.theme_mode, settings.value.accent_color] as const,
    () => {
      syncThemeDOM()
    },
    { immediate: true },
  )

  watch(
    () => settings.value.locale,
    (loc) => {
      applyLocaleToDOM(normalizeLocale(loc))
    },
    { immediate: true },
  )

  watch(
    () =>
      [
        settings.value.glass_blur,
        settings.value.glass_opacity,
        settings.value.glass_refraction,
        settings.value.glass_chroma,
      ] as const,
    ([blur, opacity, refraction, chroma]) => {
      applyGlassVarsToDOM(blur ?? 4, opacity ?? 16, refraction ?? 22, chroma ?? 30)
    },
    { immediate: true },
  )

  if (typeof window !== 'undefined' && window.matchMedia) {
    const mqTheme = window.matchMedia('(prefers-color-scheme: dark)')
    mqTheme.addEventListener('change', () => {
      if (settings.value.theme_mode === 'system') {
        syncThemeDOM()
      }
    })

    const mqMobile = window.matchMedia(MOBILE_QUERY)
    mqMobile.addEventListener('change', (ev) => {
      isMobile.value = ev.matches
    })
  }

  const effectiveDockAutoHide = computed(() => isMobile.value || !!settings.value.dock_auto_hide)

  const homeApps = computed(() =>
    apps.value
      .filter((a) => a.is_home !== false)
      .slice()
      .sort((a, b) => a.sort_order - b.sort_order || a.id - b.id),
  )

  const dockApps = computed(() =>
    apps.value
      .filter((a) => a.is_dock)
      .slice()
      .sort((a, b) => a.dock_order - b.dock_order || a.sort_order - b.sort_order || a.id - b.id),
  )

  const categories = computed(() => {
    const set = new Set<string>()
    for (const a of homeApps.value) {
      set.add(a.category || '常用服务')
    }
    return Array.from(set)
  })

  function normalizeSettings(raw: PortalSettings): PortalSettings {
    return {
      ...raw,
      app_launch_mode: raw.app_launch_mode === 'fullscreen' ? 'fullscreen' : 'modal',
      dock_auto_hide: Boolean(raw.dock_auto_hide),
      theme_mode: normalizeThemeMode(raw.theme_mode),
      accent_color: normalizeAccentColor(raw.accent_color),
      locale: normalizeLocale(raw.locale),
      wallpaper_url: raw.wallpaper_url ?? '',
      wallpaper_blur: typeof raw.wallpaper_blur === 'number' ? raw.wallpaper_blur : 0,
      wallpaper_dim: typeof raw.wallpaper_dim === 'number' ? raw.wallpaper_dim : 35,
      glass_blur: typeof raw.glass_blur === 'number' ? raw.glass_blur : 4,
      glass_opacity: typeof raw.glass_opacity === 'number' && raw.glass_opacity >= 0 ? raw.glass_opacity : 16,
      glass_refraction: typeof raw.glass_refraction === 'number' ? raw.glass_refraction : 22,
      glass_chroma: typeof raw.glass_chroma === 'number' ? raw.glass_chroma : 30,
      weather_enabled: Boolean(raw.weather_enabled),
      weather_city: typeof raw.weather_city === 'string' ? raw.weather_city : '',
      weather_lat: typeof raw.weather_lat === 'number' ? raw.weather_lat : 0,
      weather_lon: typeof raw.weather_lon === 'number' ? raw.weather_lon : 0,
      widgets: Array.isArray(raw.widgets) ? raw.widgets : [],
    }
  }

  const { refresh: fetchWeather, subscribe: subscribeWeather } = usePortalCardSource(weather, {
    intervalMs: 15 * 60_000, freshMs: 5 * 60_000,
    key: () => {
      const { weather_city, weather_lat, weather_lon } = settings.value
      return weather_city && JSON.stringify([weather_city, weather_lat, weather_lon])
    },
    cacheable: value => Boolean(value?.available),
    async read(signal) {
      const { data } = await apiClient.GET('/api/v1/weather/current', { signal })
      return data
    },
  })

  async function fetchAppStackStatuses() {
    const hasTracked = apps.value.some((a) => Boolean(a.compose_stack))
    if (!hasTracked) {
      appStackStatuses.value = {}
      stackStatusesLoaded.value = false
      return
    }
    try {
      const { data } = await apiClient.GET('/api/v1/portal/apps/status')
      if (data?.statuses) {
        const next: Record<string, 'running' | 'stopped'> = {}
        for (const [k, v] of Object.entries(data.statuses)) {
          if (v === 'running' || v === 'stopped') {
            next[k] = v
          }
        }
        appStackStatuses.value = next
        stackStatusesLoaded.value = true
      }
    } catch {
      // ignore status polling failures
    }
  }

  function getAppStackState(app: PortalApp): 'running' | 'stopped' | 'missing' | null {
    if (!app.compose_stack || !stackStatusesLoaded.value) return null
    const st = appStackStatuses.value[app.compose_stack]
    if (st === 'running') return 'running'
    if (st === 'stopped') return 'stopped'
    return 'missing'
  }

  function clearPendingStoreApp() {
    pendingStoreApp.value = null
  }

  async function fetchHome() {
    loading.value = true
    try {
      const { data, error } = await apiClient.GET('/api/v1/portal/home')
      if (error || !data) {
        throw new Error(extractApiError(error, '加载门户数据失败'))
      }
      settings.value = normalizeSettings(data.settings)
      apps.value = data.apps ?? []
      void fetchAppStackStatuses()
      if (settings.value.weather_enabled && settings.value.weather_city) {
        void fetchWeather()
      }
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
    settings.value = normalizeSettings(data)
    if (settings.value.weather_city) {
      void fetchWeather(true)
    } else {
      weather.value = null
    }
    return settings.value
  }

  async function toggleQuickTheme() {
    const nextMode = resolvedTheme.value === 'dark' ? 'light' : 'dark'
    const nextSettings: PortalSettings = {
      ...settings.value,
      theme_mode: nextMode,
    }
    settings.value = nextSettings
    return saveSettings(nextSettings)
  }

  async function setQuickLocale(nextLocale: Locale) {
    const nextSettings: PortalSettings = {
      ...settings.value,
      locale: nextLocale,
    }
    settings.value = nextSettings
    return saveSettings(nextSettings)
  }

  async function uploadWallpaper(file: File): Promise<PortalSettings> {
    const formData = new FormData()
    formData.append('file', file)
    const resp = await fetch('/api/v1/portal/wallpaper', {
      method: 'POST',
      credentials: 'include',
      body: formData,
    })
    if (!resp.ok) {
      let msg = '上传背景图片失败'
      try {
        const body = (await resp.json()) as { detail?: string }
        if (body.detail) msg = body.detail
      } catch {
        // Use fallback error message.
      }
      throw new Error(msg)
    }
    const data = (await resp.json()) as PortalSettings
    settings.value = normalizeSettings(data)
    return settings.value
  }

  async function clearWallpaper(): Promise<PortalSettings> {
    const { data, error } = await apiClient.DELETE('/api/v1/portal/wallpaper')
    if (error || !data) {
      throw new Error(extractApiError(error, '清除背景图片失败'))
    }
    settings.value = normalizeSettings(data)
    return settings.value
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

  function setModalAppPath(path: string | null, query: Record<string, string> = {}) {
    if (path !== activeModalAppPath.value || path === null) modalMaximized.value = false
    activeModalAppPath.value = path
    modalAppRequest.value = query
    modalAppQuery.value = query
  }

  function openModalApp(path: string, query?: Record<string, string>) {
    const normalized = normalizeCoreAppPath(path)
    if (normalized) {
      if (normalized !== '/apps/files') {
        filesReturnContext.value = null
      }
      setModalAppPath(normalized, query)
    }
  }

  function closeModalApp(options?: { preserveFilesReturn?: boolean }) {
    setModalAppPath(null)
    if (!options?.preserveFilesReturn) {
      filesReturnContext.value = null
    }
  }

  function openFilesAt(target: FilesLaunchTarget, router: Router) {
    const dir = target.dir.trim()
    if (!dir) return
    filesLaunchTarget.value = {
      dir,
      filePath: target.filePath,
      returnTo: target.returnTo,
    }
    filesReturnContext.value = target.returnTo ?? null

    // Reuse a full-page file manager. A second instance would compete for
    // the same one-shot directory and preview request.
    if (!isMobile.value && router.currentRoute.value.path !== '/apps/files') {
      setModalAppPath('/apps/files')
      return
    }

    // Keep full-page deep links in sync with the selected directory/file.
    closeModalApp({ preserveFilesReturn: true })
    const query: Record<string, string> = { path: dir }
    if (target.filePath) {
      query.file = target.filePath
    }
    const destination = { path: '/apps/files', query }
    if (router.currentRoute.value.path === destination.path) void router.replace(destination)
    else void router.push(destination)
  }

  function consumeFilesLaunchTarget(): FilesLaunchTarget | null {
    const next = filesLaunchTarget.value
    filesLaunchTarget.value = null
    return next
  }

  function clearFilesReturnContext() {
    filesReturnContext.value = null
  }

  function returnFromFiles(router: Router, inModal: boolean) {
    const ctx = filesReturnContext.value
    filesReturnContext.value = null
    if (!ctx) return

    // 如果当前是在原全屏页面之上打开的浮窗文件管理，直接关闭浮窗即可无缝继续
    if (inModal && !ctx.inModal && router.currentRoute.value.path === ctx.path) {
      closeModalApp()
      return
    }

    if (ctx.inModal && !isMobile.value) {
      setModalAppPath(ctx.path)
      return
    }

    closeModalApp()
    void router.push(ctx.path)
  }

  function launchApp(app: PortalApp, router: Router) {
    const stackState = getAppStackState(app)
    if (stackState === 'stopped' || stackState === 'missing') {
      pendingStoreApp.value = { app, state: stackState }
      return
    }
    const corePath = normalizeCoreAppPath(app.url)
    if (corePath) {
      // 移动端无论配置如何，一律采用全屏页面打开核心应用，避免弹窗局促
      const useModal = !isMobile.value && settings.value.app_launch_mode !== 'fullscreen'
      if (useModal) {
        if (router.currentRoute.value.path === corePath) {
          closeModalApp()
          return
        }
        setModalAppPath(corePath)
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

  async function updateWidgets(nextWidgets: PortalWidget[]) {
    settings.value = {
      ...settings.value,
      widgets: nextWidgets,
    }
    const { data, error } = await apiClient.PUT('/api/v1/portal/widgets', {
      body: { widgets: nextWidgets },
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '保存信息卡片布局失败'))
    }
    settings.value = {
      ...settings.value,
      widgets: data.widgets ?? [],
    }
    return settings.value.widgets
  }

  async function batchAppsAction(
    action: 'add_home' | 'remove_home' | 'add_dock' | 'remove_dock' | 'delete',
    ids: number[],
  ) {
    const { data, error } = await apiClient.POST('/api/v1/portal/apps/batch', {
      body: { action, ids },
    })
    if (error || !data) {
      throw new Error(extractApiError(error, '批量操作失败'))
    }
    apps.value = data.apps ?? []
    return data.affected
  }

  function openAllApps(router: Router) {
    if (!isMobile.value) {
      setModalAppPath('/apps/all')
      return
    }
    closeModalApp()
    void router.push('/apps/all')
  }

  return {
    settings,
    resolvedTheme,
    isMobile,
    effectiveDockAutoHide,
    apps,
    appStackStatuses,
    pendingStoreApp,
    homeApps,
    loading,
    weather,
    paletteOpen,
    customizeMode,
    activeModalAppPath,
    modalAppRequest,
    modalAppQuery,
    modalMaximized,
    filesLaunchTarget,
    filesReturnContext,
    lastOpenedFilesDir,
    dockApps,
    categories,
    fetchHome,
    fetchAppStackStatuses,
    getAppStackState,
    clearPendingStoreApp,
    fetchWeather,
    subscribeWeather,
    saveSettings,
    updateWidgets,
    toggleQuickTheme,
    setQuickLocale,
    uploadWallpaper,
    clearWallpaper,
    createApp,
    updateApp,
    unpinFromDock,
    deleteApp,
    batchAppsAction,
    applyLocalOrder,
    reorderApps,
    openModalApp,
    closeModalApp,
    openFilesAt,
    consumeFilesLaunchTarget,
    clearFilesReturnContext,
    returnFromFiles,
    openAllApps,
    launchApp,
  }
})
