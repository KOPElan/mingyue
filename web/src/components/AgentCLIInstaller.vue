<template>
  <div v-if="!enabled && agents.length" class="my-xs my-muted flex flex-wrap gap-1.5">
    {{ t('agentSet.enableFirst') }}
    <code class="font-mono text-fg wrap-anywhere">sudo mingyue feature enable agents</code>
  </div>
  <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
    <MyPanel v-for="ag in agents" :key="ag.id" sub class="rounded-xl p-3.5 space-y-1.5 min-w-0">
      <div class="flex items-center justify-between gap-2">
        <span class="my-xs font-semibold text-fg wrap-anywhere">{{ ag.name }}</span>
        <MyBadge v-if="ag.planned" class="shrink-0">{{ t('agents.plannedBadge') }}</MyBadge>
        <MyBadge v-else-if="ag.installed && !ag.error" tone="success" class="shrink-0">
          {{ t('agents.installed') }}
        </MyBadge>
        <MyBadge v-else-if="status?.cli_type !== ag.id || !running" tone="warning" class="shrink-0">
          {{ ag.binary_path && ag.error ? t('agents.probeFailed') : t('agents.notInstalled') }}
        </MyBadge>
      </div>
      <div v-if="ag.version" class="my-xs font-mono text-fg truncate" :title="ag.version">{{ ag.version }}</div>
      <div v-if="ag.binary_path" class="my-xs font-mono my-muted truncate" :title="ag.binary_path">{{ ag.binary_path }}</div>
      <p v-if="ag.planned" class="my-xs my-muted">{{ ag.description }}</p>
      <p v-else-if="ag.error && !ag.install_command" class="my-xs text-warning wrap-anywhere">{{ ag.error }}</p>
      <div v-if="status?.cli_type === ag.id" role="status" class="my-xs wrap-anywhere flex gap-1.5 items-start">
        <LoaderCircle v-if="running" class="size-icon-sm shrink-0 animate-spin" />
        <span v-if="offline">{{ t('agentSet.reconnecting') }}</span>
        <span v-else-if="status.stage === 'failed'" class="text-warning">{{ reason(status.reason) }}</span>
        <span v-else-if="status.stage === 'success'" class="text-success">{{ t('agentSet.installSuccess') }}</span>
        <span v-else>{{ stageLabel }}</span>
      </div>
      <template v-if="ag.install_command && !ag.installed && !ag.binary_path && !ag.planned && enabled">
        <p v-if="ag.install_blocked" class="my-xs text-warning">{{ reason(ag.install_blocked) }}</p>
        <MyButton v-else-if="status?.cli_type !== ag.id || status.stage === 'failed'"
          variant="soft" size="sm" :disabled="running || submitting || checking" @click="target = ag">
          <Download class="size-icon-sm" /> {{ t('agentSet.quickInstall') }}
        </MyButton>
      </template>
      <div v-if="ag.login_command && ag.installed" class="flex flex-wrap items-center gap-1.5 my-xs my-muted">
        <span>{{ t('agentSet.signIn') }}</span>
        <code class="px-1.5 py-0.5 rounded bg-(--my-ctrl-bg) font-mono text-fg wrap-anywhere">{{ ag.login_command }}</code>
      </div>
    </MyPanel>
  </div>
  <MyModal :open="!!target" :title="t('agentSet.installTitle', { cli: target?.name ?? '' })"
    :close-label="t('common.close')" width="30rem" :close-disabled="submitting" @update:open="close">
    <div class="space-y-3 text-sm leading-relaxed">
      <p>{{ t('agentSet.installScope') }}</p>
      <MyPanel sub class="rounded-xl p-3 text-xs"><code class="font-mono wrap-anywhere">{{ target?.install_command }}</code></MyPanel>
      <p class="my-xs my-muted">{{ t('agentSet.installNote') }}</p>
    </div>
    <template #footer>
      <MyButton size="sm" :disabled="submitting" @click="close">{{ t('common.cancel') }}</MyButton>
      <MyButton size="sm" variant="primary" :disabled="!enabled || running" :loading="submitting" @click="start">
        {{ t('agentSet.confirmInstall') }}
      </MyButton>
    </template>
  </MyModal>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { MyBadge, MyButton, MyModal, MyPanel } from '@mingyue-ui/vue'
import { Download, LoaderCircle } from 'lucide-vue-next'
import { apiClient, type Schemas } from '@/api/client'
import { useI18n, type MessageKey } from '@/i18n'

type Status = Schemas['CLIInstallStatus']
const props = defineProps<{ enabled: boolean; agents: Schemas['AgentInfo'][] }>()
const emit = defineEmits<{ refresh: [] }>()
const { t } = useI18n()
const target = ref<Schemas['AgentInfo']>()
const status = ref<Status>()
const checking = ref(true)
const submitting = ref(false)
const offline = ref(false)
let timer: ReturnType<typeof setTimeout>
const controller = new AbortController()
const signal = controller.signal
const running = computed(() => !!status.value && ['downloading', 'installing', 'verifying'].includes(status.value.stage))
const stageLabel = computed(() => {
  switch (status.value?.stage) {
    case 'downloading': return t('agentSet.downloading')
    case 'installing': return t('agentSet.installing')
    case 'verifying': return t('agentSet.verifying')
    default: return ''
  }
})
const reasons: Record<string, MessageKey> = {
  platform: 'agentSet.platform', root: 'agentSet.root', custom_path: 'agentSet.customPath',
  exists: 'agentSet.exists', home: 'agentSet.home', dependencies: 'agentSet.dependencies',
  download: 'agentSet.downloadFailed', script: 'agentSet.scriptFailed', verify: 'agentSet.verifyFailed',
  disabled: 'agentSet.enableFirst', timeout: 'agentSet.installTimeout',
}
function reason(key?: string) {
  return t(reasons[key ?? ''] ?? 'agentSet.installFailed')
}

function close() {
  if (!submitting.value) target.value = undefined
}

function update(data: Status, initial = false) {
  if (signal.aborted) return
  offline.value = false
  // On revisiting settings, only resume a live job. Old outcomes may be stale.
  if (initial && !['downloading', 'installing', 'verifying'].includes(data.stage)) return
  status.value = data
  if (running.value) timer = setTimeout(poll, 1000)
  else emit('refresh')
}

async function poll(initial = false) {
  try {
    const { data } = await apiClient.GET('/api/v1/agents/install', { signal })
    if (!data?.stage) {
      if (!initial && !signal.aborted) {
        status.value = undefined
        emit('refresh')
      }
      return
    }
    update(data, initial)
  } catch {
    if (!signal.aborted && running.value) {
      offline.value = true
      timer = setTimeout(poll, 3000)
    }
  } finally {
    checking.value = false
  }
}

async function start() {
  const cli = target.value?.id
  if (!props.enabled || submitting.value || running.value || !target.value?.install_command || target.value.install_blocked) return
  if (cli !== 'codex' && cli !== 'copilot' && cli !== 'antigravity') return
  submitting.value = true
  try {
    const { data } = await apiClient.POST('/api/v1/agents/install', {
      body: { cli_type: cli, confirm: true }, signal,
    })
    if (data) {
      update(data)
      return
    }
  } catch {
    // The server may have started the install before losing the connection.
  } finally {
    submitting.value = false
    close()
  }
  if (!signal.aborted) {
    status.value = { cli_type: cli, stage: 'failed' }
    checking.value = true
    await poll(true)
  }
}

onMounted(() => void poll(true))
onBeforeUnmount(() => {
  clearTimeout(timer)
  controller.abort()
})
</script>
