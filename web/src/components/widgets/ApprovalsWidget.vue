<template>
  <WidgetFrame :widget="widget" :title="title" :icon="ShieldAlert"
    :open-label="t(latest ? 'agents.openTaskDetail' : 'agents.openHub')" @open="open">
    <template #actions>
      <MyButton type="button" size="icon-sm" variant="ghost" :aria-label="t('common.refresh')"
        :title="t('common.refresh')" :disabled="busy" @click="refresh">
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': busy }" />
      </MyButton>
    </template>
    <div class="min-h-0 min-w-0 overflow-y-auto overscroll-contain px-3.5 py-3 text-xs text-muted" :aria-busy="busy">
      <p v-if="failed" role="alert" class="text-warning">{{ t('widget.approvalsFailed') }}</p>
      <p v-else-if="!snapshot" role="status">{{ t('common.loading') }}</p>
      <p v-else-if="!snapshot.enabled" role="status">{{ t('agents.lockedTitle') }}</p>
      <p v-else-if="!count" role="status" class="flex items-center gap-2">
        <CircleCheck class="size-4 shrink-0 text-emerald-400" />
        {{ t('widget.approvalsEmpty') }}
      </p>
      <button v-else-if="latest" type="button" class="group block w-full text-left space-y-1.5" @click="open">
        <span class="flex items-center gap-1.5">
          <span class="truncate" dir="auto">{{ latest.project_name || 'Agent Hub' }}</span>
          <span class="font-mono shrink-0">#{{ latest.seq_no }}</span>
        </span>
        <span class="line-clamp-2 break-words text-sm font-medium text-fg" dir="auto">{{ latest.title }}</span>
        <span class="inline-flex items-center gap-1 my-accent-text group-hover:underline">
          {{ t('agents.openTaskDetail') }} <ArrowUpRight class="size-3.5" />
        </span>
      </button>
      <MyButton v-else type="button" size="xs" variant="soft" @click="open">{{ t('agents.openHub') }}</MyButton>
      <p v-if="!telemetry.sseConnected && !busy" role="status" class="mt-2">{{ t('widget.approvalsOffline') }}</p>
    </div>
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { ArrowUpRight, CircleCheck, RefreshCw, ShieldAlert } from 'lucide-vue-next'
import { MyButton } from '@mingyue-ui/vue'
import { apiClient, type Schemas } from '@/api/client'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { useI18n } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore, type WidgetInstance } from '@/stores/widgets'
import WidgetFrame from './WidgetFrame.vue'

defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const session = useSessionStore()
const telemetry = useTelemetryStore()
const { openAppTarget } = useAppNavigation()
const widgets = useWidgetStore()
// WidgetHost remounts per account. An outgoing instance must not fetch for its successor.
const owner = widgets.account
const active = computed(() => session.authenticated && !!owner && widgets.account === owner)
const snapshot = shallowRef<Schemas['AgentsSummaryOutputBody']>()
const count = computed(() => snapshot.value?.enabled ? snapshot.value.summary.waiting_approval_count : 0)
const latest = computed(() => count.value > 0 ? snapshot.value?.latest_waiting : undefined)
const title = computed(() => snapshot.value?.enabled
  ? t('widget.approvalsCount', { count: count.value })
  : t('widget.approvalsTitle'))

function open() {
  const id = latest.value?.id
  if (active.value) openAppTarget(id ? `/apps/agents?task=${id}` : '/apps/agents')
}

const busy = ref(false)
const failed = ref(false)
let request: AbortController | undefined
let timer: ReturnType<typeof setTimeout> | undefined
let dirty = false

function stop() {
  clearTimeout(timer)
  timer = undefined
  request?.abort()
  request = undefined
  dirty = false
  busy.value = false
}

async function refresh() {
  clearTimeout(timer)
  timer = undefined
  if (!active.value || document.hidden) return
  if (request) {
    dirty = true
    return
  }
  request = new AbortController()
  const { signal } = request
  busy.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/agents/summary', {
      params: { query: { include_latest: true } }, cache: 'no-store', signal,
    })
    if (signal.aborted || dirty) return
    snapshot.value = data
    failed.value = !data
  } catch {
    if (signal.aborted || dirty) return
    snapshot.value = undefined
    failed.value = true
  } finally {
    if (!signal.aborted) {
      request = undefined
      busy.value = false
      if (dirty) {
        dirty = false
        void refresh()
      }
    }
  }
}

// A single transition emits both agent.summary.updated and agent.task.updated.
// Coalesce that pair and reconcile once after an in-flight request.
watch(() => telemetry.agentsTick, () => {
  if (active.value && !document.hidden && timer === undefined) timer = setTimeout(refresh, 120)
})
watch(() => telemetry.sseConnected, connected => {
  if (connected) reconcile()
})

function reconcile() {
  stop()
  void refresh()
}

watch([active, () => telemetry.featuresTick], () => {
  snapshot.value = undefined
  failed.value = false
  reconcile()
}, { immediate: true, flush: 'sync' })

document.addEventListener('visibilitychange', reconcile)
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', reconcile)
  stop()
})
</script>
