import { computed, onScopeDispose, ref, shallowRef, watch } from 'vue'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import type { WidgetKind } from './registry'
import { useWidget } from './useWidget'

// Create this in the app's Pinia store so it outlives its page. Only the
// presentation is persistent. A reload never revives a running resource.
export function useWidgetSession<T extends object>(kind: WidgetKind, hooks: {
  onClose: (resource: T) => void
  onDetach?: (resource: T) => void
  onRestore?: (resource: T) => void
}) {
  const session = useSessionStore()
  const store = useWidgetStore()
  const { instance, show, close } = useWidget(kind)
  const account = computed(() => session.authenticated && store.account)
  const floating = shallowRef<T | null>(null)
  const returnRequested = ref(false)

  function detach(resource: T) {
    if (!account.value || floating.value) return false
    show()
    if (!instance.value) return false
    floating.value = resource
    hooks.onDetach?.(resource)
    return true
  }

  function restore() {
    if (!account.value || !instance.value) return
    const resource = floating.value
    // Transfer ownership before removing the window. Closing the view must
    // not dispose a resource that the original app just reclaimed.
    floating.value = null
    close()
    if (resource) hooks.onRestore?.(resource)
    return resource
  }

  function disconnect() {
    returnRequested.value = false
    const resource = floating.value
    floating.value = null
    if (resource) hooks.onClose(resource)
  }

  watch(account, disconnect, { flush: 'sync' })
  watch(instance, current => { if (!current) disconnect() }, { flush: 'sync' })
  onScopeDispose(disconnect)
  return { account, floating, returnRequested, detach, restore, disconnect }
}
