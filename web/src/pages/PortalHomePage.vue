<template>
  <div class="max-w-6xl mx-auto px-3.5 sm:px-8 pt-4 sm:pt-6 pb-16 sm:pb-28 space-y-5 sm:space-y-8">
    <!-- 顶部状态与快捷操作栏 -->
    <header class="flex items-center justify-between gap-2.5 sm:gap-4">
      <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
        <div
          class="keep-light-text w-9 h-9 rounded-xl bg-gradient-to-br from-sky-400 to-indigo-600 flex items-center justify-center shadow-md shadow-sky-500/20 shrink-0"
        >
          <Moon class="w-4 h-4 text-white" />
        </div>
        <div class="min-w-0">
          <h1 class="text-sm font-semibold text-white tracking-wide truncate">
            {{ portal.settings.title }}
          </h1>
          <p class="text-xs text-zinc-400 truncate">
            {{ portal.settings.greeting || t('home.hello', { name: session.user?.display_name ?? 'Admin' }) }}
            <span v-if="snap?.hostname" class="text-zinc-500 hidden sm:inline">
              · {{ snap.hostname }} ({{ t('home.uptime', { uptime: formatUptime(snap.uptime_sec) }) }})
            </span>
          </p>
        </div>
      </div>

      <div class="flex items-center gap-1.5 sm:gap-2.5 shrink-0">
        <button
          type="button"
          :aria-label="t('home.quickSearch')"
          class="fluent-card rounded-xl p-2 sm:px-3.5 sm:py-1.5 text-xs text-zinc-300 hover:text-white flex items-center gap-2"
          @click="portal.paletteOpen = true"
        >
          <Search class="w-4 h-4 sm:w-3.5 sm:h-3.5 ui-accent-text" />
          <span class="hidden sm:inline">{{ t('home.quickSearch') }}</span>
          <kbd class="hidden sm:inline px-1.5 py-0.5 rounded bg-white/8 text-[10px] text-zinc-400">Ctrl K</kbd>
        </button>

        <LocaleSwitcher persist @change="handleQuickLocale" />

        <NotificationBell />

        <button
          type="button"
          :title="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
          :aria-label="portal.resolvedTheme === 'dark' ? t('home.switchLight') : t('home.switchDark')"
          class="fluent-card rounded-xl p-2 text-zinc-300 hover:text-amber-300 transition-colors"
          @click="handleToggleTheme"
        >
          <Sun v-if="portal.resolvedTheme === 'dark'" class="w-4 h-4" />
          <Moon v-else class="w-4 h-4" />
        </button>

        <button
          type="button"
          :title="t('home.systemSettings')"
          :aria-label="t('home.systemSettings')"
          class="fluent-card rounded-xl p-2 text-zinc-300 hover:text-sky-300 transition-colors"
          @click="router.push('/system/features')"
        >
          <Settings class="w-4 h-4" />
        </button>

        <button
          type="button"
          :title="t('home.logout')"
          class="fluent-card rounded-xl p-2 text-zinc-400 hover:text-rose-300"
          @click="handleLogout"
        >
          <LogOut class="w-4 h-4" />
        </button>
      </div>
    </header>

    <!-- 中心大时钟与日期 -->
    <section class="text-center py-1 sm:py-2 select-none">
      <div
        class="hero-clock-text text-5xl sm:text-7xl font-light tracking-tight bg-gradient-to-b from-white via-zinc-100 to-zinc-400 bg-clip-text text-transparent"
      >
        {{ timeString }}
      </div>
      <p class="text-xs sm:text-sm text-zinc-400 mt-1.5 sm:mt-2 tracking-wide">{{ dateString }}</p>
    </section>

    <!-- 三大实时遥测毛玻璃微件 (SSE 驱动) -->
    <section class="grid grid-cols-1 md:grid-cols-3 gap-3 sm:gap-4">
      <!-- 1. CPU 与系统负载 -->
      <div class="fluent-card rounded-2xl p-5 space-y-3.5 relative overflow-hidden">
        <div
          class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-sky-500/10 blur-2xl pointer-events-none"
        />
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-zinc-400">{{ t('home.cpuLoad') }}</span>
          <Cpu class="w-4 h-4 text-sky-400" />
        </div>
        <div class="flex items-baseline justify-between">
          <div class="text-3xl font-semibold text-white">
            {{ (snap?.cpu_percent ?? 0).toFixed(1) }}<span class="text-base text-sky-300 ml-0.5">%</span>
          </div>
          <span class="text-xs text-zinc-400">{{ t('home.cores', { count: snap?.cpu_cores ?? '-' }) }}</span>
        </div>
        <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
          <div
            class="h-full rounded-full bg-gradient-to-r from-sky-400 to-cyan-300 transition-all duration-500"
            :style="{ width: `${Math.min(100, snap?.cpu_percent ?? 0)}%` }"
          />
        </div>
        <SparklineChart
          v-if="cpuSeries.length > 1"
          :values="cpuSeries"
          :max="100"
          color="#38bdf8"
          :height="32"
        />
        <div class="flex items-center justify-between text-[11px] text-zinc-400">
          <span>{{ t('home.arch', { os: snap?.os ?? 'linux', arch: snap?.arch ?? 'amd64' }) }}</span>
          <span v-if="snap && (snap.load1 > 0 || snap.os === 'linux')">
            Load: {{ snap.load1 }} / {{ snap.load5 }} / {{ snap.load15 }}
          </span>
        </div>
      </div>

      <!-- 2. 内存与主存储池 -->
      <div class="fluent-card rounded-2xl p-5 space-y-3 relative overflow-hidden">
        <div
          class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-violet-500/10 blur-2xl pointer-events-none"
        />
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-zinc-400">{{ t('home.memStorage') }}</span>
          <HardDrive class="w-4 h-4 text-violet-400" />
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs">
            <span class="text-zinc-300">{{ t('home.memory', { percent: (snap?.mem_percent ?? 0).toFixed(0) }) }}</span>
            <span class="text-zinc-400">
              {{ formatBytes(snap?.mem_used) }} / {{ formatBytes(snap?.mem_total) }}
            </span>
          </div>
          <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
            <div
              class="h-full rounded-full bg-gradient-to-r from-violet-400 to-fuchsia-400 transition-all duration-500"
              :style="{ width: `${Math.min(100, snap?.mem_percent ?? 0)}%` }"
            />
          </div>
        </div>

        <div class="space-y-1.5 pt-1">
          <div class="flex items-center justify-between text-xs">
            <span class="text-zinc-300">
              {{ t('home.disk', { mount: snap?.disk_mount ?? '/', percent: (snap?.disk_percent ?? 0).toFixed(0) }) }}
            </span>
            <span class="text-zinc-400">
              {{ formatBytes(snap?.disk_used) }} / {{ formatBytes(snap?.disk_total) }}
            </span>
          </div>
          <div class="h-1.5 w-full rounded-full bg-white/8 overflow-hidden">
            <div
              class="h-full rounded-full bg-gradient-to-r from-emerald-400 to-teal-300 transition-all duration-500"
              :style="{ width: `${Math.min(100, snap?.disk_percent ?? 0)}%` }"
            />
          </div>
        </div>
        <SparklineChart
          v-if="memSeries.length > 1"
          :values="memSeries"
          :max="100"
          color="#a78bfa"
          :height="28"
        />
      </div>

      <!-- 3. 实时上下行网络吞吐 -->
      <div class="fluent-card rounded-2xl p-5 flex flex-col justify-between relative overflow-hidden">
        <div
          class="absolute -right-8 -top-8 w-28 h-28 rounded-full bg-emerald-500/10 blur-2xl pointer-events-none"
        />
        <div class="flex items-center justify-between">
          <span class="text-xs font-medium text-zinc-400">{{ t('home.network') }}</span>
          <Activity class="w-4 h-4 text-emerald-400" />
        </div>

        <div class="grid grid-cols-2 gap-3 py-1">
          <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
            <div class="flex items-center gap-1 text-[11px] text-emerald-400">
              <ArrowDown class="w-3.5 h-3.5" />
              <span>{{ t('home.rxSpeed') }}</span>
            </div>
            <div class="mt-1 text-xl font-semibold text-white">
              {{ rxSpeed.value }}
              <span class="text-xs font-normal text-zinc-400">{{ rxSpeed.unit }}</span>
            </div>
          </div>

          <div class="rounded-xl bg-black/25 border border-white/6 px-3 py-2.5">
            <div class="flex items-center gap-1 text-[11px] text-sky-400">
              <ArrowUp class="w-3.5 h-3.5" />
              <span>{{ t('home.txSpeed') }}</span>
            </div>
            <div class="mt-1 text-xl font-semibold text-white">
              {{ txSpeed.value }}
              <span class="text-xs font-normal text-zinc-400">{{ txSpeed.unit }}</span>
            </div>
          </div>
        </div>

        <SparklineChart
          v-if="netRxSeries.length > 1"
          :values="netRxSeries"
          :secondary="netTxSeries"
          color="#34d399"
          secondary-color="#38bdf8"
          :height="28"
        />

        <div class="flex items-center justify-between text-[11px] text-zinc-400">
          <span>{{ t('home.rxTotal', { bytes: formatBytes(snap?.net_rx_total) }) }}</span>
          <span>{{ t('home.txTotal', { bytes: formatBytes(snap?.net_tx_total) }) }}</span>
        </div>
      </div>
    </section>

    <!-- 自建应用与工作台快捷面板 -->
    <section class="space-y-3.5 sm:space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-2.5 sm:gap-3">
        <div class="flex items-center gap-2 overflow-x-auto no-scrollbar py-1 px-0.5 max-w-full">
          <button
            type="button"
            class="ui-pill"
            :class="activeCategory === 'ALL' ? 'ui-pill-active' : ''"
            @click="activeCategory = 'ALL'"
          >
            {{ t('home.allApps', { count: portal.apps.length }) }}
          </button>
          <button
            v-for="cat in portal.categories"
            :key="cat"
            type="button"
            class="ui-pill"
            :class="activeCategory === cat ? 'ui-pill-active' : ''"
            @click="activeCategory = cat"
          >
            {{ localizeCategory(cat) }}
          </button>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            :class="manageMode ? 'btn-soft' : 'btn-secondary'"
            @click="manageMode = !manageMode"
          >
            {{ manageMode ? t('home.doneManage') : t('home.manageCards') }}
          </button>

          <button
            type="button"
            class="btn-primary"
            @click="openCreateModal"
          >
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('home.addShortcut') }}</span>
          </button>
        </div>
      </div>

      <!-- 整理模式拖拽提示条 -->
      <div
        v-if="manageMode"
        class="flex items-center justify-between gap-3 rounded-xl bg-amber-500/10 border border-amber-400/25 px-3.5 py-2 text-xs text-amber-200/90"
      >
        <div class="flex items-center gap-2">
          <GripVertical class="w-3.5 h-3.5 text-amber-300 shrink-0" />
          <span>{{ t('home.dragHint') }}</span>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-2.5 sm:gap-3.5">
        <div
          v-for="app in visibleApps"
          :key="app.id"
          :draggable="manageMode && !portal.isMobile"
          class="group relative fluent-card fluent-card-hover rounded-2xl p-3.5 sm:p-4 flex flex-col items-center text-center gap-2.5 sm:gap-3 select-none transition-all duration-150"
          :class="[
            manageMode ? 'cursor-grab active:cursor-grabbing ring-1 ring-white/10' : 'cursor-pointer',
            draggingId === app.id ? 'opacity-45 scale-95 ring-2 ring-sky-400/60' : '',
            dragOverId === app.id && draggingId !== app.id ? 'ring-2 ring-sky-400/70 scale-[1.02]' : '',
          ]"
          @click="handleCardClick(app)"
          @dragstart="onCardDragStart($event, app)"
          @dragover.prevent="onCardDragOver($event, app)"
          @drop.prevent="onCardDrop"
          @dragend="onCardDragEnd"
        >
          <!-- 整理模式拖拽把手提示 -->
          <div
            v-if="manageMode"
            class="absolute top-2.5 left-2.5 text-zinc-400/80 pointer-events-none"
            aria-hidden="true"
          >
            <GripVertical class="w-3.5 h-3.5" />
          </div>

          <AppIcon :icon="app.icon" :accent="app.accent" size="md" />
          <div class="w-full space-y-0.5">
            <div class="text-sm font-medium text-white truncate">{{ localizeAppTitle(app) }}</div>
            <div class="text-[11px] text-zinc-400 truncate">
              {{ localizeAppSubtitle(app) }}
            </div>
          </div>

          <!-- 编辑/删除悬浮按钮 -->
          <div
            v-if="manageMode"
            class="absolute top-2 right-2 flex items-center gap-1"
            draggable="false"
            @mousedown.stop
            @click.stop
          >
            <button
              type="button"
              :title="t('common.edit')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-lg bg-black/65 hover:bg-blue-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="openEditModal(app)"
            >
              <Pencil class="w-3 h-3" />
            </button>
            <button
              type="button"
              :title="t('common.delete')"
              draggable="false"
              class="keep-light-text p-1.5 rounded-lg bg-black/65 hover:bg-rose-600 text-zinc-100 hover:text-white text-xs transition-colors"
              @click="removeApp(app)"
            >
              <Trash2 class="w-3 h-3" />
            </button>
          </div>
        </div>

        <!-- 添加新应用占位卡片 -->
        <button
          type="button"
          class="fluent-card fluent-card-hover rounded-2xl p-4 flex flex-col items-center justify-center text-center gap-2.5 border-dashed border-white/15 text-zinc-400 hover:text-sky-300 min-h-[132px]"
          @click="openCreateModal"
        >
          <div
            class="w-11 h-11 rounded-2xl bg-white/6 flex items-center justify-center border border-white/10"
          >
            <Plus class="w-5 h-5" />
          </div>
          <span class="text-xs font-medium">{{ t('home.addCardTile') }}</span>
        </button>
      </div>
    </section>

    <AppFormModal
      :open="modalOpen"
      :editing-app="editingApp"
      @close="modalOpen = false"
      @save="saveApp"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  Activity,
  ArrowDown,
  ArrowUp,
  Cpu,
  GripVertical,
  HardDrive,
  LogOut,
  Moon,
  Pencil,
  Plus,
  Search,
  Settings,
  Sun,
  Trash2,
} from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import type { PortalApp, PortalAppInput } from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import AppIcon from '@/components/AppIcon.vue'
import LocaleSwitcher from '@/components/LocaleSwitcher.vue'
import NotificationBell from '@/components/NotificationBell.vue'
import SparklineChart from '@/components/SparklineChart.vue'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, useI18n, type Locale } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes, formatSpeed, formatUptime } from '@/utils/format'

const { t, locale } = useI18n()
const router = useRouter()
const session = useSessionStore()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const activeCategory = ref('ALL')
const manageMode = ref(false)
const modalOpen = ref(false)
const editingApp = ref<PortalApp | null>(null)
const now = ref(new Date())

// 拖拽排序状态
const draggingId = ref<number | null>(null)
const dragOverId = ref<number | null>(null)
const dragDirty = ref(false)
const justDragged = ref(false)
let preDragDesktopIds: number[] = []

let clockTimer: ReturnType<typeof setInterval> | null = null

const snap = computed(() => telemetry.snapshot)
const cpuSeries = computed(() => telemetry.history.map((p) => p.cpu_percent))
const memSeries = computed(() => telemetry.history.map((p) => p.mem_percent))
const netRxSeries = computed(() => telemetry.history.map((p) => p.net_rx))
const netTxSeries = computed(() => telemetry.history.map((p) => p.net_tx))
const rxSpeed = computed(() => formatSpeed(snap.value?.net_rx_bytes_per_sec))
const txSpeed = computed(() => formatSpeed(snap.value?.net_tx_bytes_per_sec))

const timeString = computed(() => {
  return now.value.toLocaleTimeString(locale.value, {
    hour12: !portal.settings.clock_24h,
    hour: '2-digit',
    minute: '2-digit',
  })
})

const dateString = computed(() => {
  return now.value.toLocaleDateString(locale.value, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long',
  })
})

const visibleApps = computed(() => {
  if (activeCategory.value === 'ALL') return portal.apps
  return portal.apps.filter((a) => a.category === activeCategory.value)
})

function handleCardClick(app: PortalApp) {
  if (justDragged.value) return
  if (manageMode.value) {
    openEditModal(app)
    return
  }
  portal.launchApp(app, router)
}

function onCardDragStart(e: DragEvent, app: PortalApp) {
  if (!manageMode.value) return
  draggingId.value = app.id
  dragOverId.value = app.id
  dragDirty.value = false
  preDragDesktopIds = portal.apps.map((a) => a.id)
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(app.id))
  }
}

function onCardDragOver(e: DragEvent, target: PortalApp) {
  if (!manageMode.value || draggingId.value === null) return
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = 'move'
  }
  dragOverId.value = target.id
  if (draggingId.value === target.id) return

  const visibleIds = visibleApps.value.map((a) => a.id)
  const fromIdx = visibleIds.indexOf(draggingId.value)
  const toIdx = visibleIds.indexOf(target.id)
  if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return

  const nextVisibleIds = visibleIds.slice()
  const [moved] = nextVisibleIds.splice(fromIdx, 1)
  if (moved === undefined) return
  nextVisibleIds.splice(toIdx, 0, moved)

  // 将可见子集的新顺序映射回完整列表的原槽位，避免影响其他分类卡片相对顺序
  const visibleSet = new Set(visibleIds)
  let ptr = 0
  const nextFullIds = portal.apps.map((a) => (visibleSet.has(a.id) ? (nextVisibleIds[ptr++] ?? a.id) : a.id))

  portal.applyLocalOrder('desktop', nextFullIds)
  dragDirty.value = true
}

async function persistDesktopOrder() {
  if (!dragDirty.value) return
  dragDirty.value = false
  const orderedIds = portal.apps.map((a) => a.id)
  try {
    await portal.reorderApps('desktop', orderedIds)
    toast.success(t('home.orderSaved'))
  } catch (err) {
    if (preDragDesktopIds.length > 0) {
      portal.applyLocalOrder('desktop', preDragDesktopIds)
    }
    toast.error(err instanceof Error ? err.message : t('home.orderFailed'))
  }
}

function onCardDrop() {
  void persistDesktopOrder()
}

function onCardDragEnd() {
  if (dragDirty.value) {
    void persistDesktopOrder()
  }
  draggingId.value = null
  dragOverId.value = null
  preDragDesktopIds = []
  justDragged.value = true
  window.setTimeout(() => {
    justDragged.value = false
  }, 150)
}

function openCreateModal() {
  editingApp.value = null
  modalOpen.value = true
}

function openEditModal(app: PortalApp) {
  editingApp.value = app
  modalOpen.value = true
}

async function saveApp(payload: PortalAppInput) {
  try {
    if (editingApp.value) {
      await portal.updateApp(editingApp.value.id, payload)
      toast.success(t('home.shortcutUpdated'))
    } else {
      await portal.createApp(payload)
      toast.success(t('home.shortcutAdded'))
    }
    modalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.save'))
  }
}

async function removeApp(app: PortalApp) {
  if (!window.confirm(t('home.confirmRemove', { title: localizeAppTitle(app) }))) return
  try {
    await portal.deleteApp(app.id)
    toast.success(t('home.shortcutRemoved'))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('common.delete'))
  }
}

async function handleToggleTheme() {
  try {
    await portal.toggleQuickTheme()
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('home.themeFailed'))
  }
}

async function handleQuickLocale(next: Locale) {
  try {
    await portal.setQuickLocale(next)
  } catch (err) {
    toast.error(err instanceof Error ? err.message : 'Failed to switch language')
  }
}

async function handleLogout() {
  await session.logout()
  router.replace('/login')
}

onMounted(() => {
  clockTimer = setInterval(() => {
    now.value = new Date()
  }, 1000)
})

onUnmounted(() => {
  if (clockTimer) clearInterval(clockTimer)
})
</script>
