import { defineStore } from 'pinia'
import { watch } from 'vue'
import { createTerminalSession, type TerminalSession } from '@/utils/terminalSession'
import { t } from '@/i18n'
import { useWidgetSession } from '@/widgets/useWidgetSession'
import { useTelemetryStore } from './telemetry'

export const useTerminalSessions = defineStore('terminalSessions', () => {
  const telemetry = useTelemetryStore()
  const { account, floating, returnRequested, detach, restore, disconnect } = useWidgetSession<TerminalSession>(
    'terminal', { onClose: tab => tab.dispose() },
  )
  let serial = 0

  function create(fontSize: number) {
    return createTerminalSession(++serial, fontSize)
  }

  function takeBack(fontSize: number) {
    const tab = restore()
    if (tab !== null) return tab
    // A saved layout has no socket. Manual reconnect starts a new shell.
    const placeholder = create(fontSize)
    placeholder.closeReason = t('widget.terminalRestore')
    return placeholder
  }

  watch(account, () => { serial = 0 }, { flush: 'sync' })
  watch(() => telemetry.features.find((f) => f.id === 'terminal')?.enabled, enabled => {
    if (enabled === false) disconnect()
  }, { flush: 'sync' })

  return { account, floating, returnRequested, create, detach, takeBack, disconnect }
})
