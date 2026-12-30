<template>
  <WidgetFrame :widget="widget" :title="title"
    :open-label="t(canOpenTask ? 'agents.openTaskDetail' : 'agents.openHub')" @open="open">
    <template #actions>
      <MyButton type="button" size="icon-sm" variant="ghost" :aria-label="t('common.refresh')"
        :title="t('common.refresh')" :disabled="busy" @click="retry">
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': busy }" />
      </MyButton>
    </template>
    <div class="min-h-0 min-w-0 overflow-y-auto overscroll-contain px-3.5 py-3 text-xs text-muted" :aria-busy="busy">
      <p v-if="failed" role="alert" class="text-warning">{{ t('widget.recordUnavailable') }}</p>
      <p v-else-if="data === null" role="status">{{ t('agents.lockedTitle') }}</p>
      <p v-else-if="!task || !data" role="status">{{ t('common.loading') }}</p>
      <div v-else class="space-y-2.5">
        <button type="button" class="group block w-full space-y-1.5 text-left" @click="open">
          <span class="flex items-center gap-1.5">
            <span class="truncate" dir="auto">{{ task.project_name || 'Agent Hub' }}</span>
            <span class="font-mono shrink-0">#{{ task.seq_no }}</span>
            <span class="ml-auto rounded-full px-2 py-0.5 shrink-0" :class="statusBadgeClass(task.status)">
              {{ taskStatusLabel(task) }}
            </span>
          </span>
          <span class="line-clamp-2 wrap-anywhere text-sm font-semibold text-fg group-hover:underline" dir="auto">{{ task.title }}</span>
        </button>
        <MyPanel sub class="rounded-xl p-2.5 space-y-1.5">
          <div class="flex flex-wrap items-center gap-x-2 gap-y-1">
            <span class="inline-flex items-center gap-1">
              <Activity class="size-3.5 my-accent-text" :class="{ 'animate-pulse': live && !live.offline }" />
              {{ t('widget.agentTaskLatest') }}
            </span>
            <span v-if="live?.count" class="ml-auto">{{ t('agents.stepsCount', { count: live.count }) }}</span>
            <span v-else-if="data.result" class="ml-auto" :class="{ 'text-warning': data.result !== 'completed' }">
              {{ runStatusLabel(data.result) }}
            </span>
          </div>
          <p v-if="task.queue" class="leading-relaxed">{{ queueMessage(task.queue.pause_reason) }}</p>
          <p v-else-if="task.status === 'waiting_approval'" class="text-warning">{{ t('agents.approvalRequired') }}</p>
          <p v-else-if="live?.step" class="line-clamp-2 wrap-anywhere my-accent-text" dir="auto">{{ live.step }}</p>
          <p v-if="snippet" class="line-clamp-4 wrap-anywhere whitespace-pre-wrap leading-relaxed text-fg" dir="auto">{{ snippet }}</p>
        </MyPanel>
        <div class="flex items-center gap-2">
          <span v-if="task.active_agent" class="truncate" dir="auto">@{{ task.active_agent }}</span>
          <span v-else class="truncate">{{ t('agents.entries', { count: task.entry_count }) }}</span>
          <button type="button" class="ml-auto inline-flex shrink-0 items-center gap-1 my-accent-text hover:underline" @click="open">
            {{ t('agents.openTaskDetail') }} <ArrowUpRight class="size-3.5" />
          </button>
        </div>
        <p v-if="live?.offline" role="status" class="text-warning">{{ t('widget.agentTaskPaused') }}</p>
        <p v-else-if="!telemetry.sseConnected && !busy" role="status">{{ t('widget.approvalsOffline') }}</p>
      </div>
    </div>
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, onScopeDispose, ref, shallowRef, watch } from 'vue'
import { Activity, ArrowUpRight, RefreshCw } from 'lucide-vue-next'
import { MyButton, MyPanel } from '@mingyue-ui/vue'
import { apiClient } from '@/api/client'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { useI18n } from '@/i18n'
import { useAgentTaskStreams } from '@/stores/agentTaskStreams'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore, type WidgetInstance } from '@/stores/widgets'
import { plainMentions } from '@/utils/agentTasks'
import { isEntryRunning, isTaskBusy, queueMessage, runStatusLabel, statusBadgeClass, taskStatusLabel } from '@/utils/agentTaskStatus'
import { useWidgetRecord } from '@/widgets/useWidgetRecord'
import WidgetFrame from './WidgetFrame.vue'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const { openAppTarget } = useAppNavigation()
const session = useSessionStore()
const widgets = useWidgetStore()
const owner = widgets.account
const telemetry = useTelemetryStore()
const streams = useAgentTaskStreams()
const finished = ref(0)
const tick = telemetry.recordTick('agents', () => props.widget.target)

const { data, busy, active, failed, refresh } = useWidgetRecord({
  widget: () => props.widget,
  tick: () => tick() + finished.value,
  invalidate: () => telemetry.featuresTick,
  async load(id, signal) {
    // Task history remains readable after disabling the feature. Gate it first.
    if (!await streams.enabled(telemetry.featuresTick, signal) || signal.aborted) return null
    const { data } = await apiClient.GET('/api/v1/agents/tasks/{id}', { params: { path: { id } }, signal, cache: 'no-store' })
    if (data?.task?.id !== id) throw new Error('Unavailable')
    const entries = data.entries ?? []
    const running = isTaskBusy(data.task.status) && entries.find(entry => entry.kind === 'agent_reply' && isEntryRunning(entry))
    const latest = entries.at(-1)
    const result = latest?.kind === 'agent_reply' && !isEntryRunning(latest) ? latest.run_status : undefined
    const content = latest?.content?.trim() || data.task.body || ''
    const { project_name, seq_no, title, status, queue, active_agent, entry_count } = data.task
    return {
      task: { id, project_name, seq_no, title, status, queue, active_agent, entry_count },
      entryId: running ? running.id : 0,
      result: result === 'queued' ? undefined : result,
      snippet: plainMentions(content.slice(0, 320)),
    }
  },
})
const task = computed(() => data.value?.task)
const title = computed(() => {
  if (!props.widget.collapsed) return t('widget.agentTaskTitle')
  return task.value?.title || t('widget.agentTaskTitle') + ' #' + props.widget.target
})
const canOpenTask = computed(() => data.value !== null && !failed.value && (active.value || props.widget.collapsed))
function open() {
  if (!session.authenticated || !owner || owner !== widgets.account) return
  openAppTarget(canOpenTask.value ? '/apps/agents?task=' + props.widget.target : '/apps/agents')
}

const subscription = shallowRef<ReturnType<typeof streams.follow>>()
const live = computed(() => subscription.value?.progress)
const snippet = computed(() => live.value?.text.trim().slice(-180) || data.value?.snippet)
let currentEntry = 0
function stop() {
  subscription.value?.close()
  subscription.value = undefined
  currentEntry = 0
}
function retry() {
  if (live.value?.offline) stop()
  void refresh()
}

// Only subscribe after refreshing a resumed widget. Keep the same connection
// across ordinary summary ticks, which can concern entirely different tasks.
watch([active, data], ([enabled, snapshot]) => {
  if (!enabled || !snapshot?.entryId) return stop()
  if (busy.value || currentEntry === snapshot.entryId) return
  stop()
  currentEntry = snapshot.entryId
  subscription.value = streams.follow(snapshot.task.id, currentEntry)
})
watch(() => live.value?.ended, ended => { if (ended) finished.value++ })
onScopeDispose(stop)
</script>
