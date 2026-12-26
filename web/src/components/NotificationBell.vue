<template>
  <div ref="rootRef" class="relative">
    <button
      v-if="variant === 'glass'"
      v-liquid-glass
      type="button"
      :title="t('notify.title')"
      :aria-label="t('notify.title')"
      class="liquid-glass liquid-btn w-9 h-9 text-zinc-300 hover:text-white relative"
      @click="toggleOpen"
    >
      <Bell class="w-4 h-4" />
      <span
        v-if="telemetry.unreadNotifications > 0"
        class="keep-light-text pointer-events-none absolute top-0.5 right-0.5 min-w-[14px] h-[14px] px-1 rounded-full bg-rose-500 text-white text-[9px] leading-none font-bold tabular-nums flex items-center justify-center shadow-sm"
      >
        {{ telemetry.unreadNotifications > 99 ? '99+' : telemetry.unreadNotifications }}
      </span>
    </button>
    <button
      v-else
      type="button"
      :title="t('notify.title')"
      :aria-label="t('notify.title')"
      class="btn-secondary btn-icon-sm relative"
      :class="compact ? '!w-7 !h-7' : ''"
      @click="toggleOpen"
    >
      <Bell :class="compact ? 'w-3.5 h-3.5' : 'w-4 h-4'" />
      <span
        v-if="telemetry.unreadNotifications > 0"
        class="keep-light-text pointer-events-none absolute min-w-[14px] h-[14px] rounded-full bg-rose-500 text-white text-[9px] leading-none font-bold tabular-nums flex items-center justify-center shadow-sm"
        :class="compact ? 'top-0 right-0 px-0.5' : 'top-0.5 right-0.5 px-1'"
      >
        {{ telemetry.unreadNotifications > 99 ? '99+' : telemetry.unreadNotifications }}
      </span>
    </button>

    <Teleport to="body">
      <div
        v-if="open"
        ref="panelRef"
        v-liquid-glass
        class="liquid-glass liquid-glass-popover fixed w-80 sm:w-96 max-w-[calc(100vw-24px)] rounded-2xl z-50 overflow-hidden"
        :style="panelStyle"
      >
        <div class="px-4 py-3 border-b border-white/10 flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span class="text-sm font-semibold text-white">{{ t('notify.title') }}</span>
            <span
              v-if="telemetry.unreadNotifications > 0"
              class="px-2 py-0.5 rounded-full text-[10px] bg-rose-500/15 text-rose-300 font-medium"
            >
              {{ telemetry.unreadNotifications }}
            </span>
          </div>

          <div class="flex items-center gap-1">
            <button
              v-if="telemetry.unreadNotifications > 0"
              type="button"
              class="btn-ghost btn-xs"
              @click="telemetry.markAllNotificationsRead()"
            >
              {{ t('notify.markAllRead') }}
            </button>
            <button
              v-if="telemetry.notifications.length > 0"
              type="button"
              class="btn-ghost btn-xs"
              @click="telemetry.clearNotifications(false)"
            >
              {{ t('notify.clearAll') }}
            </button>
          </div>
        </div>

        <div class="max-h-80 overflow-y-auto divide-y divide-white/6">
          <div v-if="telemetry.notifications.length === 0" class="py-10 text-center text-xs text-zinc-500">
            {{ t('notify.empty') }}
          </div>

          <div
            v-for="item in telemetry.notifications"
            :key="`${item.source}-${item.id}`"
            class="px-4 py-3 space-y-1 transition-colors"
            :class="[
              item.read ? 'opacity-70' : 'bg-white/4',
              resolveNotificationLink(item) ? 'cursor-pointer hover:bg-white/8' : '',
            ]"
            :role="resolveNotificationLink(item) ? 'button' : undefined"
            :tabindex="resolveNotificationLink(item) ? 0 : undefined"
            @click="handleItemClick(item)"
            @keydown.enter="handleItemClick(item)"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" :class="levelDotClass(item.level)" />
                <span class="text-xs font-semibold text-white truncate">{{ item.title }}</span>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <span class="text-[10px] text-zinc-500 font-mono">
                  {{ formatShortTime(item.created_at) }}
                </span>
                <ChevronRight v-if="resolveNotificationLink(item)" class="w-3.5 h-3.5 text-zinc-500" />
              </div>
            </div>
            <p v-if="item.message" class="text-[11px] text-zinc-300 leading-relaxed line-clamp-2 break-all pl-4">
              {{ item.message }}
            </p>
          </div>
        </div>

        <div class="px-4 py-2.5 border-t border-white/10 flex items-center justify-between text-xs">
          <span class="text-zinc-500 text-[11px]">{{ t('notify.footerHint') }}</span>
          <button
            type="button"
            class="text-sky-300 hover:underline font-medium"
            @click="openAlertSettings"
          >
            {{ t('notify.configAlerts') }}
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { Bell, ChevronRight } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import type { NotificationItem } from '@/api/client'
import { useI18n } from '@/i18n'
import { useAgentsWorkspaceStore } from '@/stores/agentsWorkspace'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { normalizeCoreAppPath } from '@/utils/coreApps'

const props = withDefaults(
  defineProps<{
    variant?: 'bar' | 'glass'
    compact?: boolean
  }>(),
  { variant: 'bar', compact: false },
)
void props

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const portal = usePortalStore()
const agentsWorkspace = useAgentsWorkspaceStore()
const telemetry = useTelemetryStore()

const open = ref(false)
const rootRef = ref<HTMLElement | null>(null)
const panelRef = ref<HTMLElement | null>(null)
const panelStyle = reactive({ top: '60px', right: '16px' })

function updatePanelPos() {
  if (!rootRef.value) return
  const r = rootRef.value.getBoundingClientRect()
  panelStyle.top = `${Math.round(r.bottom + 10)}px`
  panelStyle.right = `${Math.max(12, Math.round(window.innerWidth - r.right))}px`
}

function toggleOpen() {
  open.value = !open.value
  if (open.value) {
    updatePanelPos()
    void telemetry.fetchNotifications()
  }
}

function levelDotClass(level: string): string {
  switch (level) {
    case 'error':
      return 'bg-rose-400'
    case 'warning':
      return 'bg-amber-400'
    case 'success':
      return 'bg-emerald-400'
    default:
      return 'bg-sky-400'
  }
}

function formatShortTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function resolveNotificationLink(item: NotificationItem): string {
  const direct = item.link?.trim()
  if (direct && direct.startsWith('/')) {
    return direct
  }
  const cat = (item.category || '').toLowerCase()
  const src = (item.source || '').toLowerCase()
  if (cat === 'agent' || src === 'agents') return '/apps/agents'
  if (cat === 'cron' || src === 'cron') return '/apps/cron'
  if (cat === 'anydrop' || src === 'anydrop') return '/apps/anydrop'
  if (cat === 'storage' || cat === 'disk') return '/apps/disks'
  if (cat === 'docker') return '/apps/docker'
  if (cat === 'system' || src === 'monitor') return '/apps/ops'
  return ''
}

function handleItemClick(item: NotificationItem) {
  void telemetry.markNotificationRead(item)
  const target = resolveNotificationLink(item)
  if (!target) return
  open.value = false

  const url = new URL(target, window.location.origin)
  if (url.pathname === '/apps/agents') {
    const taskId = Number(url.searchParams.get('task') || 0)
    if (taskId > 0) {
      agentsWorkspace.setActiveTask(taskId)
    }
  }

  const corePath = normalizeCoreAppPath(url.pathname)
  if (corePath && !portal.isMobile && portal.settings.app_launch_mode !== 'fullscreen' && !route.path.startsWith('/apps/')) {
    portal.openModalApp(corePath)
    return
  }
  portal.closeModalApp()
  void router.push(target)
}

function openAlertSettings() {
  open.value = false
  void router.push('/system/apps')
}

function onDocClick(ev: MouseEvent) {
  if (!open.value) return
  const target = ev.target as Node
  const insideRoot = rootRef.value?.contains(target)
  const insidePanel = panelRef.value?.contains(target)
  if (!insideRoot && !insidePanel) {
    open.value = false
  }
}

function onKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Escape' && open.value) {
    open.value = false
  }
}

function onWinViewportChange() {
  if (open.value) {
    updatePanelPos()
  }
}

onMounted(() => {
  void telemetry.fetchNotifications()
  document.addEventListener('click', onDocClick)
  document.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', onWinViewportChange, { passive: true })
  window.addEventListener('scroll', onWinViewportChange, { passive: true, capture: true })
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
  document.removeEventListener('keydown', onKeydown)
  window.removeEventListener('resize', onWinViewportChange)
  window.removeEventListener('scroll', onWinViewportChange, true)
})
</script>
