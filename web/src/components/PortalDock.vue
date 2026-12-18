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
        class="group relative flex items-center justify-center w-11 h-11 rounded-xl transition-all duration-200 hover:-translate-y-1 shrink-0"
        :class="route.path === '/' ? 'bg-white/15 ring-1 ring-sky-400/50' : 'hover:bg-white/10'"
        @mouseenter="showTooltip($event, '个人门户桌面')"
        @focus="showTooltip($event, '个人门户桌面')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="router.push('/')"
      >
        <Home class="w-5 h-5 text-sky-300" />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 固定的 Dock 应用项（支持直接左右拖拽排序 + 上方悬浮标题） -->
      <button
        v-for="item in portal.dockApps"
        :key="item.id"
        type="button"
        draggable="true"
        :aria-label="item.title"
        class="group relative flex items-center justify-center p-1 rounded-xl transition-all duration-200 select-none shrink-0 cursor-pointer active:cursor-grabbing"
        :class="[
          draggingId === item.id
            ? 'opacity-40 scale-90 ring-2 ring-sky-400/60'
            : 'hover:-translate-y-1.5',
          dragOverId === item.id && draggingId !== item.id
            ? 'ring-2 ring-sky-400/75 bg-white/14 scale-105'
            : isItemActive(item)
              ? 'ring-1 ring-sky-400/50 bg-white/10'
              : 'hover:bg-white/8',
        ]"
        @mouseenter="showTooltip($event, item.title)"
        @focus="showTooltip($event, item.title)"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="openApp(item)"
        @dragstart="onDockDragStart($event, item)"
        @dragover.prevent="onDockDragOver($event, item)"
        @drop.prevent="onDockDrop"
        @dragend="onDockDragEnd"
      >
        <AppIcon :icon="item.icon" :accent="item.accent" size="sm" class="pointer-events-none" />
      </button>

      <div class="h-6 w-px bg-white/10 mx-0.5 shrink-0" />

      <!-- 全局搜索唤醒 (Ctrl+K) -->
      <button
        type="button"
        aria-label="快速搜索 (Ctrl + K)"
        class="flex items-center justify-center w-11 h-11 rounded-xl hover:bg-white/10 transition-all duration-200 hover:-translate-y-1 text-zinc-300 hover:text-white shrink-0"
        @mouseenter="showTooltip($event, '快速搜索 (Ctrl + K)')"
        @focus="showTooltip($event, '快速搜索 (Ctrl + K)')"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="portal.paletteOpen = true"
      >
        <Search class="w-5 h-5" />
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

    <!-- 上方毛玻璃悬浮标题（Teleport 至 body，避免被 Dock 横向滚动容器裁剪） -->
    <Teleport to="body">
      <Transition
        enter-active-class="transition duration-150 ease-out"
        enter-from-class="opacity-0 translate-y-1"
        enter-to-class="opacity-100 translate-y-0"
        leave-active-class="transition duration-100 ease-in"
        leave-from-class="opacity-100 translate-y-0"
        leave-to-class="opacity-0 translate-y-1"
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
import { reactive, ref, watch } from 'vue'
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

// 上方悬浮标题状态
const tooltip = reactive({
  visible: false,
  label: '',
  x: 0,
  y: 0,
})

// Dock 拖拽排序状态
const draggingId = ref<number | null>(null)
const dragOverId = ref<number | null>(null)
const dragDirty = ref(false)
const justDragged = ref(false)
let preDragDockIds: number[] = []

function showTooltip(e: Event, label: string) {
  if (draggingId.value !== null) return
  const el = e.currentTarget as HTMLElement | null
  if (!el) return
  const rect = el.getBoundingClientRect()
  tooltip.label = label
  tooltip.x = rect.left + rect.width / 2
  tooltip.y = rect.top - 14
  tooltip.visible = true
}

function hideTooltip() {
  tooltip.visible = false
}

watch(
  () => route.fullPath,
  () => {
    hideTooltip()
  },
)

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
