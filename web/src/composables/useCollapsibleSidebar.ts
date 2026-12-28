import { markRaw, onUnmounted, reactive, ref, type Component } from 'vue'

export interface SidebarHoverPayload {
  label: string
  subtitle?: string
  icon?: Component | null
  iconClass?: string
  iconWrapClass?: string
  badge?: string | number
  badgeClass?: string
}

export interface SidebarEntry extends SidebarHoverPayload {
  id: string
  detail?: boolean
  time?: string
  running?: string
}

export interface SidebarHoverState extends SidebarHoverPayload {
  visible: boolean
  x: number
  y: number
}

export interface CollapsibleSidebarOptions {
  minDesktopWidth?: number
  showDelayMs?: number
}

function readStoredCollapsed(storageKey: string): boolean {
  try {
    if (typeof localStorage === 'undefined') return false
    return localStorage.getItem(storageKey) === '1'
  } catch {
    return false
  }
}

function writeStoredCollapsed(storageKey: string, value: boolean) {
  try {
    if (typeof localStorage === 'undefined') return
    localStorage.setItem(storageKey, value ? '1' : '0')
  } catch {
    // ignore storage quota / privacy mode errors
  }
}

export function useCollapsibleSidebar(
  storageKey: string,
  options: CollapsibleSidebarOptions = {},
) {
  const minDesktopWidth = options.minDesktopWidth ?? 768
  const showDelayMs = options.showDelayMs ?? 60

  const collapsed = ref<boolean>(readStoredCollapsed(storageKey))

  const hover = reactive<SidebarHoverState>({
    visible: false,
    label: '',
    subtitle: '',
    icon: null,
    iconClass: '',
    iconWrapClass: '',
    badge: '',
    badgeClass: '',
    x: 0,
    y: 0,
  })

  let hoverTimer: ReturnType<typeof setTimeout> | null = null

  function clearHoverTimer() {
    if (hoverTimer !== null) {
      clearTimeout(hoverTimer)
      hoverTimer = null
    }
  }

  function applyHover(x: number, y: number, payload: SidebarHoverPayload) {
    hover.x = x
    hover.y = y
    hover.label = payload.label
    hover.subtitle = payload.subtitle ?? ''
    hover.icon = payload.icon ? markRaw(payload.icon) : null
    hover.iconClass = payload.iconClass ?? ''
    hover.iconWrapClass = payload.iconWrapClass ?? ''
    hover.badge = payload.badge ?? ''
    hover.badgeClass = payload.badgeClass ?? ''
    hover.visible = true
  }

  function showHover(e: Event, payload: SidebarHoverPayload, anchor?: HTMLElement) {
    if (!collapsed.value) return
    if (typeof window !== 'undefined' && window.innerWidth < minDesktopWidth) return
    const el = anchor ?? (e.currentTarget as HTMLElement | null)
    if (!el) return

    const rect = el.getBoundingClientRect()
    const nextX = rect.right + 10
    const nextY = rect.top + rect.height / 2

    clearHoverTimer()
    if (hover.visible) {
      applyHover(nextX, nextY, payload)
      return
    }

    hoverTimer = setTimeout(() => {
      hoverTimer = null
      if (!collapsed.value) return
      applyHover(nextX, nextY, payload)
    }, showDelayMs)
  }

  function hideHover() {
    clearHoverTimer()
    hover.visible = false
  }

  function setCollapsed(next: boolean) {
    collapsed.value = next
    writeStoredCollapsed(storageKey, next)
    hideHover()
  }

  function toggleCollapsed() {
    setCollapsed(!collapsed.value)
  }

  onUnmounted(() => {
    clearHoverTimer()
  })

  return {
    collapsed,
    hover,
    showHover,
    hideHover,
    setCollapsed,
    toggleCollapsed,
  }
}
