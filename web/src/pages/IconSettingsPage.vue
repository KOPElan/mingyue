<template>
  <div class="space-y-5">
    <!-- 1. dashboard-icons 图标库同步卡片 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 sm:p-6 gap-5">
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex items-center gap-2">
              <h2 class="text-base font-semibold text-white">{{ t('icons.pageTitle') }}</h2>
              <span class="px-2 py-0.5 rounded-full text-[10px] font-medium bg-sky-500/15 text-sky-300 border border-sky-400/20">
                SVG
              </span>
            </div>
            <p class="text-xs text-zinc-400 leading-relaxed max-w-2xl">
              {{ t('icons.pageSub') }}
            </p>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <MyButton
              v-if="status.installed"
              :disabled="status.syncing"
              variant="danger" size="sm"
              @click="clearLibrary"
            >
              <Trash2 class="w-3.5 h-3.5" />
              <span>{{ t('icons.clearBtn') }}</span>
            </MyButton>
            <MyButton
              :disabled="status.syncing"
              variant="primary" size="sm"
              @click="syncLibrary"
            >
              <RefreshCw class="w-3.5 h-3.5" :class="status.syncing ? 'animate-spin' : ''" />
              <span>{{ status.syncing ? t('icons.syncing') : status.installed ? t('icons.updateBtn') : t('icons.syncBtn') }}</span>
            </MyButton>
          </div>
        </div>
      </template>

      <!-- 状态统计 -->
      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
        <MyPanel sub class="rounded-xl p-3.5 space-y-1">
          <div class="text-[11px] text-zinc-400">{{ t('icons.statStatus') }}</div>
          <div class="text-sm font-semibold" :class="status.syncing ? 'text-sky-300' : status.installed ? 'text-emerald-300' : 'text-zinc-300'">
            {{ status.syncing ? t('icons.syncing') : status.installed ? t('icons.statusInstalled') : t('icons.statusEmpty') }}
          </div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3.5 space-y-1">
          <div class="text-[11px] text-zinc-400">{{ t('icons.statCount') }}</div>
          <div class="text-sm font-semibold text-white font-mono">{{ status.count.toLocaleString() }}</div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3.5 space-y-1">
          <div class="text-[11px] text-zinc-400">{{ t('icons.statSize') }}</div>
          <div class="text-sm font-semibold text-white font-mono">{{ formatBytes(status.size_bytes) }}</div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3.5 space-y-1">
          <div class="text-[11px] text-zinc-400">{{ t('icons.statUpdated') }}</div>
          <div class="text-xs font-medium text-zinc-200 truncate">
            {{ status.last_synced_at ? formatDate(status.last_synced_at) : '—' }}
          </div>
        </MyPanel>
      </div>

      <div
        v-if="status.last_error"
        class="rounded-xl bg-rose-500/12 border border-rose-400/25 px-4 py-2.5 text-xs text-rose-200"
      >
        {{ t('icons.syncError', { error: status.last_error }) }}
      </div>
    </MyCard>

    <!-- 2. 系统核心应用图标配置 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 sm:p-6 gap-4">
      <template #header>
        <div class="space-y-0.5">
          <h3 class="text-sm font-semibold text-white">{{ t('icons.systemAppsTitle') }}</h3>
          <p class="text-xs text-zinc-400">{{ t('icons.systemAppsSub') }}</p>
        </div>
      </template>

      <div class="space-y-2.5">
        <MyPanel sub
          v-for="app in systemApps"
          :key="app.id"
          class="rounded-xl p-3.5 flex flex-col sm:flex-row sm:items-center justify-between gap-3"
        >
          <div class="flex items-center gap-3 min-w-0 sm:w-56 shrink-0">
            <div class="min-w-0">
              <div class="text-sm font-medium text-white truncate">{{ localizeAppTitle(app) }}</div>
              <div class="text-[11px] text-zinc-400 font-mono truncate">{{ app.url }}</div>
            </div>
          </div>

          <div class="flex-1 min-w-0 max-w-lg flex flex-col sm:flex-row sm:items-center gap-2">
            <div class="flex-1 min-w-0">
              <IconPicker
                :model-value="app.icon"
                :accent="app.accent"
                compact
                @select="(icon) => updateAppIcon(app, icon)"
              />
            </div>
            <MySelect
              :model-value="normalizeAccentForIcon(app.icon, app.accent)"
              data-size="sm" class="sm:!w-40 shrink-0"
              @update:model-value="updateAppAccent(app, String($event))"
            >
              <option
                v-for="opt in isLibraryIcon(app.icon) ? LIBRARY_ACCENT_OPTIONS : BUILTIN_ACCENT_OPTIONS"
                :key="opt.value"
                :value="opt.value"
              >
                {{ opt.label }}
              </option>
            </MySelect>
          </div>
        </MyPanel>
      </div>
    </MyCard>
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyCard, MyPanel, MySelect } from '@mingyue-ui/vue'
import { computed, onUnmounted, reactive } from 'vue'
import { RefreshCw, Trash2 } from 'lucide-vue-next'
import { apiClient, type PortalApp } from '@/api/client'
import IconPicker from '@/components/IconPicker.vue'
import { localizeAppTitle, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'
import {
  BUILTIN_ACCENT_OPTIONS,
  LIBRARY_ACCENT_OPTIONS,
  isLibraryIcon,
  normalizeAccentForIcon,
} from '@/utils/icons'

const { t, locale } = useI18n()
const portal = usePortalStore()
const toast = useToastStore()

const status = reactive({
  installed: false,
  format: 'svg',
  count: 0,
  size_bytes: 0,
  last_synced_at: '',
  syncing: false,
  last_error: '',
})

let pollTimer: ReturnType<typeof setInterval> | null = null

const systemApps = computed(() => portal.apps.filter((a) => a.is_system))

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(locale.value, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
}

async function fetchStatus() {
  const { data } = await apiClient.GET('/api/v1/icons/status')
  if (!data) return
  const wasSyncing = status.syncing
  status.installed = data.installed
  status.format = data.format
  status.count = data.count
  status.size_bytes = data.size_bytes
  status.last_synced_at = data.last_synced_at ?? ''
  status.syncing = data.syncing
  status.last_error = data.last_error ?? ''

  if (status.syncing) {
    startPolling()
  } else {
    stopPolling()
    if (wasSyncing && !status.last_error && status.installed) {
      toast.success(t('icons.syncDone', { count: status.count }))
    }
  }
}

let disposed = false
function startPolling() {
  if (disposed || pollTimer) return
  pollTimer = setInterval(() => {
    void fetchStatus()
  }, 1500)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

async function syncLibrary() {
  try {
    const { data, error } = await apiClient.POST('/api/v1/icons/sync')
    if (error) {
      toast.error(t('icons.syncFailed'))
      return
    }
    if (data) {
      status.syncing = data.syncing
      status.last_error = ''
      startPolling()
      toast.info(t('icons.syncStarted'))
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('icons.syncFailed'))
  }
}

async function clearLibrary() {
  if (!(await confirmAction(t('icons.confirmClear')))) return
  try {
    const { data, error } = await apiClient.DELETE('/api/v1/icons')
    if (error) {
      toast.error(t('common.delete'))
      return
    }
    if (data) {
      status.installed = false
      status.count = 0
      status.size_bytes = 0
      status.last_synced_at = ''
      status.last_error = ''
      toast.success(t('icons.cleared'))
    }
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

async function updateAppIcon(app: PortalApp, newIcon: string) {
  if (newIcon === app.icon) return
  try {
    await portal.updateApp(app.id, {
      title: app.title,
      subtitle: app.subtitle,
      url: app.url,
      icon: newIcon,
      accent: normalizeAccentForIcon(newIcon, app.accent),
      category: app.category,
      open_mode: app.open_mode,
      is_home: app.is_home,
      is_dock: app.is_dock,
      sort_order: app.sort_order,
    })
    toast.success(t('icons.appIconUpdated', { title: localizeAppTitle(app) }))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function updateAppAccent(app: PortalApp, newAccent: string) {
  if (newAccent === app.accent) return
  try {
    await portal.updateApp(app.id, {
      title: app.title,
      subtitle: app.subtitle,
      url: app.url,
      icon: app.icon,
      accent: newAccent,
      category: app.category,
      open_mode: app.open_mode,
      is_home: app.is_home,
      is_dock: app.is_dock,
      sort_order: app.sort_order,
    })
    toast.success(t('icons.appIconUpdated', { title: localizeAppTitle(app) }))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

onAppLaunch(fetchStatus)

onUnmounted(() => {
  disposed = true
  stopPolling()
})
</script>
