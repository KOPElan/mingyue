<template>
  <MyNotificationBell
    :items="mappedItems"
    :compact="compact"
    :unread-count="telemetry.unreadNotifications"
    :title="t('notify.title')"
    :empty-text="t('notify.empty')"
    :mark-all-label="t('notify.markAllRead')"
    :clear-label="t('notify.clearAll')"
    :variant="variant === 'glass' ? 'ghost' : 'secondary'"
    @open-change="onOpenChange"
    @select="onSelectItem"
    @mark-all-read="telemetry.markAllNotificationsRead()"
    @clear="telemetry.clearNotifications(false)"
  >
    <template #icon>
      <Bell :class="compact ? 'w-3.5 h-3.5' : 'w-4 h-4'" />
    </template>
    <template #footer="{ close }">
      <span class="text-zinc-500 text-[11px]">{{ t('notify.footerHint') }}</span>
      <button
        type="button"
        class="text-sky-300 hover:underline font-medium"
        @click="openAlertSettings(close)"
      >
        {{ t('notify.configAlerts') }}
      </button>
    </template>
  </MyNotificationBell>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { Bell } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { MyNotificationBell, type MyNotificationItem, type MyNotificationLevel } from '@mingyue-ui/vue'
import type { NotificationItem } from '@/api/client'
import { useI18n } from '@/i18n'
import { parseAppTarget, useAppNavigation } from '@/composables/useAppNavigation'
import { useTelemetryStore } from '@/stores/telemetry'

withDefaults(
  defineProps<{
    variant?: 'bar' | 'glass'
    compact?: boolean
  }>(),
  { variant: 'bar', compact: false },
)

const { t } = useI18n()
const { openAppTarget } = useAppNavigation()
const router = useRouter()
const telemetry = useTelemetryStore()

function mapLevel(level: string): MyNotificationLevel {
  switch (level) {
    case 'error':
      return 'danger'
    case 'warning':
      return 'warning'
    case 'success':
      return 'success'
    default:
      return 'info'
  }
}

function formatShortTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
}

function resolveNotificationLink(item: NotificationItem): string {
  const direct = item.link?.trim()
  if (direct) return parseAppTarget(direct) ? direct : ''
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

const rawMap = computed(() => {
  const map = new Map<string, NotificationItem>()
  for (const item of telemetry.notifications) {
    map.set(`${item.source}-${item.id}`, item)
  }
  return map
})

const mappedItems = computed<MyNotificationItem[]>(() =>
  telemetry.notifications.map((item) => ({
    id: `${item.source}-${item.id}`,
    title: item.title,
    message: item.source === 'anydrop' ? t('notify.anydropMessage') : item.message,
    time: formatShortTime(item.created_at),
    level: mapLevel(item.level),
    read: item.read,
    clickable: Boolean(resolveNotificationLink(item)),
  })),
)

function onOpenChange(isOpen: boolean) {
  if (isOpen) {
    void telemetry.fetchNotifications()
  }
}

function onSelectItem(mapped: MyNotificationItem) {
  const item = rawMap.value.get(String(mapped.id))
  if (!item) return
  void telemetry.markNotificationRead(item)
  const target = resolveNotificationLink(item)
  if (target) openAppTarget(target)
}

function openAlertSettings(close: () => void) {
  close()
  void router.push('/system/apps')
}

onMounted(() => {
  void telemetry.fetchNotifications()
})
</script>
