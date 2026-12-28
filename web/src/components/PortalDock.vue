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
      class="my-dock-reveal-bar w-20 h-1 rounded-full shadow-sm transition-all duration-200 hover:w-28"
    />
  </button>

  <!-- 移动端自动隐藏模式：底部轻巧浮起唤醒胶囊 -->
  <button
    v-if="portal.isMobile && !isDockVisible"
    v-my-glass
    type="button"
    :aria-label="t('dock.expandAria')"
    class="fixed bottom-2.5 left-1/2 -translate-x-1/2 z-40 my-glass rounded-full px-4 py-1 flex items-center gap-1.5 text-[11px] text-zinc-300 active:scale-95 transition-all"
    @click="expandDock"
  >
    <ChevronUp class="w-3.5 h-3.5 my-accent-text" />
    <span>Dock</span>
  </button>

  <div
    ref="dockRoot"
    class="portal-dock fixed left-1/2 -translate-x-1/2 z-40 px-2 transition-all duration-250 ease-out"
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

    <!-- 触屏收起时重置内置提示，避免悬浮标题滞留在页面上。 -->
    <MyDock
      :key="portal.isMobile && isDockVisible ? 'touch' : 'default'"
      :items="dockItems"
      @select="selectDockItem"
    >
      <template #item-icon="{ item }">
        <Home v-if="item.id === 'home'" class="w-5 h-5" />
        <LayoutGrid v-else-if="item.id === 'all'" class="w-5 h-5" />
        <AppIcon v-else v-bind="dockIcon(item.id)" size="dock" />
      </template>
      <template #trailing>
        <!-- 定制态需要原生拖拽事件和独立的移除按钮，避免在启动按钮内嵌套按钮。 -->
        <template v-if="editing">
          <div v-for="item in visibleDockApps" :key="item.id" class="relative flex shrink-0">
            <button
              type="button"
              :draggable="!portal.isMobile"
              :aria-label="localizeAppTitle(item)"
              :title="localizeAppTitle(item)"
              class="my-dock-item select-none cursor-grab active:cursor-grabbing"
              :class="{
                'is-dragging opacity-40 scale-90': draggingId === item.id,
                'ring-2 ring-blue-400/80': dragOverId === item.id && draggingId !== item.id && !dragOutside,
              }"
              @click="openApp(item)"
              @dragstart="onDockDragStart($event, item)"
              @dragover.prevent="onDockDragOver($event, item)"
              @drop.prevent="onDockDrop"
              @dragend="onDockDragEnd"
            >
              <span class="my-dock-tile pointer-events-none">
                <AppIcon :icon="item.icon" :accent="item.accent" size="dock" />
              </span>
              <span v-if="isItemActive(item) && draggingId !== item.id" class="my-dock-dot" />
            </button>
            <button
              v-if="draggingId === null"
              type="button"
              :aria-label="t('common.delete') + ' ' + localizeAppTitle(item)"
              class="keep-light-text absolute -top-1 -right-1 w-4 h-4 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-md cursor-pointer transition-transform hover:scale-110"
              @click="removeFromDock(item)"
            >
              <X class="w-2.5 h-2.5" />
            </button>
          </div>
        </template>

        <!-- 溢出应用弹出菜单按钮（类似 macOS Dock 折叠，绝不显示滚动条） -->
        <MyMenu
          v-if="overflowDockApps.length > 0"
          v-model:open="overflowMenuOpen"
          :label="t('dock.moreApps')"
          placement="top-end"
          :offset="12"
          panel-class="w-56 max-h-[60dvh]"
        >
          <template #trigger>
            <button
              type="button"
              :aria-label="t('dock.moreApps')"
              :title="t('dock.moreApps')"
              class="my-dock-item"
              aria-haspopup="menu"
              :aria-expanded="overflowMenuOpen"
            >
              <span
                class="my-dock-tile my-dock-util-tile"
                :data-active="overflowMenuOpen || hasActiveOverflow"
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
                class="my-dock-dot -bottom-[7px] w-[5px] h-[5px] rounded-full pointer-events-none"
              />
            </button>
          </template>
          <div v-for="item in overflowDockApps" :key="item.id" class="flex items-center gap-1">
            <button
              type="button" role="menuitem"
              class="my-menu-item flex-1 min-w-0 text-xs"
              :class="{ 'my-accent-active': isItemActive(item) }"
              @click="openOverflowApp(item)"
            >
              <AppIcon :icon="item.icon" :accent="item.accent" size="sm" class="shrink-0" />
              <span class="flex-1 truncate text-left">{{ localizeAppTitle(item) }}</span>
              <span v-if="isItemActive(item)" class="w-1.5 h-1.5 rounded-full my-accent-dot shrink-0" />
            </button>
            <button
              v-if="portal.customizeMode"
              type="button" role="menuitem"
              :aria-label="t('common.delete') + ' ' + localizeAppTitle(item)"
              class="my-btn-ghost my-btn-icon-xs text-rose-400"
              @click="removeFromDock(item)"
            >
              <X class="w-3 h-3" />
            </button>
          </div>
        </MyMenu>

        <div class="my-dock-divider" />
        <button
          type="button"
          :aria-label="t('dock.search')"
          :title="t('dock.search')"
          class="my-dock-item"
          @click="openPalette"
        >
          <span
            class="my-dock-tile my-dock-util-tile"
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
      </template>
    </MyDock>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { ChevronUp, Home, LayoutGrid, MoreHorizontal, Search, Trash2, X } from 'lucide-vue-next'
import { MyDock, type MyDockItem, MyMenu, vMyGlass } from '@mingyue-ui/vue'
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

const dockRoot = ref<HTMLElement | null>(null)
const overflowMenuOpen = ref(false)
const viewportWidth = ref(typeof window !== 'undefined' ? window.innerWidth : 1280)

function handleViewportResize() {
  viewportWidth.value = window.innerWidth
}

onMounted(() => {
  window.addEventListener('resize', handleViewportResize, { passive: true })
})

// 估算单图标槽位宽度（桌面 56px / 移动 48px）与固定按钮区宽度，确保 Dock 最宽可顶到屏幕两侧且永不出滚动条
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
  return all.slice(0, maxDockSlots.value - 1)
})

const overflowDockApps = computed(() => {
  const all = portal.dockApps
  if (all.length <= maxDockSlots.value) return []
  return all.slice(maxDockSlots.value - 1)
})

const hasActiveOverflow = computed(() => overflowDockApps.value.some((item) => isItemActive(item)))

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
  if (portal.isMobile) collapseDockNow()
  portal.openAllApps(router)
}

async function removeFromDock(item: PortalApp) {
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

async function expandDock(event: MouseEvent) {
  revealDock()
  await nextTick()
  if (!portal.isMobile || event.detail === 0) {
    dockRoot.value?.querySelector<HTMLButtonElement>('nav button')?.focus({ preventScroll: true })
  }
}

function scheduleHideDock() {
  cancelHideDock()
  if (portal.isMobile || !shouldAutoHideDock.value || !dockRevealed.value || dockHovered) return
  if (portal.customizeMode || draggingId.value !== null || overflowMenuOpen.value) return
  hideDockTimer = setTimeout(() => {
    hideDockTimer = null
    if (!dockRoot.value?.querySelector(':focus-visible')) collapseDockNow()
  }, 480)
}

function collapseDockNow() {
  cancelHideDock()
  dockHovered = false
  overflowMenuOpen.value = false
  dockRevealed.value = false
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

const editing = computed(() => portal.customizeMode || draggingId.value !== null)
const appById = computed(() => new Map(visibleDockApps.value.map(app => [String(app.id), app])))
const dockItems = computed<MyDockItem[]>(() => {
  const items: MyDockItem[] = [
    { id: 'home', title: t('dock.home'), util: true, active: route.path === '/' && !portal.activeModalAppPath },
    { id: 'all', title: t('dock.allApps'), util: true, active: isAllAppsActive.value, dividerAfter: true },
  ]
  if (!editing.value) {
    for (const [id, app] of appById.value) {
      const unread = app.url === '/apps/anydrop' ? telemetry.anydropUnread : 0
      items.push({
        id, title: localizeAppTitle(app), active: isItemActive(app),
        badge: unread > 99 ? '99+' : unread,
      })
    }
  }
  return items
})

function dockIcon(id: string) {
  const { icon, accent } = appById.value.get(id)!
  return { icon, accent }
}

function selectDockItem(item: MyDockItem) {
  if (item.id === 'home') return goHome()
  if (item.id === 'all') return openAllApps()
  const app = appById.value.get(item.id)
  if (app) openApp(app)
}

watch(
  () => route.fullPath,
  () => {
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
  cancelHideDock()
  detachWindowDragListeners()
  window.removeEventListener('resize', handleViewportResize)
})

function isPointOutsideDock(clientX: number, clientY: number): boolean {
  const nav = dockRoot.value?.querySelector('nav')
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
    e.dataTransfer.dropEffect = 'move'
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
  if (portal.isMobile) collapseDockNow()
  portal.closeModalApp()
  if (route.path !== '/') {
    void router.push('/')
  }
}

function openApp(item: PortalApp) {
  if (justDragged.value) return
  if (portal.isMobile) collapseDockNow()
  portal.launchApp(item, router)
}

function openPalette() {
  if (portal.isMobile) collapseDockNow()
  portal.paletteOpen = true
}

function onDockDragStart(e: DragEvent, item: PortalApp) {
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
  const originalIds = preDragDockIds
  const orderedIds = portal.dockApps.map((a) => a.id)
  try {
    await portal.reorderApps('dock', orderedIds)
    toast.success(t('dock.orderSaved'))
  } catch (err) {
    if (originalIds.length > 0) {
      portal.applyLocalOrder('dock', originalIds)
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

<style scoped>
/* 定位、隐藏与热区由外层统一控制，避免 MyDock 重复平移。 */
.portal-dock :deep(.my-dock-wrapper) {
  display: contents;
}
.portal-dock :deep(.my-dock) {
  display: flex;
  width: max-content;
  padding-block: 0.625rem;
  border-radius: 1.625rem;
  overflow: visible;
}
.portal-dock :deep(.my-dock-tile) {
  width: 2.5rem;
  height: 2.5rem;
}
@media (min-width: 640px) {
  .portal-dock :deep(.my-dock) {
    gap: 0.625rem;
  }
  .portal-dock :deep(.my-dock-tile) {
    width: 2.75rem;
    height: 2.75rem;
  }
}
</style>
