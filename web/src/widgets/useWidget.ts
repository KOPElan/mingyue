import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useWidgetStore, widgetKey } from '@/stores/widgets'
import { widgetRegistry, type WidgetKind } from './registry'

// Accept a getter for buttons reused across multiple targets in the same list.
export function useWidget(kind: MaybeRefOrGetter<WidgetKind>, target?: MaybeRefOrGetter<string | undefined>) {
  const store = useWidgetStore()
  const definition = computed(() => widgetRegistry[toValue(kind)])
  const instance = computed(() => store.get(toValue(kind), toValue(target)))
  const pinned = computed(() => instance.value?.above ?? store.pinned.has(widgetKey({ kind: toValue(kind), target: toValue(target) ?? '' })))
  function show(id = toValue(target) ?? '') {
    store.add(toValue(kind), id)
  }
  function close() {
    store.close(toValue(kind), toValue(target))
  }
  function setTarget(target: string) {
    store.setTarget(toValue(kind), target)
  }
  return { definition, instance, pinned, show, close, setTarget }
}
