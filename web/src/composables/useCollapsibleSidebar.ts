import { ref, shallowRef, type Component } from 'vue'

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
  const collapsed = ref<boolean>(readStoredCollapsed(storageKey))
  // MyNavList handles item hints. Only independent rail buttons need an anchor.
  const hover = shallowRef<(SidebarHoverPayload & { anchor: HTMLElement; delay: number }) | null>(null)

  function showHover(event: Event, payload: SidebarHoverPayload) {
    if (!collapsed.value || window.innerWidth < minDesktopWidth) return
    if (!(event.currentTarget instanceof HTMLElement)) return
    hover.value = {
      ...payload,
      anchor: event.currentTarget,
      delay: event.type === 'focus' ? 0 : options.showDelayMs ?? 60,
    }
  }

  function hideHover() {
    hover.value = null
  }

  function setCollapsed(next: boolean) {
    collapsed.value = next
    writeStoredCollapsed(storageKey, next)
    hideHover()
  }

  function toggleCollapsed() {
    setCollapsed(!collapsed.value)
  }

  return {
    collapsed,
    hover,
    showHover,
    hideHover,
    setCollapsed,
    toggleCollapsed,
  }
}
