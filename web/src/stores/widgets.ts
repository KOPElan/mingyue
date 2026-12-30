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

export function widgetKey({ kind, target }: Pick<WidgetInstance, 'kind' | 'target'>) {
  return widgetRegistry[kind]?.instances === 'per-target' && target ? kind + ':' + target : kind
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
  const pinned = ref(new Set<string>())
  const stack = ref<string[]>([])

  // Allocate a slot only on open. Focusing or closing a sibling must not
  // move a window that the user is already interacting with.
  const corners: Corner[] = ['top-left', 'top-right', 'bottom-left', 'bottom-right']
  const slots = new Map<string, number>()
  function allocate(item: WidgetInstance) {
    const occupied = new Set(slots.values())
    const preferred = widgetRegistry[item.kind].corner
    let slot = preferred ? corners.indexOf(preferred) : 0
    if (occupied.has(slot)) {
      slot = 0
      while (occupied.has(slot)) slot++
    }
    slots.set(widgetKey(item), slot)
  }

  function key(kind: WidgetKind) {
    return (widgetRegistry[kind].storagePrefix ?? `mingyue.widgets.${kind}.`) + account.value
  }

  // A single window keeps the original layout format. Multiple records share
  // a list, with independent layout and layer preferences, under the same key.
  watch(account, owner => {
    const restored: WidgetInstance[] = []
    pinned.value.clear()
    slots.clear()
    if (owner) for (const kind of widgetKinds) {
      try {
        const name = key(kind)
        const multi = widgetRegistry[kind].instances === 'per-target'
        const layer = localStorage.getItem(name + '.layer')
        const raw = localStorage.getItem(name)
        const layouts = raw ? JSON.parse(raw) : []
        const list = Array.isArray(layouts) ? layouts : [layouts]
        if (layer === 'pinned') {
          const target = multi ? list[0]?.id : ''
          if (!multi || validTarget(kind, target)) pinned.value.add(widgetKey({ kind, target }))
        } else if (multi && layer) {
          try {
            const targets = JSON.parse(layer)
            if (Array.isArray(targets)) for (const target of targets) {
              if (validTarget(kind, target)) pinned.value.add(widgetKey({ kind, target }))
            }
          } catch { /* Invalid layer preferences should not hide the windows. */ }
        }
        for (const prefs of list) {
          if (!validTarget(kind, prefs?.id)) continue
          const id = widgetKey({ kind, target: prefs.id })
          if (slots.has(id)) continue
          const item = {
            kind, target: prefs.id, above: pinned.value.has(id), collapsed: prefs.collapsed === true,
            position: readPosition(prefs.position), size: readSize(prefs.size),
          }
          allocate(item)
          restored.push(item)
        }
      } catch { /* One unreadable preference should not prevent other widgets. */ }
    }
    items.value = restored
    stack.value = restored.map(widgetKey)
  }, { immediate: true, flush: 'sync' })

  function get(kind: WidgetKind, target?: string) {
    if (widgetRegistry[kind]?.instances !== 'per-target') return items.value.find(item => item.kind === kind)
    if (target !== undefined) return items.value.find(item => item.kind === kind && item.target === target)
    // For unscoped actions select the frontmost instance of this kind.
    const id = [...stack.value].reverse().find(k => k === kind || k.startsWith(kind + ':'))
    return items.value.find(item => widgetKey(item) === id)
  }

  function placement(kind: WidgetKind, target?: string) {
    const item = get(kind, target)
    const slot = item ? slots.get(widgetKey(item)) ?? 0 : 0
    return { corner: corners[slot % corners.length]!, offset: Math.floor(slot / corners.length) * 44 }
  }

  function save(kind: WidgetKind) {
    if (!account.value) return
    const layouts = items.value.filter(item => item.kind === kind).map(({ target: id, position, size, collapsed }) =>
      ({ id, position, collapsed, size: size ?? undefined }))
    try {
      if (layouts.length) localStorage.setItem(key(kind), JSON.stringify(layouts.length === 1 ? layouts[0] : layouts))
      else localStorage.removeItem(key(kind))
    } catch { /* Remain usable with storage disabled. */ }
  }

  function saveLayers(kind: WidgetKind) {
    const name = key(kind) + '.layer'
    const prefix = kind + ':'
    const targets = [...pinned.value].filter(k => k === kind || k.startsWith(prefix)).map(k => k.slice(prefix.length))
    try {
      if (!targets.length) localStorage.removeItem(name)
      else localStorage.setItem(name, widgetRegistry[kind].instances === 'per-target' ? JSON.stringify(targets) : 'pinned')
    } catch { /* The layer still changes for this session. */ }
  }

  // Change stacking without moving a focused xterm or editor in the DOM.
  function raise(kind: WidgetKind, target?: string) {
    const item = get(kind, target)
    if (!item) return
    const id = widgetKey(item)
    if (stack.value.at(-1) !== id) stack.value = [...stack.value.filter(k => k !== id), id]
  }

  function add(kind: WidgetKind, target = '') {
    if (!account.value || !validTarget(kind, target)) return
    let item = get(kind, target)
    if (item) {
      item.target = target
      item.collapsed = false
    } else {
      item = { kind, target, above: pinned.value.has(widgetKey({ kind, target })), collapsed: false, position: null, size: null }
      allocate(item)
      items.value.push(item)
    }
    raise(kind, target)
    save(kind)
    if (!widgetRegistry[kind].silent) toast.info(t(item.above ? 'widget.onTop' : 'widget.onDesktop'))
  }

  function setTarget(kind: WidgetKind, target: string) {
    if (widgetRegistry[kind]?.instances === 'per-target') return
    const item = get(kind)
    if (!item || item.target === target || !validTarget(kind, target)) return
    item.target = target
    save(kind)
  }

  function move(kind: WidgetKind, point: Point, target?: string) {
    const item = get(kind, target)
    const position = readPosition(point)
    if (!item || !position) return
    item.position = position
    save(kind)
  }

  function resize(kind: WidgetKind, size: WidgetSize | null, position?: Point, target?: string) {
    const item = get(kind, target)
    if (!item) return
    const next = readSize(size)
    if (size !== null && !next) return
    if (next && position !== undefined) {
      const anchor = readPosition(position)
      if (!anchor) return
      item.position = anchor
    }
    item.size = next
    save(kind)
  }

  function fold(kind: WidgetKind, target?: string) {
    const item = get(kind, target)
    if (!item) return
    item.collapsed = !item.collapsed
    save(kind)
  }

  function toggleLayer(kind: WidgetKind, target?: string) {
    if (!account.value) return
    const item = get(kind, target)
    if (!item) return
    const id = widgetKey(item)
    item.above = !item.above
    if (item.above) pinned.value.add(id)
    else pinned.value.delete(id)
    raise(kind, item.target)
    saveLayers(kind)
  }

  function close(kind: WidgetKind, target?: string) {
    const item = get(kind, target)
    if (!item) return
    const id = widgetKey(item)
    slots.delete(id)
    items.value = items.value.filter(other => other !== item)
    stack.value = stack.value.filter(k => k !== id)
    save(kind)
    if (widgetRegistry[kind].instances === 'per-target') {
      if (widgetRegistry[kind].transientTarget) pinned.value.delete(id)
      saveLayers(kind)
    }
  }

  return { account, items, pinned, stack, get, placement, add, raise, close, move, resize, fold, toggleLayer, setTarget }
})
