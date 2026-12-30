import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'
import type { WidgetInstance, WidgetSize } from '@/stores/widgets'

type Point = { x: number; y: number }
type Gesture = 'move' | 'resize'
interface Layout {
  widget: () => WidgetInstance
  minimum: WidgetSize
  initial: (limit: Point, width: number) => Point
  move: (point: Point) => void
  resize: (size: WidgetSize | null, anchor?: Point) => void
}

// The fixed frame accounts for the safe area, Dock and software keyboard.
// A smaller viewport only limits the rendered layout, never the saved preference.
export function useFloatingPosition(
  frame: Ref<HTMLElement | undefined>, panel: Ref<HTMLElement | undefined>, layout: Layout,
) {
  const bounds = ref({ width: 0, height: 0 })
  const measured = ref({ width: 0, height: 0 })
  const ready = computed(() => bounds.value.width > 0 && bounds.value.height > 0)
  const preview = ref<{ point: Point; size?: WidgetSize } | null>(null)
  let drag: { id: number; mode: Gesture; start: Point; anchor: Point; size: WidgetSize } | undefined
  let observer: ResizeObserver | undefined

  function measure() {
    if (!frame.value || !panel.value || !frame.value.clientWidth) return
    bounds.value = { width: frame.value.clientWidth, height: frame.value.clientHeight }
    measured.value = { width: panel.value.offsetWidth, height: panel.value.offsetHeight }
  }

  function fit(size: WidgetSize, anchor = { x: 0, y: 0 }): WidgetSize {
    return {
      width: Math.min(bounds.value.width - anchor.x, Math.max(layout.minimum.width, Math.round(size.width))),
      height: Math.min(bounds.value.height - anchor.y, Math.max(layout.minimum.height, Math.round(size.height))),
    }
  }

  const size = computed(() => {
    const widget = layout.widget()
    const desired = preview.value?.size ?? widget.size
    return desired && !widget.collapsed && ready.value ? fit(desired) : null
  })
  const limit = computed(() => {
    const card = size.value ?? measured.value
    return {
      x: Math.max(0, bounds.value.width - card.width),
      y: Math.max(0, bounds.value.height - card.height),
    }
  })
  const point = computed(() => {
    const preferred = preview.value?.point ?? layout.widget().position ?? layout.initial(limit.value, bounds.value.width)
    return {
      x: Math.max(0, Math.min(limit.value.x, preferred.x)),
      y: Math.max(0, Math.min(limit.value.y, preferred.y)),
    }
  })

  function start(event: PointerEvent, mode: Gesture = 'move') {
    if (!ready.value || event.button !== 0 || !event.isPrimary || drag) return
    const handle = event.currentTarget as HTMLElement
    handle.setPointerCapture(event.pointerId)
    drag = {
      id: event.pointerId, mode, start: { x: event.clientX, y: event.clientY },
      anchor: point.value, size: size.value ?? measured.value,
    }
  }

  function move(event: PointerEvent) {
    if (!drag || event.pointerId !== drag.id) return
    const { mode, start, anchor, size } = drag
    const dx = event.clientX - start.x
    const dy = event.clientY - start.y
    // Freeze the top left even when the default placement follows the right or bottom edge.
    preview.value = mode === 'move'
      ? { point: { x: anchor.x + dx, y: anchor.y + dy } }
      : { point: anchor, size: fit({ width: size.width + dx, height: size.height + dy }, anchor) }
  }

  function finish(event: PointerEvent) {
    if (!drag || event.pointerId !== drag.id) return
    if (event.type === 'pointerup' && preview.value) {
      if (drag.mode === 'move') layout.move(point.value)
      else if (size.value) layout.resize(size.value, point.value)
    }
    preview.value = null
    drag = undefined
  }

  function nudge(event: KeyboardEvent, mode: Gesture = 'move') {
    if (drag || !ready.value) return
    const step = event.shiftKey ? 32 : 8
    const dx = event.key === 'ArrowRight' ? step : event.key === 'ArrowLeft' ? -step : 0
    const dy = event.key === 'ArrowDown' ? step : event.key === 'ArrowUp' ? -step : 0
    if (!dx && !dy) return
    event.preventDefault()
    event.stopPropagation()
    if (mode === 'resize') {
      const current = size.value ?? measured.value
      layout.resize(fit({ width: current.width + dx, height: current.height + dy }, point.value), point.value)
    } else {
      layout.move({
        x: Math.max(0, Math.min(limit.value.x, point.value.x + dx)),
        y: Math.max(0, Math.min(limit.value.y, point.value.y + dy)),
      })
    }
  }

  onMounted(() => {
    measure()
    observer = new ResizeObserver(measure)
    observer.observe(frame.value!)
    observer.observe(panel.value!)
  })
  onBeforeUnmount(() => observer?.disconnect())
  return { point, size, ready, start, move, finish, nudge }
}
