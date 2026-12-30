import { defineStore } from 'pinia'
import { watch } from 'vue'
import { createTerminalSession, type TerminalSession } from '@/utils/terminalSession'
import { t } from '@/i18n'
import { useWidgetSession } from '@/widgets/useWidgetSession'
import { useTelemetryStore } from './telemetry'
import { useWidgetStore } from './widgets'

export const useTerminalSessions = defineStore('terminalSessions', () => {
  const telemetry = useTelemetryStore()
  const widgets = useWidgetStore()
  const { account, floating, returns, requestReturn, detach: transfer, restore, disconnect } = useWidgetSession<TerminalSession>(
    'terminal', { onClose: tab => tab.dispose() },
  )
  let serial = 0

  function create(fontSize: number, target?: string) {
    return createTerminalSession(++serial, fontSize, target)
  }

  function detach(tab: TerminalSession) {
    if (widgets.get('terminal', tab.widgetTarget)) return false
    return transfer(tab, tab.widgetTarget)
  }

  function reconnectTarget(target: string, fontSize: number) {
    if (!account.value || returns.value.includes(target) || !widgets.get('terminal', target)) return
    if (!floating.has(target)) floating.set(target, create(fontSize, target))
    return floating.get(target)
  }

  function takeBack(target: string, fontSize: number) {
    const tab = restore(target)
    if (tab !== null) return tab
    // A saved layout has no socket. Manual reconnect starts a new shell.
    const placeholder = create(fontSize, target)
    placeholder.closeReason = t('widget.terminalRestore')
    return placeholder
  }

  watch(account, () => { serial = 0 }, { flush: 'sync' })
  watch(() => telemetry.features.find((f) => f.id === 'terminal')?.enabled, enabled => {
    if (enabled === false) disconnect()
  }, { flush: 'sync' })

  return { account, floating, returns, requestReturn, create, detach, reconnectTarget, takeBack, disconnect }
})
