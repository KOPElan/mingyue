import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { t } from '@/i18n'
import { useSessionStore } from './session'
import { useToastStore } from './toast'
import { widgetKinds, widgetRegistry, validTarget, type WidgetKind } from '@/widgets/registry'
import type { WidgetSize, Corner } from '@/widgets/defineWidget'

export type { WidgetKind, WidgetSize }
type Point = { x: number; y: number }
export interface WidgetInstance {
  kind: WidgetKind
  target: string
  position: Point | null
  size: WidgetSize | null
  collapsed: boolean
  above: boolean
}

function readPosition(point?: Point | null): Point | null {
  return point && Number.isFinite(point.x) && Number.isFinite(point.y)
    ? { x: point.x, y: point.y } : null
}

function readSize(size?: WidgetSize | null): WidgetSize | null {
  if (!size) return null
  const { width, height } = size
  return Number.isFinite(width) && width > 0 && Number.isFinite(height) && height > 0
    ? { width, height } : null
}

export const useWidgetStore = defineStore('widgets', () => {
  const session = useSessionStore()
  const toast = useToastStore()
  const account = computed(() => session.user && `${session.user.id}.${session.user.created_at}`)
  const items = ref<WidgetInstance[]>([])
  const pinned = ref(new Set<WidgetKind>())
  const stack = ref<WidgetKind[]>([])

  // Allocate a slot only on open. Focusing or closing a sibling must not
  // move a window that the user is already interacting with.
  const corners: Corner[] = ['top-left', 'top-right', 'bottom-left', 'bottom-right']
  const slots = new Map<WidgetKind, number>()
  function allocate(kind: WidgetKind) {
    const occupied = new Set(slots.values())
    const preferred = widgetRegistry[kind].corner
    let slot = preferred ? corners.indexOf(preferred) : 0
    if (occupied.has(slot)) {
      slot = 0
      while (occupied.has(slot)) slot++
    }
    slots.set(kind, slot)
  }

  // Keep the existing sticky-note device key. Only restore known fields, never
  // serialized component names, task data, note bodies or terminal state.
  function key(kind: WidgetKind) {
    return (widgetRegistry[kind].storagePrefix ?? `mingyue.widgets.${kind}.`) + account.value
  }
  watch(account, owner => {
    const restored: WidgetInstance[] = []
    pinned.value.clear()
    slots.clear()
    if (owner) for (const kind of widgetKinds) {
      try {
        const name = key(kind)
        const above = localStorage.getItem(name + '.layer') === 'pinned'
        if (above) pinned.value.add(kind)
        const raw = localStorage.getItem(name)
        if (!raw) continue
        const prefs = JSON.parse(raw)
        if (!validTarget(kind, prefs.id)) continue
        allocate(kind)
        restored.push({
          kind, target: prefs.id, above, collapsed: prefs.collapsed === true,
          position: readPosition(prefs.position), size: readSize(prefs.size),
        })
      } catch { /* One unreadable preference should not prevent other widgets. */ }
    }
    items.value = restored
    stack.value = restored.map(item => item.kind)
  }, { immediate: true, flush: 'sync' })

  function get(kind: WidgetKind) {
    return items.value.find(item => item.kind === kind)
  }

  function placement(kind: WidgetKind) {
    const slot = slots.get(kind) ?? 0
    return { corner: corners[slot % corners.length]!, offset: Math.floor(slot / corners.length) * 44 }
  }

  function save(item: WidgetInstance) {
    if (!account.value) return
    try {
      const { target: id, position, size, collapsed } = item
      localStorage.setItem(key(item.kind), JSON.stringify({ id, position, collapsed, size: size ?? undefined }))
    } catch { /* Remain usable with storage disabled. */ }
  }

  // Change stacking without moving a focused xterm or editor in the DOM.
  function raise(kind: WidgetKind) {
    if (!get(kind) || stack.value.at(-1) === kind) return
    stack.value = [...stack.value.filter(k => k !== kind), kind]
  }

  function add(kind: WidgetKind, target = '') {
    if (!account.value || !validTarget(kind, target)) return
    const item = get(kind) ?? { kind, above: pinned.value.has(kind), collapsed: false, target, position: null, size: null }
    item.target = target
    item.collapsed = false
    if (!get(kind)) {
      allocate(kind)
      items.value.push(item)
    }
    raise(kind)
    save(item)
    if (!widgetRegistry[kind].silent) toast.info(t(item.above ? 'widget.onTop' : 'widget.onDesktop'))
  }

  function setTarget(kind: WidgetKind, target: string) {
    const item = get(kind)
    if (!item || item.target === target || !validTarget(kind, target)) return
    item.target = target
    save(item)
  }

  function move(kind: WidgetKind, point: Point) {
    const item = get(kind)
    const position = readPosition(point)
    if (!item || !position) return
    item.position = position
    save(item)
  }

  function resize(kind: WidgetKind, size: WidgetSize | null, position?: Point) {
    const item = get(kind)
    if (!item) return
    const next = readSize(size)
    if (size !== null && !next) return
    // Freeze an automatically placed card at its current top left on first resize.
    if (next && position !== undefined) {
      const anchor = readPosition(position)
      if (!anchor) return
      item.position = anchor
    }
    item.size = next
    save(item)
  }

  function fold(kind: WidgetKind) {
    const item = get(kind)
    if (!item) return
    item.collapsed = !item.collapsed
    save(item)
  }

  function toggleLayer(kind: WidgetKind) {
    if (!account.value || !widgetRegistry[kind]) return
    const item = get(kind)
    const above = !pinned.value.has(kind)
    if (above) pinned.value.add(kind)
    else pinned.value.delete(kind)
    if (item) item.above = above
    raise(kind)
    try {
      if (above) localStorage.setItem(key(kind) + '.layer', 'pinned')
      else localStorage.removeItem(key(kind) + '.layer')
    } catch { /* The layer still changes for this session. */ }
  }

  function close(kind: WidgetKind) {
    if (!widgetRegistry[kind]) return
    slots.delete(kind)
    items.value = items.value.filter(item => item.kind !== kind)
    stack.value = stack.value.filter(k => k !== kind)
    if (!account.value) return
    try { localStorage.removeItem(key(kind)) } catch { /* Best effort. */ }
  }

  return { account, items, pinned, stack, get, placement, add, raise, close, move, resize, fold, toggleLayer, setTarget }
})
