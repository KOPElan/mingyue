<template>
  <div ref="rootRef" class="relative">
    <button
      type="button"
      :title="t('notify.title')"
      :aria-label="t('notify.title')"
      class="fluent-card rounded-xl p-2 text-zinc-300 hover:text-white transition-colors relative"
      @click="toggleOpen"
    >
      <Bell class="w-4 h-4" />
      <span
        v-if="telemetry.unreadNotifications > 0"
        class="keep-light-text absolute -top-1 -right-1 min-w-[17px] h-[17px] px-1 rounded-full bg-rose-500 text-white text-[10px] font-semibold flex items-center justify-center shadow-sm"
      >
        {{ telemetry.unreadNotifications > 99 ? '99+' : telemetry.unreadNotifications }}
      </span>
    </button>

    <div
      v-if="open"
      class="fluent-acrylic absolute right-0 mt-2 w-80 sm:w-96 max-w-[calc(100vw-24px)] rounded-2xl shadow-2xl border border-white/12 z-50 overflow-hidden"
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
          :key="item.id"
          class="px-4 py-3 space-y-1 transition-colors"
          :class="item.read ? 'opacity-70' : 'bg-white/4'"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <span class="w-2 h-2 rounded-full shrink-0" :class="levelDotClass(item.level)" />
              <span class="text-xs font-semibold text-white truncate">{{ item.title }}</span>
            </div>
            <span class="text-[10px] text-zinc-500 shrink-0 font-mono">
              {{ formatShortTime(item.created_at) }}
            </span>
          </div>
          <p v-if="item.message" class="text-[11px] text-zinc-300 leading-relaxed whitespace-pre-line pl-4">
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
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Bell } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'

const { t } = useI18n()
const router = useRouter()
const telemetry = useTelemetryStore()

const open = ref(false)
const rootRef = ref<HTMLElement | null>(null)

function toggleOpen() {
  open.value = !open.value
  if (open.value) {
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

function openAlertSettings() {
  open.value = false
  void router.push('/system/apps')
}

function onDocClick(ev: MouseEvent) {
  if (!open.value || !rootRef.value) return
  if (!rootRef.value.contains(ev.target as Node)) {
    open.value = false
  }
}

onMounted(() => {
  void telemetry.fetchNotifications()
  document.addEventListener('click', onDocClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', onDocClick)
})
</script>
