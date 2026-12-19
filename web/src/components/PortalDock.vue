<template>
  <div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-40 px-3">
    <!-- 拖出 Dock 区域外时的红色移除确认气泡 -->
    <Transition
      enter-active-class="transition duration-150 ease-out"
      enter-from-class="opacity-0 translate-y-2 scale-95"
      enter-to-class="opacity-100 translate-y-0 scale-100"
      leave-active-class="transition duration-100 ease-in"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 translate-y-1 scale-95"
    >
      <div
        v-if="draggingId !== null && dragOutside"
        class="absolute -top-14 left-1/2 -translate-x-1/2 pointer-events-none whitespace-nowrap"
      >
        <div
          class="keep-light-text px-3.5 py-2 rounded-xl bg-rose-950/92 backdrop-blur-xl border border-rose-400/45 shadow-2xl shadow-rose-950/60 text-xs font-medium text-rose-100 inline-flex items-center gap-2"
        >
          <Trash2 class="w-3.5 h-3.5 text-rose-300" />
          <span>松开鼠标将「{{ draggingTitle }}」移出 Dock 栏</span>
        </div>
      </div>
    </Transition>

    <nav
      ref="dockNavRef"
      aria-label="明月快捷 Dock"
      class="fluent-dock rounded-2xl px-3 pt-2 pb-1.5 flex items-center gap-2 max-w-[92vw] overflow-x-auto transition-colors duration-150"
      :class="draggingId !== null && dragOutside ? 'ring-1 ring-rose-400/45' : ''"
      @scroll="hideTooltip"
    >
      <!-- 门户桌面主页按钮（与所有应用图标统一外框 px-1 pt-1 pb-3，水平严格对齐、底部光点留足间距） -->
      <button
        type="button"
        aria-label="个人门户桌面"
        class="group relative flex items-center justify-center px-1 pt-1 pb-3 rounded-xl bg-transparent shrink-0"
        @mouseenter="scheduleTooltip($event, '个人门户桌面')"
        @focus="scheduleTooltip($event, '个人门户桌面')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="goHome"
      >
        <span
          class="flex items-center justify-center w-9 h-9 rounded-xl transition-all duration-150 ease-out group-hover:-translate-y-1.5 group-hover:bg-white/12 pointer-events-none"
          :class="route.path === '/' && !portal.activeModalAppPath ? 'bg-white/12 ring-1 ring-sky-400/45' : 'bg-white/6'"
        >
          <Home class="w-4 h-4 text-sky-300" />
        </span>
        <span
          v-if="route.path === '/' && !portal.activeModalAppPath"
          class="absolute bottom-0.5 left-1/2 -translate-x-1/2 w-1.5 h-1.5 rounded-full bg-sky-400 shadow-[0_0_8px_#38bdf8] pointer-events-none"
        />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 mb-2 shrink-0" />

      <!-- 固定的 Dock 应用项（左右拖动排序 · 拖到 Dock 区域外松手移出 · 上浮到位后显示标题） -->
      <button
        v-for="item in portal.dockApps"
        :key="item.id"
        type="button"
        draggable="true"
        :aria-label="item.title"
        class="group relative flex items-center justify-center px-1 pt-1 pb-3 rounded-xl bg-transparent select-none shrink-0 cursor-pointer active:cursor-grabbing"
        :class="[
          draggingId === item.id
            ? dragOutside
              ? 'opacity-30 scale-75'
              : 'opacity-40 scale-90'
            : '',
        ]"
        @mouseenter="scheduleTooltip($event, item.title)"
        @focus="scheduleTooltip($event, item.title)"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="openApp(item)"
        @dragstart="onDockDragStart($event, item)"
        @dragover.prevent="onDockDragOver($event, item)"
        @drop.prevent="onDockDrop"
        @dragend="onDockDragEnd"
      >
        <span
          class="block rounded-xl transition-transform duration-150 ease-out pointer-events-none"
          :class="[
            draggingId === item.id ? '' : 'group-hover:-translate-y-1.5',
            dragOverId === item.id && draggingId !== item.id && !dragOutside
              ? 'ring-2 ring-sky-400/80 scale-105'
              : '',
            draggingId === item.id && dragOutside ? 'ring-2 ring-rose-400/75' : '',
          ]"
        >
          <AppIcon :icon="item.icon" :accent="item.accent" size="sm" />
        </span>
        <!-- 活跃应用底部晴空蓝光点指示（位于图标下方，留足间距绝不重叠） -->
        <span
          v-if="isItemActive(item) && draggingId !== item.id"
          class="absolute bottom-0.5 left-1/2 -translate-x-1/2 w-1.5 h-1.5 rounded-full bg-sky-400 shadow-[0_0_8px_#38bdf8] pointer-events-none"
        />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 mb-2 shrink-0" />

      <!-- 全局搜索唤醒 (Ctrl+K) -->
      <button
        type="button"
        aria-label="快速搜索 (Ctrl + K)"
        class="group relative flex items-center justify-center px-1 pt-1 pb-3 rounded-xl bg-transparent text-zinc-300 hover:text-white shrink-0"
        @mouseenter="scheduleTooltip($event, '快速搜索 (Ctrl + K)')"
        @focus="scheduleTooltip($event, '快速搜索 (Ctrl + K)')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="portal.paletteOpen = true"
      >
        <span class="flex items-center justify-center w-9 h-9 rounded-xl transition-all duration-150 ease-out group-hover:-translate-y-1.5 group-hover:bg-white/12 pointer-events-none">
          <Search class="w-4 h-4" />
        </span>
      </button>

      <!-- 实时连接指示灯 -->
      <div
        class="flex items-center gap-1.5 pl-2 pr-1 mb-2 text-[11px] text-zinc-400 select-none shrink-0"
        :title="telemetry.sseConnected ? 'SSE 实时事件总线已连接' : '实时事件流重连中'"
      >
        <span
          class="w-2 h-2 rounded-full"
          :class="telemetry.sseConnected ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-amber-400'"
        />
        <span class="hidden sm:inline">{{ telemetry.sseConnected ? '实时' : '同步中' }}</span>
      </div>
    </nav>

    <!-- 上方毛玻璃悬浮标题（Teleport 至 body，避免被 Dock 横向滚动容器裁剪；仅纯淡入，不发生位移） -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition-opacity duration-150 ease-out"
        enter-from-class="opacity-0"
        enter-to-class="opacity-100"
        leave-active-class="transition-opacity duration-100 ease-in"
        leave-from-class="opacity-100"
        leave-to-class="opacity-0"
      >
        <div
          v-if="tooltip.visible && draggingId === null"
          class="fixed z-50 pointer-events-none -translate-x-1/2 -translate-y-full"
          :style="{ left: `${tooltip.x}px`, top: `${tooltip.y}px` }"
        >
          <div
            class="relative px-3 py-1.5 rounded-xl bg-[#0d1018]/92 backdrop-blur-xl border border-white/15 shadow-xl shadow-black/50 text-xs font-medium text-white whitespace-nowrap"
          >
            {{ tooltip.label }}
            <span
              class="absolute left-1/2 -bottom-1 -translate-x-1/2 w-2 h-2 rotate-45 bg-[#0d1018]/92 border-r border-b border-white/15"
            />
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onUnmounted, reactive, ref, watch } from 'vue'
import { Home, Search, Trash2 } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import type { PortalApp } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { normalizeCoreAppPath } from '@/utils/coreApps'

const router = useRouter()
const route = useRoute()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const dockNavRef = ref<HTMLElement | null>(null)

// 上方悬浮标题状态（等待图标 150ms 上浮到位后再显示，且锚定静止按钮坐标，绝不抖动）
const tooltip = reactive({
  visible: false,
  label: '',
  x: 0,
  y: 0,
})
let tooltipTimer: ReturnType<typeof setTimeout> | null = null

// Dock 拖拽排序 & 拖出移除状态
const draggingId = ref<number | null>(null)
const draggingTitle = ref('')
const dragOverId = ref<number | null>(null)
const dragOutside = ref(false)
const dragDirty = ref(false)
const justDragged = ref(false)
let draggingAppSnapshot: PortalApp | null = null
let preDragDockIds: number[] = []

const OUTSIDE_MARGIN_PX = 36

function clearTooltipTimer() {
  if (tooltipTimer !== null) {
    clearTimeout(tooltipTimer)
    tooltipTimer = null
  }
}

function scheduleTooltip(e: Event, label: string) {
  if (draggingId.value !== null) return
  const el = e.currentTarget as HTMLElement | null
  if (!el) return
  clearTooltipTimer()
  tooltip.visible = false

  const rect = el.getBoundingClientRect()
  const nextX = rect.left + rect.width / 2
  const nextY = rect.top - 14

  tooltipTimer = setTimeout(() => {
    if (draggingId.value !== null) return
    tooltip.label = label
    tooltip.x = nextX
    tooltip.y = nextY
    tooltip.visible = true
    tooltipTimer = null
  }, 160)
}

function hideTooltip() {
  clearTooltipTimer()
  tooltip.visible = false
}

watch(
  () => route.fullPath,
  () => {
    hideTooltip()
  },
)

function detachWindowDragListeners() {
  window.removeEventListener('dragover', handleWindowDragOver)
  window.removeEventListener('drop', handleWindowDrop)
}

onUnmounted(() => {
  clearTooltipTimer()
  detachWindowDragListeners()
})

function isPointOutsideDock(clientX: number, clientY: number): boolean {
  const nav = dockNavRef.value
  if (!nav) return false
  if (clientX === 0 && clientY === 0) return dragOutside.value
  const rect = nav.getBoundingClientRect()
  return (
    clientX < rect.left - OUTSIDE_MARGIN_PX ||
    clientX > rect.right + OUTSIDE_MARGIN_PX ||
    clientY < rect.top - OUTSIDE_MARGIN_PX ||
    clientY > rect.bottom + OUTSIDE_MARGIN_PX
  )
}

function handleWindowDragOver(e: DragEvent) {
  if (draggingId.value === null) return
  e.preventDefault()
  const outside = isPointOutsideDock(e.clientX, e.clientY)
  dragOutside.value = outside
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = outside ? 'move' : 'move'
  }
}

function handleWindowDrop(e: DragEvent) {
  if (draggingId.value === null) return
  e.preventDefault()
}

function isItemActive(item: PortalApp): boolean {
  const corePath = normalizeCoreAppPath(item.url)
  if (portal.activeModalAppPath) {
    return corePath !== null && portal.activeModalAppPath === corePath
  }
  if (item.url === '/system/features' && route.path.startsWith('/system/')) {
    return true
  }
  return item.url.startsWith('/') && (route.path === item.url || (corePath !== null && route.path === corePath))
}

function goHome() {
  hideTooltip()
  portal.closeModalApp()
  if (route.path !== '/') {
    void router.push('/')
  }
}

function openApp(item: PortalApp) {
  if (justDragged.value) return
  hideTooltip()
  portal.launchApp(item, router)
}

function onDockDragStart(e: DragEvent, item: PortalApp) {
  hideTooltip()
  draggingId.value = item.id
  draggingTitle.value = item.title
  draggingAppSnapshot = { ...item }
  dragOverId.value = item.id
  dragOutside.value = false
  dragDirty.value = false
  preDragDockIds = portal.dockApps.map((a) => a.id)
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(item.id))
  }
  window.addEventListener('dragover', handleWindowDragOver)
  window.addEventListener('drop', handleWindowDrop)
}

function onDockDragOver(e: DragEvent, target: PortalApp) {
  if (draggingId.value === null) return
  dragOutside.value = false
  if (e.dataTransfer) {
    e.dataTransfer.dropEffect = 'move'
  }
  dragOverId.value = target.id
  if (draggingId.value === target.id) return

  const ids = portal.dockApps.map((a) => a.id)
  const fromIdx = ids.indexOf(draggingId.value)
  const toIdx = ids.indexOf(target.id)
  if (fromIdx < 0 || toIdx < 0 || fromIdx === toIdx) return

  const nextIds = ids.slice()
  const [moved] = nextIds.splice(fromIdx, 1)
  if (moved === undefined) return
  nextIds.splice(toIdx, 0, moved)

  portal.applyLocalOrder('dock', nextIds)
  dragDirty.value = true
}

async function persistDockOrder() {
  if (!dragDirty.value) return
  dragDirty.value = false
  const orderedIds = portal.dockApps.map((a) => a.id)
  try {
    await portal.reorderApps('dock', orderedIds)
    toast.success('Dock 顺序已保存')
  } catch (err) {
    if (preDragDockIds.length > 0) {
      portal.applyLocalOrder('dock', preDragDockIds)
    }
    toast.error(err instanceof Error ? err.message : '保存 Dock 排序失败')
  }
}

async function removeDraggedFromDock(app: PortalApp) {
  if (preDragDockIds.length > 0) {
    portal.applyLocalOrder('dock', preDragDockIds)
  }
  try {
    await portal.unpinFromDock(app)
    toast.success(`已将「${app.title}」移出 Dock 栏（可在首页「整理卡片」中重新固定）`)
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '移出 Dock 栏失败')
  }
}

function onDockDrop() {
  if (!dragOutside.value && dragDirty.value) {
    void persistDockOrder()
  }
}

function onDockDragEnd(e: DragEvent) {
  detachWindowDragListeners()

  const endedOutside =
    dragOutside.value || (e.clientX !== 0 && e.clientY !== 0 && isPointOutsideDock(e.clientX, e.clientY))
  const appToRemove = draggingAppSnapshot

  if (endedOutside && appToRemove) {
    dragDirty.value = false
    void removeDraggedFromDock(appToRemove)
  } else if (dragDirty.value) {
    void persistDockOrder()
  }

  draggingId.value = null
  draggingTitle.value = ''
  draggingAppSnapshot = null
  dragOverId.value = null
  dragOutside.value = false
  preDragDockIds = []
  justDragged.value = true
  window.setTimeout(() => {
    justDragged.value = false
  }, 150)
}
</script>
