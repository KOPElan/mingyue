<template>
  <div class="space-y-4 @container/toolbar">
    <!-- 顶部标题栏居中搜索框 -->
    <AppHeaderSearch
      v-model="searchQuery"
      :placeholder="t('ops.searchCron')"
    />

    <!-- 顶部悬浮液态水晶状态与操作栏 -->
    <div class="app-toolbar">
      <MyCapsule class="app-toolbar-start h-[38px] px-3.5 gap-2 text-xs" :title="schedulerLabel">
        <Clock class="w-3.5 h-3.5 text-teal-400 shrink-0" />
        <span class="text-zinc-200 font-medium truncate">
          <span class="hidden @md/toolbar:inline">{{ schedulerLabel }}</span>
          <span class="@md/toolbar:hidden">{{ cronOSUser || 'mingyue' }}</span>
        </span>
        <div class="h-3.5 w-px bg-[var(--my-canvas-border)] shrink-0" />
        <span class="text-zinc-300 font-mono font-medium tabular-nums">
          {{ filteredCronTasks.length }}
        </span>
      </MyCapsule>

      <MySegmented class="app-toolbar-center" responsive v-model="taskScope" :aria-label="t('ops.cronScope')" :options="[
        { value: 'all', label: t('ops.cronAll') },
        { value: 'user', label: t('ops.cronUser') },
        { value: 'system', label: t('ops.cronSystem') },
      ]" />

      <MyButton variant="primary" class="app-toolbar-end h-[38px] px-4" @click="openCronModal()">
        <Plus class="w-3.5 h-3.5" />
        <span>{{ t('ops.cronNew') }}</span>
      </MyButton>
    </div>

    <!-- 任务列表卡片 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-4 sm:p-5 gap-4">
      <MyEmptyState v-if="filteredCronTasks.length === 0" title="" :description="t('ops.cronEmpty')">
        <template #icon><Clock class="w-6 h-6" /></template>
        <template #actions>
          <MyButton variant="primary" size="sm" @click="openCronModal()">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('ops.cronNew') }}</span>
          </MyButton>
        </template>
      </MyEmptyState>

      <div v-else class="space-y-3">
        <MyPanel sub
          v-for="task in filteredCronTasks"
          :key="task.id"
          class="rounded-2xl p-4 space-y-3 hover:border-white/15 transition-colors"
        >
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div class="min-w-0 flex-[1_1_20rem] space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-semibold text-white">{{ taskTitle(task) }}</span>
                <span
                  class="px-2 py-0.5 rounded-md font-mono text-[11px] bg-white/8 text-sky-300 border border-white/10"
                >
                  {{ task.schedule }}
                </span>
                <span v-if="task.system_key" class="px-2 py-0.5 rounded-full text-[11px] font-medium bg-[var(--my-canvas-surface)] text-teal-400">
                  {{ t('ops.cronReadOnly') }}
                </span>
                <span v-else class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-300 uppercase">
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

              <p v-if="task.system_key" class="text-xs text-zinc-300 leading-relaxed">
                {{ task.system_key === 'attachments.cleanup' ? t('ops.cronCleanupHint') : task.system_key }}
              </p>
              <div v-else class="text-xs font-mono text-zinc-300 truncate bg-[var(--my-canvas-surface)] rounded-lg px-2.5 py-1.5 border border-[var(--my-canvas-border)]">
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

            <div class="flex flex-wrap items-center gap-2 max-w-full">
              <MySwitch v-if="!task.system_key"
                :model-value="task.enabled"
                :aria-label="task.name"
                @update:model-value="toggleCronTask(task)"
                class="shrink-0"
              />

              <MyButton
                variant="soft" size="xs"
                :loading="runningCronIds.has(task.id)"
                @click="runCronNow(task)"
              >
                <Play v-if="!runningCronIds.has(task.id)" class="w-3 h-3" />
                <span>{{ t('ops.cronRunNow') }}</span>
              </MyButton>
              <MyButton
                variant="secondary" size="xs"
                @click="openCronHistory(task)"
              >
                <History class="w-3 h-3" />
                <span>{{ t('ops.cronHistory') }}</span>
              </MyButton>
              <MyButton v-if="!task.system_key"
                variant="ghost" size="icon-sm"
                :title="t('common.edit')"
                @click="openCronModal(task)"
              >
                <Pencil class="w-3.5 h-3.5" />
              </MyButton>
              <MyButton v-if="!task.system_key"
                variant="danger" size="icon-sm"
                :title="t('common.delete')"
                @click="deleteCronTask(task)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </MyButton>
            </div>
          </div>
        </MyPanel>
      </div>
    </MyCard>

    <!-- 弹窗 1：新建 / 编辑计划任务 -->
    <MyModal
      v-model:open="cronModalOpen"
      :title="editingCronId ? t('ops.cronEdit') : t('ops.cronNew')"
      :close-label="t('common.close')"
      width="36rem"
      :z-index="50"
      :close-disabled="savingCron"
    >
      <MyForm native-validation :id="cronFormId" class="gap-4" @submit="submitCronTask">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldName') }}</label>
          <MyInput
            v-model="cronForm.name"
            required
            :placeholder="t('ops.cronFieldNamePlaceholder')"
          />
        </div>
        <div class="space-y-2">
          <label class="block text-xs text-zinc-400">{{ t('ops.cronFieldSchedule') }}</label>
          <MyInput
            v-model="cronForm.schedule"
            required
            placeholder="0 3 * * *"
            class="font-mono"
          />
          <div class="flex flex-wrap gap-1.5">
            <MyChip
              v-for="preset in cronPresets"
              :key="preset.expr"
              class="!text-[11px] !py-0.5 !px-2.5"
              :active="cronForm.schedule === preset.expr"
              @click="cronForm.schedule = preset.expr"
            >
              {{ preset.label }}
            </MyChip>
          </div>
          <p class="text-[11px] text-zinc-500">{{ t('ops.cronFieldScheduleHint') }}</p>
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('ops.cronFieldKind') }}</label>
          <MySegmented
            v-model="cronForm.kind"
            :options="[
              { value: 'shell', label: t('ops.cronKindShell') },
              { value: 'webhook', label: t('ops.cronKindWebhook') },
            ]"
          />
        </div>
        <template v-if="cronForm.kind === 'shell'">
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldCommand') }}</label>
            <MyTextarea
              v-model="cronForm.command"
              required
              :rows="3"
              :placeholder="t('ops.cronFieldCommandPlaceholder')"
              class="font-mono"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWorkDir') }}</label>
            <PathInput
              v-model="cronForm.work_dir"
              placeholder="/home/user"
            />
          </div>
        </template>
        <template v-else>
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookMethod') }}</label>
              <MySelect v-model="cronForm.webhook_method">
                <option value="POST">POST</option>
                <option value="GET">GET</option>
                <option value="PUT">PUT</option>
                <option value="DELETE">DELETE</option>
              </MySelect>
            </div>
            <div class="sm:col-span-2">
              <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldWebhookUrl') }}</label>
              <MyInput
                v-model="cronForm.webhook_url"
                required
                type="url"
                placeholder="http://127.0.0.1:8080/hook"
                class="font-mono"
              />
            </div>
          </div>
        </template>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 items-center">
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('ops.cronFieldTimeout') }}</label>
            <MyInput
              v-model.number="cronForm.timeout_sec"
              type="number"
              min="5"
              max="1800"
              class="font-mono"
            />
          </div>

          <div class="flex items-center justify-between pt-3 sm:pt-5">
            <span class="text-xs text-zinc-300">{{ t('ops.cronFieldEnabled') }}</span>
            <MySwitch
              v-model="cronForm.enabled"
              :aria-label="t('ops.cronFieldEnabled')"
              class="shrink-0"
            />
          </div>
        </div>
      </MyForm>

      <template #footer>
        <MyButton :disabled="savingCron" variant="secondary" size="sm" @click="cronModalOpen = false">
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton type="submit" :form="cronFormId" :disabled="savingCron" variant="primary" size="sm">
          {{ savingCron ? t('common.saving') : t('common.save') }}
        </MyButton>
      </template>
    </MyModal>

    <!-- 弹窗 2：执行历史 -->
    <MyModal
      v-model:open="historyModalOpen"
      :title="historyTitle"
      :show-close="false"
      width="48rem"
      :z-index="50"
    >
      <template #header>
        <h3 class="min-w-0 truncate text-sm font-semibold" :title="historyTitle">{{ historyTitle }}</h3>
        <MyCapsule class="shrink-0" :label="t('ops.cronHistory')">
          <MyButton
            variant="ghost" size="icon-sm"
            :title="t('common.refresh')" :aria-label="t('common.refresh')"
            :disabled="historyLoading"
            @click="historyTask && openCronHistory(historyTask)"
          >
            <RefreshCw class="size-3.5" :class="{ 'animate-spin': historyLoading }" />
          </MyButton>
          <MyButton
            variant="ghost" size="icon-sm"
            :title="t('common.close')" :aria-label="t('common.close')"
            @click="historyModalOpen = false"
          >
            <X class="size-3.5" />
          </MyButton>
        </MyCapsule>
      </template>
      <div class="space-y-3" :aria-busy="historyLoading">
        <MyLoading v-if="historyLoading && !cronRuns.length" :label="t('common.loading')" />
        <MyEmptyState v-else-if="!cronRuns.length" title="" :description="t('ops.cronHistoryEmpty')" />

        <MyPanel sub
          v-for="run in cronRuns"
          :key="run.id"
          class="rounded-xl p-3.5 space-y-2"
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
            class="text-xs font-mono text-zinc-200 keep-light-text app-code-surface rounded-lg p-3 max-h-60 overflow-auto whitespace-pre-wrap break-all border border-white/6"
          >{{ cronOutput(run) }}</pre>
        </MyPanel>
      </div>
    </MyModal>
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction } from '@/composables/useAppDialog'
import { useAppHeader, MyButton, MyForm, MyCapsule, MyCard, MyChip, MyEmptyState, MyInput, MyLoading, MyModal, MyPanel, MySegmented, MySelect, MySwitch, MyTextarea } from '@mingyue-ui/vue'
import { useId, computed, reactive, ref, watch } from 'vue'
import { Clock, History, Pencil, Play, Plus, RefreshCw, Trash2, X } from 'lucide-vue-next'
import PathInput from '@/components/PathInput.vue'
import AppHeaderSearch from '@/components/AppHeaderSearch.vue'
import { apiClient, extractApiError, type CronRun, type CronTask } from '@/api/client'
import { formatBytes } from '@/utils/format'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const cronFormId = useId()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const loading = ref(false)
const searchQuery = ref('')
const cronOSUser = ref('')
const schedulerLabel = computed(() => t('ops.cronZeroPrivBadge', { user: cronOSUser.value || 'mingyue' }))
const cronTasks = ref<CronTask[]>([])
const runningCronIds = reactive(new Set<number>())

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
const historyTitle = computed(() => t('ops.cronHistoryTitle', { name: historyTask.value ? taskTitle(historyTask.value) : '' }))
const historyLoading = ref(false)
let historyRequest = 0
const cronRuns = ref<CronRun[]>([])

const cronPresets = computed(() => [
  { label: t('ops.cronPreset5m'), expr: '*/5 * * * *' },
  { label: t('ops.cronPreset30m'), expr: '@every 30m' },
  { label: t('ops.cronPresetHourly'), expr: '@hourly' },
  { label: t('ops.cronPresetDaily3'), expr: '0 3 * * *' },
  { label: t('ops.cronPresetWeekly'), expr: '0 0 * * 0' },
])

const taskScope = ref('all')
function taskTitle(task: CronTask) {
  return task.system_key === 'attachments.cleanup' ? t('ops.cronCleanup') : task.name
}

const filteredCronTasks = computed(() => {
  const q = searchQuery.value.trim().toLowerCase()
  return cronTasks.value.filter((task) => {
    if (taskScope.value !== 'all' && taskScope.value !== (task.system_key ? 'system' : 'user')) return false
    return !q || [taskTitle(task), task.system_key, task.schedule, task.command, task.webhook_url]
      .some((field) => field?.toLowerCase().includes(q))
  })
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
  if (!(await confirmAction(t('ops.cronConfirmDelete', { name: task.name })))) {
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
  if (runningCronIds.has(task.id)) return
  runningCronIds.add(task.id)
  try {
    const { data, error } = await apiClient.POST('/api/v1/ops/cron/{id}/run', {
      params: { path: { id: task.id } },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    const message = t('ops.cronRunDone', {
      status: cronStatusLabel(data.status),
      ms: data.duration_ms,
    })
    if (data.status === 'success') toast.success(message)
    else toast.error(message)
    await loadCronTasks()
  } finally {
    runningCronIds.delete(task.id)
  }
}

function cronOutput(run: CronRun) {
  if (historyTask.value?.system_key !== 'attachments.cleanup') return run.output
  const stats = /^expired_refs=(\d+) removed_objects=(\d+) freed_bytes=(\d+)/.exec(run.output)
  if (!stats) return run.output
  const summary = t('ops.cronCleanupResult', {
    refs: Number(stats[1]), objects: Number(stats[2]), size: formatBytes(Number(stats[3])),
  })
  return run.status === 'failed' ? summary + ' ' + t('ops.cronCleanupRetry') : summary
}

async function openCronHistory(task: CronTask) {
  const request = ++historyRequest
  if (historyTask.value?.id !== task.id) cronRuns.value = []
  historyTask.value = task
  historyModalOpen.value = true
  historyLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/ops/cron/{id}/runs', {
      params: { path: { id: task.id }, query: { limit: 30 } },
    })
    if (request !== historyRequest) return
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    cronRuns.value = data.runs ?? []
  } finally {
    if (request === historyRequest) historyLoading.value = false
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

onAppLaunch(loadCronTasks)
</script>
