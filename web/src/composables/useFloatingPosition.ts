import { computed, onBeforeUnmount, onMounted, ref, type Ref } from 'vue'

type Point = { x: number; y: number }

// The movable surface has its own fixed, safe-area-aware containing block.
// Clamp its presentation on resize without overwriting the user's preferred desktop position.
export function useFloatingPosition(
  frame: Ref<HTMLElement | undefined>, panel: Ref<HTMLElement | undefined>,
  preferred: () => Point | null, save: (point: Point) => void,
  initial: (limit: Point, width: number) => Point,
) {
  const ready = ref(false)
  const width = ref(0)
  const limit = ref({ x: 0, y: 0 })
  const temporary = ref<Point | null>(null)
  let drag: (Point & { id: number }) | undefined
  let observer: ResizeObserver | undefined

  function measure() {
    if (!frame.value || !panel.value || !frame.value.clientWidth) return
    width.value = frame.value.clientWidth
    limit.value = {
      x: Math.max(0, frame.value.clientWidth - panel.value.offsetWidth),
      y: Math.max(0, frame.value.clientHeight - panel.value.offsetHeight),
    }
    ready.value = true
  }

  function clamp({ x, y }: Point): Point {
    return {
      x: Math.max(0, Math.min(limit.value.x, x)),
      y: Math.max(0, Math.min(limit.value.y, y)),
    }
  }

  const point = computed(() => clamp(temporary.value ?? preferred() ?? initial(limit.value, width.value)))

  function start(event: PointerEvent) {
    if (event.button !== 0 || !event.isPrimary || drag) return
    const handle = event.currentTarget as HTMLElement
    handle.setPointerCapture(event.pointerId)
    drag = { id: event.pointerId, x: event.clientX - point.value.x, y: event.clientY - point.value.y }
  }

  function move(event: PointerEvent) {
    if (event.pointerId !== drag?.id) return
    temporary.value = { x: event.clientX - drag.x, y: event.clientY - drag.y }
  }

  function finish(event: PointerEvent) {
    if (event.pointerId !== drag?.id) return
    if (temporary.value) save(point.value)
    temporary.value = null
    drag = undefined
  }

  function nudge(event: KeyboardEvent) {
    const { x, y } = point.value
    const step = event.shiftKey ? 32 : 8
    switch (event.key) {
      case 'ArrowLeft': save(clamp({ x: x - step, y })); break
      case 'ArrowRight': save(clamp({ x: x + step, y })); break
      case 'ArrowUp': save(clamp({ x, y: y - step })); break
      case 'ArrowDown': save(clamp({ x, y: y + step })); break
      default: return
    }
    event.preventDefault()
    event.stopPropagation()
  }

  onMounted(() => {
    measure()
    observer = new ResizeObserver(measure)
    observer.observe(frame.value!)
    observer.observe(panel.value!)
  })
  onBeforeUnmount(() => observer?.disconnect())
  return { point, ready, start, move, finish, nudge }
}
