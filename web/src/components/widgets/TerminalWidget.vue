<template>
  <WidgetFrame :widget="widget" :title="title" :icon="TerminalIcon"
    :open-label="t('widget.terminalReturn')" :on-dismiss="dismiss" @open="returnToApp">
    <template #actions>
      <span v-if="live" role="status" class="size-2 rounded-full mx-1 shrink-0"
        :class="tab?.state === 'connected' ? 'bg-emerald-400' : 'bg-amber-400 animate-pulse'"
        :aria-label="t(tab?.state === 'connected' ? 'term.connected' : 'term.connecting')" />
    </template>
    <div class="keep-light-text app-code-surface flex flex-col flex-1 min-h-0 overflow-hidden" @keydown.stop>
      <div v-if="tab" class="relative min-h-0 flex-1 overflow-hidden">
        <TerminalViewport :session="tab" />
      </div>
      <div v-if="!live" class="flex gap-2 p-3 text-xs text-zinc-300 items-center overflow-y-auto"
        :class="tab ? 'justify-between' : 'flex-1 flex-col justify-center text-center'">
        <TerminalIcon v-if="!tab" class="size-7 text-zinc-500" />
        <span role="status" class="min-w-0 break-words">
          {{ issue || tab?.closeReason || t('widget.terminalRestore') }}
        </span>
        <MyButton variant="primary" size="sm" class="shrink-0" :disabled="checking" @click="reconnect">
          <RotateCw class="size-3.5" :class="{ 'animate-spin': checking }" />{{ t('term.reconnect') }}
        </MyButton>
      </div>
    </div>
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { MyButton } from '@mingyue-ui/vue'
import { RotateCw, Terminal as TerminalIcon } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import { confirmAction } from '@/composables/useAppDialog'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { useTelemetryStore } from '@/stores/telemetry'
import { useTerminalSessions } from '@/stores/terminalSessions'
import { useWidgetStore, type WidgetInstance } from '@/stores/widgets'
import { t } from '@/i18n'
import TerminalViewport from '@/components/TerminalViewport.vue'
import WidgetFrame from './WidgetFrame.vue'

defineProps<{ widget: WidgetInstance }>()
const sessions = useTerminalSessions()
const telemetry = useTelemetryStore()
const widgets = useWidgetStore()
const { openAppTarget } = useAppNavigation()
const tab = computed(() => sessions.floating)
const title = computed(() => tab.value ? t('term.tabTitle', { number: tab.value.id }) : t('app.terminal.title'))
const live = computed(() => tab.value?.state === 'connected' || tab.value?.state === 'connecting')
const checking = ref(false)
const issue = ref('')
let pending: AbortController | undefined

function returnToApp() {
  if (!sessions.account) return
  sessions.returnRequested = true
  openAppTarget('/apps/terminal')
}

async function dismiss() {
  const current = tab.value
  if (live.value && !await confirmAction(t('widget.terminalClose'))) return
  if (current === tab.value) widgets.close('terminal')
}

// A saved widget is presentation only. Never fetch a ticket until an explicit
// reconnect and a fresh capability check for this account.
async function reconnect() {
  if (!sessions.account || live.value || checking.value) return
  const request = new AbortController()
  pending = request
  checking.value = true
  issue.value = ''
  try {
    const { data, error } = await apiClient.GET('/api/v1/terminal/status', { signal: request.signal, cache: 'no-store' })
    if (request.signal.aborted || !widgets.get('terminal') || sessions.returnRequested) return
    if (error || !data) issue.value = extractApiError(error, t('term.statusError'))
    else if (!data.enabled) issue.value = t('gate.lockedTitle', { name: t('feat.terminal.title') })
    else if (!data.supported) issue.value = t('term.linuxOnlyTitle')
    else if (data.active_sessions >= data.max_sessions) issue.value = t('term.limit', { max: data.max_sessions })
    else {
      const current = sessions.floating ?? sessions.create(14)
      sessions.floating = current
      await nextTick()
      if (!request.signal.aborted && current === tab.value) await current.connect(true)
    }
  } catch {
    if (!request.signal.aborted) issue.value = t('term.statusError')
  } finally {
    if (pending === request) checking.value = false
  }
}

function cancelPending() {
  pending?.abort()
  pending = undefined
  checking.value = false
  issue.value = ''
}
watch([() => sessions.account, () => widgets.get('terminal')], cancelPending, { flush: 'sync' })
watch(() => telemetry.features.find((f) => f.id === 'terminal')?.enabled, enabled => {
  if (enabled === false) cancelPending()
}, { flush: 'sync' })
onBeforeUnmount(() => {
  cancelPending()
  sessions.disconnect()
})
</script>
