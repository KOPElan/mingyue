import { computed, onScopeDispose, shallowReactive, shallowRef, watch } from 'vue'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import type { WidgetKind } from './registry'

// Only the layout persists. Keep resources and pending returns in memory,
// addressed by their exact target (including the legacy empty target).
export function useWidgetSession<T extends object>(kind: WidgetKind, hooks: {
  onClose: (resource: T) => void
  onDetach?: (resource: T) => void
  onRestore?: (resource: T) => void
}) {
  const session = useSessionStore()
  const store = useWidgetStore()
  const account = computed(() => session.authenticated && store.account)
  const floating = shallowReactive(new Map<string, T>())
  const returns = shallowRef<string[]>([])

  function detach(resource: T, target = '') {
    if (!account.value || floating.has(target) || returns.value.includes(target)) return false
    store.add(kind, target)
    if (!store.get(kind, target)) return false
    floating.set(target, resource)
    hooks.onDetach?.(resource)
    return true
  }

  function requestReturn(target: string) {
    if (!account.value || !store.get(kind, target)) return false
    if (!returns.value.includes(target)) returns.value = [...returns.value, target]
    return true
  }

  function release(target: string) {
    if (returns.value.includes(target)) returns.value = returns.value.filter(id => id !== target)
    const resource = floating.get(target)
    floating.delete(target)
    return resource
  }

  function restore(target = '') {
    if (!account.value || !store.get(kind, target)) return
    // Remove ownership before the close watcher runs.
    const resource = release(target)
    store.close(kind, target)
    if (resource) hooks.onRestore?.(resource)
    return resource ?? null
  }

  function disconnect() {
    returns.value = []
    for (const target of floating.keys()) {
      const resource = release(target)
      if (resource) hooks.onClose(resource)
    }
  }

  watch(account, disconnect, { flush: 'sync' })
  watch(() => store.items.filter(item => item.kind === kind).map(item => item.target), targets => {
    for (const target of new Set([...floating.keys(), ...returns.value])) {
      if (targets.includes(target)) continue
      const resource = release(target)
      if (resource) hooks.onClose(resource)
    }
  }, { flush: 'sync' })
  onScopeDispose(disconnect)
  return { account, floating, returns, requestReturn, detach, restore, disconnect }
}
