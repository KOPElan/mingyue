import { computed, ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { t } from '@/i18n'
import { useSessionStore } from './session'
import { useToastStore } from './toast'

// Each built-in provides one reusable surface. A target is a navigation hint,
// never a permission to read a resource or a token to resume a live session.
export const widgetNames = {
  note: 'notes.sticky',
  approvals: 'widget.approvalsTitle',
  files: 'app.files.title',
  terminal: 'app.terminal.title',
} as const
export type WidgetKind = keyof typeof widgetNames
export type WidgetSize = { width: number; height: number }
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

function validTarget(kind: WidgetKind, target: unknown): target is string {
  if (typeof target !== 'string') return false
  if (kind === 'note') return /^[a-f0-9]{32}$/.test(target)
  if (kind === 'files') return !target || (target.startsWith('/') && target.length <= 4096 && !target.includes('\0'))
  return target === ''
}

export const useWidgetStore = defineStore('widgets', () => {
  const session = useSessionStore()
  const toast = useToastStore()
  const account = computed(() => session.user && `${session.user.id}.${session.user.created_at}`)
  const items = ref<WidgetInstance[]>([])
  const pinned = ref(new Set<WidgetKind>())
  const stack = ref<WidgetKind[]>([])

  // Keep the existing sticky-note device key. Only restore known fields, never
  // serialized component names, task data, note bodies or terminal state.
  function key(kind: WidgetKind) {
    return (kind === 'note' ? 'mingyue.sticky.' : `mingyue.widgets.${kind}.`) + account.value
  }
  watch(account, owner => {
    const restored: WidgetInstance[] = []
    pinned.value.clear()
    if (owner) for (const kind of Object.keys(widgetNames) as WidgetKind[]) {
      try {
        const name = key(kind)
        const above = localStorage.getItem(name + '.layer') === 'pinned'
        if (above) pinned.value.add(kind)
        const raw = localStorage.getItem(name)
        if (!raw) continue
        const prefs = JSON.parse(raw)
        if (!validTarget(kind, prefs.id)) continue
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
    if (!get(kind)) items.value.push(item)
    raise(kind)
    save(item)
    if (kind !== 'note') toast.info(t(item.above ? 'widget.onTop' : 'widget.onDesktop'))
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
    if (!account.value) return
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
    items.value = items.value.filter(item => item.kind !== kind)
    stack.value = stack.value.filter(k => k !== kind)
    if (!account.value) return
    try { localStorage.removeItem(key(kind)) } catch { /* Best effort. */ }
  }

  return { account, items, pinned, stack, get, add, raise, close, move, resize, fold, toggleLayer, setTarget }
})
