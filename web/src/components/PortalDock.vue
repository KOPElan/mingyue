<template>
  <!-- 移动端展开 Dock 时的轻量点击收起透明背板 -->
  <div
    v-if="portal.isMobile && dockRevealed"
    class="fixed inset-0 z-30"
    aria-hidden="true"
    @click="collapseDockNow"
  />

  <!-- 桌面端自动隐藏模式：底部边缘悬停唤醒热区 + 极简指示条 -->
  <button
    v-if="!portal.isMobile && shouldAutoHideDock && !isDockVisible"
    class="fixed bottom-0 inset-x-0 h-5 z-40 flex items-end justify-center pb-1.5"
    type="button"
    :aria-label="t('dock.expandAria')"
    @mouseenter="revealDock"
    @click="expandDock"
  >
    <span
      class="dock-reveal-bar w-20 h-1 rounded-full shadow-sm transition-all duration-200 hover:w-28"
    />
  </button>

  <!-- 移动端自动隐藏模式：底部轻巧浮起唤醒胶囊 -->
  <button
    v-if="portal.isMobile && !isDockVisible"
    v-liquid-glass
    type="button"
    :aria-label="t('dock.expandAria')"
    class="fixed bottom-2.5 left-1/2 -translate-x-1/2 z-40 liquid-glass rounded-full px-4 py-1 flex items-center gap-1.5 text-[11px] text-zinc-300 active:scale-95 transition-all"
    @click="expandDock"
  >
    <ChevronUp class="w-3.5 h-3.5 ui-accent-text" />
    <span>Dock</span>
  </button>

  <div
    class="fixed left-1/2 -translate-x-1/2 z-40 px-2 transition-all duration-250 ease-out"
    :class="[
      portal.isMobile ? 'bottom-3' : 'bottom-5',
      isDockVisible
        ? 'translate-y-0 opacity-100 pointer-events-auto'
        : 'translate-y-[calc(100%+2rem)] opacity-0 pointer-events-none',
    ]"
    :inert="isDockVisible ? undefined : true"
    @focusin="cancelHideDock"
    @focusout="scheduleHideDock"
    @mouseenter="onDockMouseEnter"
    @mouseleave="onDockMouseLeave"
  >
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
          <span>{{ t('dock.releaseToRemove', { title: draggingTitle }) }}</span>
        </div>
      </div>
    </Transition>

    <nav
      ref="dockNavRef"
      v-liquid-glass
      aria-label="明月快捷 Dock"
      class="liquid-glass rounded-[26px] px-3 sm:px-3.5 py-2.5 flex items-center gap-2 sm:gap-2.5 max-w-[calc(100vw-16px)] overflow-visible transition-colors duration-150"
      :class="draggingId !== null && dragOutside ? 'ring-1 ring-rose-400/45' : ''"
    >
      <!-- 门户桌面主页按钮 -->
      <button
        type="button"
        :aria-label="t('dock.home')"
        class="dock-item-btn group relative flex items-center justify-center p-0 bg-transparent shrink-0"
        @mouseenter="scheduleTooltip($event, t('dock.home'))"
        @focus="scheduleTooltip($event, t('dock.home'))"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="goHome"
      >
        <span
          class="keep-light-text flex items-center justify-center w-10 h-10 sm:w-11 sm:h-11 rounded-[22.5%] dock-icon-gloss dock-tile-motion pointer-events-none"
          :class="route.path === '/' && !portal.activeModalAppPath ? 'dock-util-tile-active' : 'dock-util-tile'"
        >
          <Home class="w-5 h-5" />
        </span>
        <span
          v-if="route.path === '/' && !portal.activeModalAppPath"
          class="dock-active-dot absolute -bottom-[7px] left-1/2 -translate-x-1/2 w-[5px] h-[5px] rounded-full pointer-events-none"
        />
      </button>

      <!-- 固定「全部应用」入口（不可拖动、不可删除，窗口模式打开全部应用） -->
      <button
        type="button"
        :aria-label="t('dock.allApps')"
        class="dock-item-btn group relative flex items-center justify-center p-0 bg-transparent shrink-0"
        @mouseenter="scheduleTooltip($event, t('dock.allApps'))"
        @focus="scheduleTooltip($event, t('dock.allApps'))"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="openAllApps"
      >
        <span
          class="keep-light-text flex items-center justify-center w-10 h-10 sm:w-11 sm:h-11 rounded-[22.5%] dock-icon-gloss dock-tile-motion pointer-events-none"
          :class="isAllAppsActive ? 'dock-util-tile-active' : 'dock-util-tile'"
        >
          <LayoutGrid class="w-5 h-5" />
        </span>
        <span
          v-if="isAllAppsActive"
          class="dock-active-dot absolute -bottom-[7px] left-1/2 -translate-x-1/2 w-[5px] h-[5px] rounded-full pointer-events-none"
        />
      </button>

      <div class="h-7 w-px bg-white/22 mx-0.5 shrink-0" />

      <!-- 固定的 Dock 应用项（定制模式下可拖动排序 · 拖出或点角标移除） -->
      <button
        v-for="item in visibleDockApps"
        :key="item.id"
        type="button"
        :draggable="portal.customizeMode && !portal.isMobile"
        :aria-label="localizeAppTitle(item)"
        class="dock-item-btn group relative flex items-center justify-center p-0 bg-transparent select-none shrink-0"
        :class="[
          portal.customizeMode ? 'cursor-grab active:cursor-grabbing' : 'cursor-pointer',
          draggingId === item.id
            ? dragOutside
              ? 'is-dragging opacity-30 scale-75'
              : 'is-dragging opacity-40 scale-90'
            : '',
        ]"
        @mouseenter="scheduleTooltip($event, localizeAppTitle(item))"
        @focus="scheduleTooltip($event, localizeAppTitle(item))"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="openApp(item)"
        @dragstart="onDockDragStart($event, item)"
        @dragover.prevent="onDockDragOver($event, item)"
        @drop.prevent="onDockDrop"
        @dragend="onDockDragEnd"
      >
        <span
          class="block rounded-[22.5%] dock-tile-motion pointer-events-none"
          :class="[
            dragOverId === item.id && draggingId !== item.id && !dragOutside
              ? 'ring-2 ring-blue-400/80 scale-105'
              : '',
            draggingId === item.id && dragOutside ? 'ring-2 ring-rose-400/75' : '',
          ]"
        >
          <AppIcon :icon="item.icon" :accent="item.accent" size="dock" />
        </span>
        <span
          v-if="!portal.customizeMode && item.url === '/apps/anydrop' && telemetry.anydropUnread > 0"
          class="keep-light-text absolute -top-1 -right-1 min-w-[16px] h-4 px-1 rounded-full bg-rose-500 text-white text-[10px] font-semibold flex items-center justify-center shadow-md pointer-events-none"
        >
          {{ telemetry.anydropUnread > 99 ? '99+' : telemetry.anydropUnread }}
        </span>
        <!-- 定制模式快捷移除角标 -->
        <span
          v-if="portal.customizeMode && draggingId === null"
          role="button"
          tabindex="0"
          :title="t('common.delete')"
          class="keep-light-text absolute -top-1 -right-1 w-4 h-4 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-md cursor-pointer transition-transform hover:scale-110"
          @mousedown.stop
          @click.stop="removeFromDock(item)"
        >
          <X class="w-2.5 h-2.5" />
        </span>
        <!-- 活跃应用底部指示点 -->
        <span
          v-if="isItemActive(item) && draggingId !== item.id"
          class="dock-active-dot absolute -bottom-[7px] left-1/2 -translate-x-1/2 w-[5px] h-[5px] rounded-full pointer-events-none"
        />
      </button>

      <!-- 溢出应用弹出菜单按钮（类似 macOS Dock 折叠，绝不显示滚动条） -->
      <div v-if="overflowDockApps.length > 0" ref="overflowWrapRef" class="relative shrink-0">
        <button
          type="button"
          :aria-label="t('dock.moreApps')"
          class="dock-item-btn group relative flex items-center justify-center p-0 bg-transparent shrink-0"
          @mouseenter="scheduleTooltip($event, t('dock.moreApps'))"
          @focus="scheduleTooltip($event, t('dock.moreApps'))"
          @mouseleave="hideTooltip"
          @blur="hideTooltip"
          @click="toggleOverflowMenu"
        >
          <span
            class="keep-light-text flex items-center justify-center w-10 h-10 sm:w-11 sm:h-11 rounded-[22.5%] dock-icon-gloss dock-tile-motion pointer-events-none"
            :class="overflowMenuOpen || hasActiveOverflow ? 'dock-util-tile-active' : 'dock-util-tile'"
          >
            <MoreHorizontal class="w-5 h-5" />
          </span>
          <span
            class="keep-light-text absolute -top-1 -right-1 min-w-[16px] h-4 px-1 rounded-full bg-sky-500/90 text-[10px] font-semibold text-white flex items-center justify-center shadow pointer-events-none"
          >
            {{ overflowDockApps.length }}
          </span>
          <span
            v-if="hasActiveOverflow"
            class="dock-active-dot absolute -bottom-[7px] left-1/2 -translate-x-1/2 w-[5px] h-[5px] rounded-full pointer-events-none"
          />
        </button>

        <Teleport to="body">
          <Transition
            enter-active-class="transition duration-150 ease-out"
            enter-from-class="opacity-0 translate-y-2 scale-95"
            enter-to-class="opacity-100 translate-y-0 scale-100"
            leave-active-class="transition duration-100 ease-in"
            leave-from-class="opacity-100 translate-y-0 scale-100"
            leave-to-class="opacity-0 translate-y-1 scale-95"
          >
            <div
              v-if="overflowMenuOpen"
              ref="overflowMenuRef"
              v-liquid-glass
              class="liquid-glass liquid-glass-popover fixed w-56 max-h-[60dvh] overflow-y-auto rounded-2xl p-2 space-y-1 z-50"
              :style="overflowMenuStyle"
            >
              <button
                v-for="item in overflowDockApps"
                :key="item.id"
                type="button"
                class="w-full flex items-center justify-between gap-2.5 px-2.5 py-2 rounded-xl text-left text-xs transition-colors"
                :class="
                  isItemActive(item)
                    ? 'bg-sky-500/18 text-white'
                    : 'text-zinc-200 hover:bg-white/10'
                "
                @click="openOverflowApp(item)"
              >
                <div class="flex items-center gap-2.5 min-w-0 flex-1">
                  <AppIcon :icon="item.icon" :accent="item.accent" size="sm" class="shrink-0" />
                  <span class="truncate font-medium">{{ localizeAppTitle(item) }}</span>
                </div>
                <span
                  v-if="isItemActive(item) && !portal.customizeMode"
                  class="w-1.5 h-1.5 rounded-full ui-accent-dot shrink-0"
                />
                <span
                  v-if="portal.customizeMode"
                  role="button"
                  tabindex="0"
                  :title="t('common.delete')"
                  class="keep-light-text w-5 h-5 rounded-full bg-rose-600/85 hover:bg-rose-500 text-white flex items-center justify-center shrink-0"
                  @click.stop="removeFromDock(item)"
                >
                  <X class="w-3 h-3" />
                </span>
              </button>
            </div>
          </Transition>
        </Teleport>
      </div>

      <div class="h-7 w-px bg-white/22 mx-0.5 shrink-0" />
      <button
        type="button"
        :aria-label="t('dock.search')"
        class="dock-item-btn group relative flex items-center justify-center p-0 bg-transparent shrink-0"
        @mouseenter="scheduleTooltip($event, t('dock.search'))"
        @focus="scheduleTooltip($event, t('dock.search'))"
        @mouseleave="hideTooltip"
        @blur="hideTooltip"
        @click="openPalette"
      >
        <span
          class="keep-light-text flex items-center justify-center w-10 h-10 sm:w-11 sm:h-11 rounded-[22.5%] dock-util-tile dock-icon-gloss dock-tile-motion pointer-events-none"
        >
          <Search class="w-5 h-5" />
        </span>
      </button>

      <!-- 实时连接指示灯 -->
      <div
        class="flex items-center gap-1.5 pl-1.5 pr-1 text-[11px] text-zinc-400 select-none shrink-0"
        :title="telemetry.sseConnected ? t('dock.sseConnected') : t('dock.sseReconnecting')"
      >
        <span
          class="w-2 h-2 rounded-full"
          :class="telemetry.sseConnected ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-amber-400'"
        />
        <span class="hidden sm:inline">{{ telemetry.sseConnected ? t('dock.live') : t('dock.syncing') }}</span>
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
            v-liquid-glass
            class="liquid-glass liquid-glass-popover rounded-full px-3 py-1 text-xs font-medium text-white whitespace-nowrap"
          >
            {{ tooltip.label }}
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { ChevronUp, Home, LayoutGrid, MoreHorizontal, Search, Trash2, X } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import type { PortalApp } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { localizeAppTitle, useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { normalizeCoreAppPath } from '@/utils/coreApps'

const { t } = useI18n()
const router = useRouter()
const route = useRoute()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const dockNavRef = ref<HTMLElement | null>(null)
const overflowWrapRef = ref<HTMLElement | null>(null)
const overflowMenuRef = ref<HTMLElement | null>(null)
const overflowMenuOpen = ref(false)
const overflowMenuStyle = reactive<{ bottom: string; left?: string; right?: string }>({
  bottom: '76px',
  right: '16px',
})
const viewportWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)

function updateOverflowMenuPos() {
  if (!overflowWrapRef.value) return
  const r = overflowWrapRef.value.getBoundingClientRect()
  const bottom = Math.max(12, Math.round(window.innerHeight - r.top + 12))
  const menuW = 224
  const idealLeft = Math.round(r.left + r.width * 0.5 - menuW * 0.5)
  const clampedLeft = Math.max(12, Math.min(window.innerWidth - menuW - 12, idealLeft))
  overflowMenuStyle.bottom = `${bottom}px`
  overflowMenuStyle.left = `${clampedLeft}px`
  overflowMenuStyle.right = undefined
}

function handleViewportResize() {
  viewportWidth.value = window.innerWidth
  hideTooltip()
  if (overflowMenuOpen.value) {
    updateOverflowMenuPos()
  }
}

function handleOverflowClickOutside(ev: MouseEvent) {
  if (!overflowMenuOpen.value) return
  const target = ev.target as Node
  const insideWrap = overflowWrapRef.value?.contains(target)
  const insideMenu = overflowMenuRef.value?.contains(target)
  if (!insideWrap && !insideMenu) {
    overflowMenuOpen.value = false
  }
}

function handleOverflowKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Escape' && overflowMenuOpen.value) {
    // 只关闭最上层菜单，避免同一次 Escape 连带关闭应用窗口。
    ev.stopPropagation()
    if (overflowMenuRef.value?.contains(document.activeElement)) {
      overflowWrapRef.value?.querySelector('button')?.focus()
    }
    overflowMenuOpen.value = false
  }
}

onMounted(() => {
  window.addEventListener('resize', handleViewportResize, { passive: true })
  document.addEventListener('mousedown', handleOverflowClickOutside)
  window.addEventListener('keydown', handleOverflowKeydown, true)
})

// 估算单图标槽位宽度（桌面 52px / 移动 48px）与固定按钮区宽度，确保 Dock 最宽可顶到屏幕两侧且永不出滚动条
const maxDockSlots = computed(() => {
  const isNarrow = viewportWidth.value < 640
  const maxWidth = Math.max(240, viewportWidth.value - 16)
  const fixedChrome = isNarrow ? 228 : 316
  const slotWidth = isNarrow ? 48 : 56
  return Math.max(1, Math.floor((maxWidth - fixedChrome) / slotWidth))
})

const visibleDockApps = computed(() => {
  const all = portal.dockApps
  if (all.length <= maxDockSlots.value) return all
  return all.slice(0, Math.max(1, maxDockSlots.value - 1))
})

const overflowDockApps = computed(() => {
  const all = portal.dockApps
  if (all.length <= maxDockSlots.value) return []
  return all.slice(Math.max(1, maxDockSlots.value - 1))
})

const hasActiveOverflow = computed(() => overflowDockApps.value.some((item) => isItemActive(item)))

function toggleOverflowMenu() {
  hideTooltip()
  overflowMenuOpen.value = !overflowMenuOpen.value
  if (overflowMenuOpen.value) {
    updateOverflowMenuPos()
  }
}

function openOverflowApp(item: PortalApp) {
  overflowMenuOpen.value = false
  openApp(item)
}

watch(overflowDockApps, (list) => {
  if (list.length === 0) overflowMenuOpen.value = false
})

// 自动隐藏状态（桌面端悬停唤醒 / 移动端点击胶囊唤醒）
const dockRevealed = ref(false)
let dockHovered = false
let hideDockTimer: ReturnType<typeof setTimeout> | null = null

// 全屏应用页与最大化弹窗模式下自动启用 Dock 隐藏，仍可悬停底部边缘随时唤出
const isFullscreenApp = computed(
  () =>
    route.path.startsWith('/apps/') ||
    (!!portal.activeModalAppPath && portal.modalMaximized),
)
const shouldAutoHideDock = computed(
  () => portal.effectiveDockAutoHide || isFullscreenApp.value,
)

const isDockVisible = computed(() => {
  if (portal.customizeMode) return true
  if (!shouldAutoHideDock.value) return true
  return dockRevealed.value || draggingId.value !== null
})

watch([isFullscreenApp, () => portal.effectiveDockAutoHide, () => portal.isMobile], () => {
  if (shouldAutoHideDock.value) collapseDockNow()
  else cancelHideDock()
})

const isAllAppsActive = computed(
  () => portal.activeModalAppPath === '/apps/all' || (!portal.activeModalAppPath && route.path === '/apps/all'),
)

function openAllApps() {
  hideTooltip()
  if (portal.isMobile) collapseDockNow()
  portal.openAllApps(router)
}

async function removeFromDock(item: PortalApp) {
  hideTooltip()
  try {
    await portal.unpinFromDock(item)
    toast.success(t('dock.removed', { title: localizeAppTitle(item) }))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('dock.removeFailed'))
  }
}

function cancelHideDock() {
  if (hideDockTimer !== null) {
    clearTimeout(hideDockTimer)
    hideDockTimer = null
  }
}

function revealDock() {
  cancelHideDock()
  dockRevealed.value = true
}

async function expandDock() {
  revealDock()
  await nextTick()
  dockNavRef.value?.querySelector('button')?.focus({ preventScroll: true })
}

function scheduleHideDock() {
  cancelHideDock()
  if (portal.isMobile || !shouldAutoHideDock.value || !dockRevealed.value || dockHovered) return
  if (portal.customizeMode || draggingId.value !== null || overflowMenuOpen.value) return
  hideDockTimer = setTimeout(() => {
    hideDockTimer = null
    if (!dockNavRef.value?.querySelector(':focus-visible')) collapseDockNow()
  }, 480)
}

function collapseDockNow() {
  cancelHideDock()
  dockHovered = false
  overflowMenuOpen.value = false
  dockRevealed.value = false
  hideTooltip()
}

function onDockMouseEnter() {
  if (portal.isMobile) return
  dockHovered = true
  revealDock()
}

function onDockMouseLeave() {
  dockHovered = false
  scheduleHideDock()
}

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
  if (draggingId.value !== null || portal.isMobile) return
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
    if (portal.isMobile) {
      collapseDockNow()
    }
  },
)

// 开始交互时取消旧计时，结束时按当前悬停状态重新计时。
watch([overflowMenuOpen, draggingId, () => portal.customizeMode], scheduleHideDock)

function detachWindowDragListeners() {
  window.removeEventListener('dragover', handleWindowDragOver)
  window.removeEventListener('drop', handleWindowDrop)
}

onUnmounted(() => {
  clearTooltipTimer()
  cancelHideDock()
  detachWindowDragListeners()
  window.removeEventListener('resize', handleViewportResize)
  document.removeEventListener('mousedown', handleOverflowClickOutside)
  window.removeEventListener('keydown', handleOverflowKeydown, true)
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
  if (portal.isMobile) collapseDockNow()
  portal.closeModalApp()
  if (route.path !== '/') {
    void router.push('/')
  }
}

function openApp(item: PortalApp) {
  if (justDragged.value) return
  hideTooltip()
  if (portal.isMobile) collapseDockNow()
  portal.launchApp(item, router)
}

function openPalette() {
  hideTooltip()
  if (portal.isMobile) collapseDockNow()
  portal.paletteOpen = true
}

function onDockDragStart(e: DragEvent, item: PortalApp) {
  hideTooltip()
  draggingId.value = item.id
  draggingTitle.value = localizeAppTitle(item)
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
    toast.success(t('dock.orderSaved'))
  } catch (err) {
    if (preDragDockIds.length > 0) {
      portal.applyLocalOrder('dock', preDragDockIds)
    }
    toast.error(err instanceof Error ? err.message : t('dock.orderFailed'))
  }
}

async function removeDraggedFromDock(app: PortalApp) {
  if (preDragDockIds.length > 0) {
    portal.applyLocalOrder('dock', preDragDockIds)
  }
  try {
    await portal.unpinFromDock(app)
    toast.success(t('dock.removed', { title: localizeAppTitle(app) }))
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('dock.removeFailed'))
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
