import { computed, toValue, type MaybeRefOrGetter } from 'vue'
import { useWidgetStore } from '@/stores/widgets'
import { widgetRegistry, type WidgetKind } from './registry'

// Accept a getter for buttons reused across multiple targets in the same list.
export function useWidget(kind: MaybeRefOrGetter<WidgetKind>) {
  const store = useWidgetStore()
  const definition = computed(() => widgetRegistry[toValue(kind)])
  const instance = computed(() => store.get(toValue(kind)))
  const pinned = computed(() => store.pinned.has(toValue(kind)))
  function show(target = '') {
    store.add(toValue(kind), target)
  }
  function close() {
    store.close(toValue(kind))
  }
  function setTarget(target: string) {
    store.setTarget(toValue(kind), target)
  }
  return { definition, instance, pinned, show, close, setTarget }
}
