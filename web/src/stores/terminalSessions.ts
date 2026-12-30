import { defineStore } from 'pinia'
import { computed, onScopeDispose, ref, shallowRef, watch } from 'vue'
import { createTerminalSession, type TerminalSession } from '@/utils/terminalSession'
import { t } from '@/i18n'
import { useSessionStore } from './session'
import { useWidgetStore } from './widgets'
import { useTelemetryStore } from './telemetry'

// Only a detached tab lives beyond TerminalPage. Nothing from this store is
// persisted: restoring the widget's layout never restores a terminal ticket.
export const useTerminalSessions = defineStore('terminalSessions', () => {
  const session = useSessionStore()
  const widgets = useWidgetStore()
  const telemetry = useTelemetryStore()
  const account = computed(() => session.authenticated && widgets.account)
  const floating = shallowRef<TerminalSession | null>(null)
  const returnRequested = ref(false)
  let serial = 0

  function create(fontSize: number) {
    return createTerminalSession(++serial, fontSize)
  }

  function detach(tab: TerminalSession) {
    if (!account.value || floating.value) return false
    widgets.add('terminal')
    if (!widgets.get('terminal')) return false
    floating.value = tab
    return true
  }

  function takeBack(fontSize: number) {
    if (!account.value || !widgets.get('terminal')) return
    // A restored layout has no live session. Return a disconnected tab that
    // requires the same explicit reconnect as the widget.
    const tab = floating.value ?? create(fontSize)
    if (!floating.value) tab.closeReason = t('widget.terminalRestore')
    floating.value = null
    returnRequested.value = false
    widgets.close('terminal')
    return tab
  }

  function disconnect() {
    returnRequested.value = false
    floating.value?.dispose()
    floating.value = null
  }

  watch(account, () => {
    disconnect()
    serial = 0
  }, { flush: 'sync' })
  watch(() => !!widgets.get('terminal'), (present) => {
    if (!present) disconnect()
  }, { flush: 'sync' })
  watch(() => telemetry.features.find((f) => f.id === 'terminal')?.enabled, enabled => {
    if (enabled === false) disconnect()
  }, { flush: 'sync' })
  onScopeDispose(disconnect)

  return { account, floating, returnRequested, create, detach, takeBack, disconnect }
})
