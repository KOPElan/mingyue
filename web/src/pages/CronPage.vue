<template>
  <div class="space-y-4">
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderPortal position="center">
      <SearchInput
        v-model="searchQuery"
        variant="glass"
        :placeholder="t('ops.searchCron')"
        class="w-full max-w-md min-w-0"
      />
    </AppHeaderPortal>

    <!-- 顶部悬浮液态水晶状态与操作栏 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="glass-capsule h-[38px] px-3.5 inline-flex items-center gap-2 text-xs">
        <Clock class="w-3.5 h-3.5 text-teal-400 shrink-0" />
        <span class="text-zinc-200 font-medium truncate">
          {{ t('ops.cronZeroPrivBadge', { user: cronOSUser || 'mingyue' }) }}
        </span>
        <div class="h-3.5 w-px bg-[var(--canvas-border)] shrink-0" />
        <span class="text-zinc-300 font-mono font-medium tabular-nums">
          {{ filteredCronTasks.length }}
        </span>
      </div>

      <button type="button" class="btn-primary h-[38px] px-4 shrink-0" @click="openCronModal()">
        <Plus class="w-3.5 h-3.5" />
        <span>{{ t('ops.cronNew') }}</span>
      </button>
    </div>

    <!-- 任务列表卡片 -->
    <section class="app-panel rounded-2xl p-4 sm:p-5 space-y-4">
      <div v-if="!initialized" class="py-12 flex flex-col items-center justify-center gap-2.5">
        <Loader2 class="w-5 h-5 ui-accent-text animate-spin" />
        <span class="text-xs sm:text-sm text-zinc-400">{{ t('common.loading') }}</span>
      </div>

      <div v-else-if="filteredCronTasks.length === 0" class="py-12 text-center space-y-3">
        <Clock class="w-10 h-10 text-zinc-500 mx-auto" />
        <p class="text-sm text-zinc-400">{{ t('ops.cronEmpty') }}</p>
        <button type="button" class="btn-primary btn-sm" @click="openCronModal()">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('ops.cronNew') }}</span>
        </button>
      </div>

      <div v-else class="space-y-3">
        <div
          v-for="task in filteredCronTasks"
          :key="task.id"
          class="app-subpanel rounded-2xl p-4 space-y-3 hover:border-white/15 transition-colors"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-white">{{ task.name }}</span>
                <span
                  class="px-2 py-0.5 rounded-md font-mono text-[11px] bg-white/8 text-sky-300 border border-white/10"
                >
                  {{ task.schedule }}
                </span>
                <span class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-300 uppercase">
                  {{ task.kind === 'webhook' ? t('ops.cronKindWebhook') : t('ops.cronKindShell') }}
                </span>
                <span
                  v-if="task.last_status"
                  class="px-2 py-0.5 rounded-full text-[10px] font-medium"
                  :class="cronStatusBadgeClass(task.last_status)"
                >
                  {{ cronStatusLabel(task.last_status) }}
                </span>
              </div>

              <div class="text-xs font-mono text-zinc-300 truncate bg-[var(--canvas-surface)] rounded-lg px-2.5 py-1.5 border border-[var(--canvas-border)]">
                <template v-if="task.kind === 'webhook'">
                  {{ task.webhook_method }} {{ task.webhook_url }}
                </template>
                <template v-else>
                  {{ task.command }}
                </template>
              </div>

              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 text-[11px] text-zinc-400">
                <span v-if="task.enabled && task.next_run_at">
                  {{ t('ops.cronNextRun', { time: formatTime(task.next_run_at) }) }}
                </span>
                <span v-else class="text-zinc-500">{{ t('ops.cronDisabled') }}</span>
                <span>
                  {{
                    task.last_run_at
                      ? t('ops.cronLastRun', { time: formatTime(task.last_run_at), ms: task.last_duration_ms })
                      : t('ops.cronNeverRun')
                  }}
                </span>
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-2 shrink-0">
              <label class="relative inline-flex items-center cursor-pointer select-none">
                <input
                  type="checkbox"
                  class="sr-only peer"
                  :checked="task.enabled"
                  @change="toggleCronTask(task)"
                />
                <div class="ui-toggle-track w-10 h-5 rounded-full relative after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5" />
              </label>

              <button
                type="button"
                class="btn-soft btn-xs"
                :disabled="runningCronId === task.id"
                @click="runCronNow(task)"
              >
                <Play class="w-3 h-3" :class="runningCronId === task.id ? 'animate-pulse' : ''" />
                <span>{{ t('ops.cronRunNow') }}</span>
              </button>
              <button
                type="button"
                class="btn-secondary btn-xs"
                @click="openCronHistory(task)"
              >
                <History class="w-3 h-3" />
                <span>{{ t('ops.cronHistory') }}</span>
              </button>
              <button
                type="button"
                class="btn-ghost btn-icon-sm"
                :title="t('common.edit')"
                @click="openCronModal(task)"
              >
                <Pencil class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="btn-danger btn-icon-sm"
                :title="t('common.delete')"
                @click="deleteCronTask(task)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 弹窗 1：新建 / 编辑计划任务 -->
    <Teleport to="body">
      <div
        v-if="cronModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="cronModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-xl max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4"
          @submit.prevent="submitCronTask"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingCronId ? t('ops.cronEdit') : t('ops.cronNew') }}
            </h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="cronModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldName') }}</label>
            <input
              v-model="cronForm.name"
              required
              :placeholder="t('ops.cronFieldNamePlaceholder')"
              class="ui-input ui-input-md"
            />
          </div>

          <div class="space-y-2">
            <label class="block text-xs text-zinc-400">{{ t('ops.cronFieldSchedule') }}</label>
            <input
              v-model="cronForm.schedule"
              required
              placeholder="0 3 * * *"
              class="ui-input ui-input-md font-mono"
            />
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="preset in cronPresets"
                :key="preset.expr"
                type="button"
                class="ui-pill !text-[11px] !py-0.5 !px-2.5"
                :class="cronForm.schedule === preset.expr ? 'ui-pill-active' : ''"
                @click="cronForm.schedule = preset.expr"
              >
                {{ preset.label }}
              </button>
            </div>
            <p class="text-[11px] text-zinc-500">{{ t('ops.cronFieldScheduleHint') }}</p>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">{{ t('ops.cronFieldKind') }}</label>
            <div class="ui-segmented">
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="cronForm.kind === 'shell' ? 'ui-tab-active' : ''"
                @click="cronForm.kind = 'shell'"
              >
                {{ t('ops.cronKindShell') }}
              </button>
              <button
                type="button"
                class="ui-tab !text-xs"
                :class="cronForm.kind === 'webhook' ? 'ui-tab-active' : ''"
                @click="cronForm.kind = 'webhook'"
              >
                {{ t('ops.cronKindWebhook') }}
              </button>
            </div>
          </div>

          <template v-if="cronForm.kind === 'shell'">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldCommand') }}</label>
              <textarea
                v-model="cronForm.command"
                required
                rows="3"
                :placeholder="t('ops.cronFieldCommandPlaceholder')"
                class="ui-input ui-input-md font-mono"
              />
            </div>
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWorkDir') }}</label>
              <PathInput
                v-model="cronForm.work_dir"
                placeholder="/home/user"
                input-class="ui-input-md"
              />
            </div>
          </template>

          <template v-else>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookMethod') }}</label>
                <select v-model="cronForm.webhook_method" class="ui-select">
                  <option value="POST">POST</option>
                  <option value="GET">GET</option>
                  <option value="PUT">PUT</option>
                  <option value="DELETE">DELETE</option>
                </select>
              </div>
              <div class="sm:col-span-2">
                <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookUrl') }}</label>
                <input
                  v-model="cronForm.webhook_url"
                  required
                  type="url"
                  placeholder="http://127.0.0.1:8080/hook"
                  class="ui-input ui-input-md font-mono"
                />
              </div>
            </div>
          </template>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldTimeout') }}</label>
              <input
                v-model.number="cronForm.timeout_sec"
                type="number"
                min="5"
                max="1800"
                class="ui-input ui-input-md font-mono"
              />
            </div>

            <div class="flex items-center justify-between pt-3 sm:pt-5">
              <span class="text-xs text-zinc-300">{{ t('ops.cronFieldEnabled') }}</span>
              <label class="relative inline-flex items-center cursor-pointer select-none">
                <input v-model="cronForm.enabled" type="checkbox" class="sr-only peer" />
                <div class="ui-toggle-track w-10 h-5 rounded-full relative after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-4 after:h-4 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5" />
              </label>
            </div>
          </div>

          <div class="flex items-center justify-end gap-2 pt-2">
            <button type="button" class="btn-secondary btn-sm" @click="cronModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button type="submit" :disabled="savingCron" class="btn-primary btn-sm">
              {{ savingCron ? t('common.saving') : t('common.save') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 弹窗 2：执行历史 -->
    <Teleport to="body">
      <div
        v-if="historyModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-5"
        @click.self="historyModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-3xl max-h-[86dvh] flex flex-col rounded-2xl overflow-hidden">
          <div class="px-5 py-3.5 border-b border-[var(--canvas-border)] flex items-center justify-between gap-2">
            <h3 class="text-sm sm:text-base font-semibold text-white truncate">
              {{ t('ops.cronHistoryTitle', { name: historyTask?.name || '' }) }}
            </h3>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="btn-secondary btn-icon-sm"
                @click="historyTask && openCronHistory(historyTask)"
              >
                <RefreshCw class="w-3.5 h-3.5" :class="historyLoading ? 'animate-spin' : ''" />
              </button>
              <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="historyModalOpen = false">
                <X class="w-4 h-4" />
              </button>
            </div>
          </div>

          <div class="flex-1 overflow-auto p-4 space-y-3">
            <div v-if="cronRuns.length === 0" class="py-10 text-center text-sm text-zinc-500">
              {{ t('ops.cronHistoryEmpty') }}
            </div>

            <div
              v-for="run in cronRuns"
              :key="run.id"
              class="app-subpanel rounded-xl p-3.5 space-y-2"
            >
              <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
                <div class="flex items-center gap-2">
                  <span
                    class="px-2 py-0.5 rounded-full text-[11px] font-medium"
                    :class="cronStatusBadgeClass(run.status)"
                  >
                    {{ cronStatusLabel(run.status) }}
                  </span>
                  <span class="font-mono text-zinc-400">{{ t('ops.cronExitCode', { code: run.exit_code }) }}</span>
                  <span class="font-mono text-zinc-500">{{ run.duration_ms }} ms</span>
                </div>
                <span class="text-[11px] text-zinc-400 font-mono">{{ formatTime(run.started_at) }}</span>
              </div>

              <pre
                v-if="run.output"
                class="text-xs font-mono text-zinc-200 bg-[#090b10] rounded-lg p-3 max-h-60 overflow-auto whitespace-pre-wrap break-all border border-white/6"
              >{{ run.output }}</pre>
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Clock, History, Loader2, Pencil, Play, Plus, RefreshCw, Trash2, X } from 'lucide-vue-next'
import AppHeaderPortal from '@/components/AppHeaderPortal.vue'
import PathInput from '@/components/PathInput.vue'
import SearchInput from '@/components/SearchInput.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import { apiClient, extractApiError, type CronRun, type CronTask } from '@/api/client'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const initialized = ref(false)
const loading = ref(false)
const searchQuery = ref('')
const cronOSUser = ref('')
const cronTasks = ref<CronTask[]>([])
const runningCronId = ref<number | null>(null)

const cronModalOpen = ref(false)
const editingCronId = ref<number | null>(null)
const savingCron = ref(false)
const cronForm = reactive({
  name: '',
  schedule: '0 3 * * *',
  kind: 'shell' as 'shell' | 'webhook',
  command: '',
  work_dir: '',
  webhook_url: '',
  webhook_method: 'POST',
  timeout_sec: 300,
  enabled: true,
})

const historyModalOpen = ref(false)
const historyTask = ref<CronTask | null>(null)
const historyLoading = ref(false)
const cronRuns = ref<CronRun[]>([])

const cronPresets = computed(() => [
  { label: t('ops.cronPreset5m'), expr: '*/5 * * * *' },
  { label: t('ops.cronPreset30m'), expr: '@every 30m' },
  { label: t('ops.cronPresetHourly'), expr: '@hourly' },
  { label: t('ops.cronPresetDaily3'), expr: '0 3 * * *' },
  { label: t('ops.cronPresetWeekly'), expr: '0 0 * * 0' },
])

const filteredCronTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  if (!q) return cronTasks.value
  return cronTasks.value.filter(
    (task) =>
      task.name.toLowerCase().includes(q) ||
      task.schedule.toLowerCase().includes(q) ||
      task.command.toLowerCase().includes(q) ||
      task.webhook_url.toLowerCase().includes(q),
  )
})

async function loadCronTasks() {
  loading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/cron')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    cronOSUser.value = data.current_os_user
    cronTasks.value = data.tasks ?? []
  } finally {
    initialized.value = true
    loading.value = false
  }
}

function cronStatusBadgeClass(status: string): string {
  switch (status) {
    case 'success':
      return 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25'
    case 'failed':
      return 'bg-rose-500/15 text-rose-300 ring-1 ring-rose-400/30'
    case 'running':
      return 'bg-sky-500/15 text-sky-300 ring-1 ring-sky-400/30'
    default:
      return 'bg-white/8 text-zinc-400'
  }
}

function cronStatusLabel(status: string): string {
  switch (status) {
    case 'success':
      return t('ops.cronStatusSuccess')
    case 'failed':
      return t('ops.cronStatusFailed')
    case 'running':
      return t('ops.cronStatusRunning')
    default:
      return status
  }
}

function openCronModal(task?: CronTask) {
  if (task) {
    editingCronId.value = task.id
    cronForm.name = task.name
    cronForm.schedule = task.schedule
    cronForm.kind = task.kind === 'webhook' ? 'webhook' : 'shell'
    cronForm.command = task.command
    cronForm.work_dir = task.work_dir
    cronForm.webhook_url = task.webhook_url
    cronForm.webhook_method = task.webhook_method || 'POST'
    cronForm.timeout_sec = task.timeout_sec || 300
    cronForm.enabled = task.enabled
  } else {
    editingCronId.value = null
    cronForm.name = ''
    cronForm.schedule = '0 3 * * *'
    cronForm.kind = 'shell'
    cronForm.command = ''
    cronForm.work_dir = ''
    cronForm.webhook_url = ''
    cronForm.webhook_method = 'POST'
    cronForm.timeout_sec = 300
    cronForm.enabled = true
  }
  cronModalOpen.value = true
}

async function submitCronTask() {
  savingCron.value = true
  try {
    const payload = {
      name: cronForm.name,
      schedule: cronForm.schedule,
      kind: cronForm.kind,
      command: cronForm.kind === 'shell' ? cronForm.command : '',
      work_dir: cronForm.kind === 'shell' ? cronForm.work_dir : '',
      webhook_url: cronForm.kind === 'webhook' ? cronForm.webhook_url : '',
      webhook_method: cronForm.kind === 'webhook' ? cronForm.webhook_method : 'POST',
      timeout_sec: cronForm.timeout_sec,
      enabled: cronForm.enabled,
    }
    const resp = editingCronId.value
      ? await apiClient.PUT('/api/v1/ops/cron/{id}', {
          params: { path: { id: editingCronId.value } },
          body: payload,
        })
      : await apiClient.POST('/api/v1/ops/cron', { body: payload })

    if (resp.error) {
      toast.error(extractApiError(resp.error))
      return
    }
    toast.success(t('ops.cronSaved'))
    cronModalOpen.value = false
    await loadCronTasks()
  } finally {
    savingCron.value = false
  }
}

async function toggleCronTask(task: CronTask) {
  const { error } = await apiClient.PUT('/api/v1/ops/cron/{id}', {
    params: { path: { id: task.id } },
    body: {
      name: task.name,
      schedule: task.schedule,
      kind: task.kind,
      command: task.command,
      work_dir: task.work_dir,
      webhook_url: task.webhook_url,
      webhook_method: task.webhook_method,
      timeout_sec: task.timeout_sec,
      enabled: !task.enabled,
    },
  })
  if (error) {
    toast.error(extractApiError(error))
    return
  }
  await loadCronTasks()
}

async function deleteCronTask(task: CronTask) {
  if (!window.confirm(t('ops.cronConfirmDelete', { name: task.name }))) {
    return
  }
  const { error } = await apiClient.DELETE('/api/v1/ops/cron/{id}', {
    params: { path: { id: task.id } },
  })
  if (error) {
    toast.error(extractApiError(error))
    return
  }
  toast.success(t('ops.cronDeleted'))
  await loadCronTasks()
}

async function runCronNow(task: CronTask) {
  runningCronId.value = task.id
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/cron/{id}/run', {
      params: { path: { id: task.id } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(
      t('ops.cronRunDone', {
        status: cronStatusLabel(data.status),
        ms: data.duration_ms,
      }),
    )
    await loadCronTasks()
  } finally {
    runningCronId.value = null
  }
}

async function openCronHistory(task: CronTask) {
  historyTask.value = task
  historyModalOpen.value = true
  historyLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/cron/{id}/runs', {
      params: { path: { id: task.id }, query: { limit: 30 } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    cronRuns.value = data.runs ?? []
  } finally {
    historyLoading.value = false
  }
}

function formatTime(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

watch(
  () => telemetry.cronTick,
  () => {
    void loadCronTasks()
  },
)

useAppHeader({ refresh: { handler: () => loadCronTasks(), loading } })

onMounted(() => {
  void loadCronTasks()
})
</script>
