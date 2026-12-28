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
    ref="mobileTrigger"
    v-my-glass
    type="button"
    :aria-label="t('dock.expandAria')"
    class="mobile-dock-trigger fixed bottom-[calc(0.25rem+var(--my-safe-bottom))] min-h-[var(--my-touch-size)] left-1/2 -translate-x-1/2 z-40 my-glass rounded-full px-4 py-1 flex items-center gap-1.5 text-[11px] text-zinc-300 active:scale-95 transition-all"
    @click="expandDock"
  >
    <ChevronUp class="w-3.5 h-3.5 my-accent-text" />
    <span>Dock</span>
  </button>

  <div
    ref="dockRoot"
    class="portal-dock fixed left-1/2 -translate-x-1/2 z-40 px-2 transition-all duration-250 ease-out"
    :class="[
      portal.isMobile ? 'bottom-[calc(0.75rem+var(--my-safe-bottom))]' : 'bottom-[calc(1.25rem+var(--my-safe-bottom))]',
      isDockVisible
        ? 'translate-y-0 opacity-100 pointer-events-auto'
        : 'translate-y-[calc(100%+2rem)] opacity-0 pointer-events-none',
    ]"
    :inert="isDockVisible ? undefined : true"
    @keydown.esc="onDockEscape"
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

    <MyDock
      v-model:overflow-open="overflowMenuOpen"
      inline
      fit
      :visible="isDockVisible"
      :tooltip="!portal.isMobile && draggingId === null"
      :items="dockItems"
      :more-label="t('dock.moreApps')"
      @select="selectDockItem"
      @item-dragstart="onDockDragStart"
      @item-dragover="onDockDragOver"
      @item-drop="onDockDrop"
      @item-dragend="onDockDragEnd"
    >
      <template #item-icon="{ item }">
        <Home v-if="item.id === 'home'" class="w-5 h-5" />
        <LayoutGrid v-else-if="item.id === 'all'" class="w-5 h-5" />
        <AppIcon v-else v-bind="dockIcon(item.id)" size="dock" />
      </template>
      <template #item-action="{ item }">
        <button
          v-if="portal.customizeMode && !item.util && draggingId === null"
          type="button"
          :aria-label="t('common.delete') + ' ' + item.title"
          class="keep-light-text absolute -top-1 -right-1 w-4 h-4 rounded-full bg-rose-600 hover:bg-rose-500 text-white flex items-center justify-center shadow-md cursor-pointer transition-transform hover:scale-110"
          @click="removeFromDock(item)"
        >
          <X class="w-2.5 h-2.5" />
        </button>
      </template>
      <template #overflow-icon="{ item }">
        <AppIcon v-if="!item.util" v-bind="dockIcon(item.id)" size="sm" class="shrink-0" />
        <Home v-else-if="item.id === 'home'" class="size-5" />
        <LayoutGrid v-else class="size-5" />
      </template>
      <template #overflow-action="{ item }">
        <MyButton
          v-if="portal.customizeMode && !item.util"
          type="button" role="menuitem"
          :aria-label="t('common.delete') + ' ' + item.title"
          variant="ghost" size="icon-xs" class="text-rose-400"
          @click="removeFromDock(item)"
        >
          <X class="w-3 h-3" />
        </MyButton>
      </template>
      <template #trailing>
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
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { ChevronUp, Home, LayoutGrid, Search, Trash2, X } from 'lucide-vue-next'
import { MyButton, MyDock, type MyDockItem, vMyGlass } from '@mingyue-ui/vue'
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

const mobileTrigger = ref<HTMLButtonElement | null>(null)
const dockRoot = ref<HTMLElement | null>(null)
const overflowMenuOpen = ref(false)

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

async function removeFromDock(entry: MyDockItem) {
  const item = appById.value.get(entry.id)
  if (!item) return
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

async function onDockEscape(event: KeyboardEvent) {
  if (!portal.isMobile || portal.customizeMode || overflowMenuOpen.value || event.defaultPrevented) return
  event.preventDefault()
  event.stopPropagation()
  collapseDockNow()
  await nextTick()
  mobileTrigger.value?.focus({ preventScroll: true })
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

const appById = computed(() => new Map(portal.dockApps.map(app => [String(app.id), app])))
const dockItems = computed<MyDockItem[]>(() => {
  const items: MyDockItem[] = [
    { id: 'home', title: t('dock.home'), util: true, active: route.path === '/' && !portal.activeModalAppPath },
    { id: 'all', title: t('dock.allApps'), util: true, active: isAllAppsActive.value, dividerAfter: true },
  ]
  for (const [id, app] of appById.value) {
    const unread = !portal.customizeMode && app.url === '/apps/anydrop' ? telemetry.anydropUnread : 0
    const dragging = draggingId.value === app.id
    const target = dragOverId.value === app.id && !dragging && !dragOutside.value
    items.push({
      id, title: localizeAppTitle(app), active: !dragging && isItemActive(app),
      badge: unread > 99 ? '99+' : unread,
      draggable: portal.customizeMode && !portal.isMobile,
      class: dragging ? 'is-dragging opacity-40 scale-90' : target ? 'ring-2 ring-blue-400/80' : '',
    })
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

function onDockDragStart(e: DragEvent, entry: MyDockItem) {
  const item = appById.value.get(entry.id)
  if (!item || !entry.draggable) return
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

function onDockDragOver(e: DragEvent, entry: MyDockItem) {
  const target = appById.value.get(entry.id)
  if (!target || draggingId.value === null) return
  e.preventDefault()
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
.portal-dock {
  --my-dock-size: 2.5rem;
  --my-dock-padding: 0.625rem 0.75rem;
  --my-dock-radius: 1.625rem;
}
@media (min-width: 640px) {
  .portal-dock {
    --my-dock-gap: 0.625rem;
    --my-dock-size: 2.75rem;
  }
}
</style>
