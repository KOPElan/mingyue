<template>
  <div class="fixed bottom-5 left-1/2 -translate-x-1/2 z-40 px-3">
    <nav
      aria-label="明月快捷 Dock"
      class="fluent-dock rounded-2xl px-3 py-2 flex items-center gap-2 max-w-[92vw] overflow-x-auto"
      @scroll="hideTooltip"
    >
      <!-- 门户桌面主页按钮 -->
      <button
        type="button"
        aria-label="个人门户桌面"
        class="group relative flex items-center justify-center w-11 h-11 rounded-xl transition-colors duration-150 shrink-0"
        :class="route.path === '/' ? 'bg-white/15 ring-1 ring-sky-400/50' : 'hover:bg-white/10'"
        @mouseenter="scheduleTooltip($event, '个人门户桌面')"
        @focus="scheduleTooltip($event, '个人门户桌面')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="router.push('/')"
      >
        <span class="flex items-center justify-center transition-transform duration-150 ease-out group-hover:-translate-y-1.5 pointer-events-none">
          <Home class="w-5 h-5 text-sky-300" />
        </span>
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 固定的 Dock 应用项（支持直接左右拖拽排序 + 图标上浮到位后显示上方标题） -->
      <button
        v-for="item in portal.dockApps"
        :key="item.id"
        type="button"
        draggable="true"
        :aria-label="item.title"
        class="group relative flex items-center justify-center p-1 rounded-xl transition-colors duration-150 select-none shrink-0 cursor-pointer active:cursor-grabbing"
        :class="[
          draggingId === item.id
            ? 'opacity-40 scale-90 ring-2 ring-sky-400/60'
            : '',
          dragOverId === item.id && draggingId !== item.id
            ? 'ring-2 ring-sky-400/75 bg-white/14'
            : isItemActive(item)
              ? 'ring-1 ring-sky-400/50 bg-white/10'
              : 'hover:bg-white/8',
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
          class="block transition-transform duration-150 ease-out pointer-events-none"
          :class="draggingId === item.id ? '' : 'group-hover:-translate-y-1.5'"
        >
          <AppIcon :icon="item.icon" :accent="item.accent" size="sm" />
        </span>
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 全局搜索唤醒 (Ctrl+K) -->
      <button
        type="button"
        aria-label="快速搜索 (Ctrl + K)"
        class="group flex items-center justify-center w-11 h-11 rounded-xl hover:bg-white/10 transition-colors duration-150 text-zinc-300 hover:text-white shrink-0"
        @mouseenter="scheduleTooltip($event, '快速搜索 (Ctrl + K)')"
        @focus="scheduleTooltip($event, '快速搜索 (Ctrl + K)')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="portal.paletteOpen = true"
      >
        <span class="flex items-center justify-center transition-transform duration-150 ease-out group-hover:-translate-y-1.5 pointer-events-none">
          <Search class="w-5 h-5" />
        </span>
      </button>

      <!-- 实时连接指示灯 -->
      <div
        class="flex items-center gap-1.5 pl-2 pr-1 text-[11px] text-zinc-400 select-none shrink-0"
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
import { Home, Search } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import type { PortalApp } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const router = useRouter()
const route = useRoute()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

// 上方悬浮标题状态（等待图标 150ms 上浮到位后再显示，且锚定静止按钮坐标，绝不抖动）
const tooltip = reactive({
  visible: false,
  label: '',
  x: 0,
  y: 0,
})
let tooltipTimer: ReturnType<typeof setTimeout> | null = null

// Dock 拖拽排序状态
const draggingId = ref<number | null>(null)
const dragOverId = ref<number | null>(null)
const dragDirty = ref(false)
const justDragged = ref(false)
let preDragDockIds: number[] = []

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
  // 按钮静止，内部图标上浮 6px (-translate-y-1.5)，因此气泡锚点定在 rect.top - 14 刚好稳稳悬于上浮后的图标正上方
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

onUnmounted(() => {
  clearTooltipTimer()
})

function isItemActive(item: PortalApp): boolean {
  return item.url.startsWith('/') && route.path === item.url
}

function openApp(item: PortalApp) {
  if (justDragged.value) return
  hideTooltip()
  if (item.open_mode === 'workspace' || item.url.startsWith('/')) {
    router.push(item.url)
    return
  }
  if (item.open_mode === 'same_tab') {
    window.location.href = item.url
    return
  }
  window.open(item.url, '_blank', 'noopener,noreferrer')
}

function onDockDragStart(e: DragEvent, item: PortalApp) {
  hideTooltip()
  draggingId.value = item.id
  dragOverId.value = item.id
  dragDirty.value = false
  preDragDockIds = portal.dockApps.map((a) => a.id)
  if (e.dataTransfer) {
    e.dataTransfer.effectAllowed = 'move'
    e.dataTransfer.setData('text/plain', String(item.id))
  }
}

function onDockDragOver(e: DragEvent, target: PortalApp) {
  if (draggingId.value === null) return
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

function onDockDrop() {
  void persistDockOrder()
}

function onDockDragEnd() {
  if (dragDirty.value) {
    void persistDockOrder()
  }
  draggingId.value = null
  dragOverId.value = null
  preDragDockIds = []
  justDragged.value = true
  window.setTimeout(() => {
    justDragged.value = false
  }, 150)
}
</script>
