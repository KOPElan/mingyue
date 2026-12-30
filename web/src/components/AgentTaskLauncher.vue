<template>
  <template v-if="launcher.prefill">
    <AgentTaskDialog v-if="state === 'ready'" :projects="projects" :profiles="profiles"
      :prefill="launcher.prefill" @close="launcher.close()" @created="created" />
    <MyModal v-else :open="true" :title="t('agents.newTask')" :close-label="t('common.close')"
      :z-index="60" @update:open="launcher.close()">
      <p v-if="state === 'loading'" role="status" class="text-sm text-muted">{{ t('common.loading') }}</p>
      <div v-else class="space-y-3 text-sm">
        <p role="alert">{{ t(state === 'locked' ? 'agents.lockedTitle' : state === 'empty' ? 'agents.emptyProjects' : 'agents.loadOptionsFailed') }}</p>
        <FeatureCommand v-if="state === 'locked'" :command="enableCommand" compact />
        <div class="flex flex-wrap justify-end gap-2">
          <MyButton variant="secondary" size="sm" @click="load">{{ t('common.refresh') }}</MyButton>
          <MyButton v-if="state === 'locked'" size="sm" variant="primary" @click="openSettings">
            <Settings2 class="size-3.5" />
            {{ t('layout.navAgents') }}
          </MyButton>
          <MyButton v-else-if="state === 'empty'" size="sm" variant="primary" @click="visit()">{{ t('agents.openHub') }}</MyButton>
        </div>
      </div>
    </MyModal>
  </template>
  <Teleport v-if="launcher.notice" to="body">
    <div class="task-notice my-glass my-glass-popover flex items-center gap-2 p-3 rounded-2xl"
      @mouseenter="pause" @mouseleave="dismissLater" @focusin="pause" @focusout="dismissLater">
      <CircleAlert v-if="launcher.notice.failed" class="size-4 shrink-0 text-warning" />
      <CircleCheck v-else class="size-4 shrink-0 my-accent-text" />
      <span role="status" class="min-w-0 flex-1 text-sm break-words">{{ launcher.notice.message }}</span>
      <MyButton size="sm" variant="soft" class="shrink-0" @click="visit(launcher.notice.id)">{{ t('agents.openTaskDetail') }}</MyButton>
      <MyButton size="icon-sm" variant="ghost" :aria-label="t('common.close')" @click="launcher.close()"><X class="size-4" /></MyButton>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { MyButton, MyModal } from '@mingyue-ui/vue'
import { useRouter } from 'vue-router'
import { CircleAlert, CircleCheck, Settings2, X } from 'lucide-vue-next'
import { apiClient, type Schemas } from '@/api/client'
import { useI18n } from '@/i18n'
import { useAgentTask } from '@/stores/agentTask'
import { useAgentsWorkspaceStore } from '@/stores/agentsWorkspace'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { engineIssue, taskCreatedMessage } from '@/utils/agentTasks'
import AgentTaskDialog from './AgentTaskDialog.vue'
import FeatureCommand from './FeatureCommand.vue'

const launcher = useAgentTask()
const router = useRouter()
const { openAppTarget } = useAppNavigation()
const workspace = useAgentsWorkspaceStore()
const { t } = useI18n()
const state = ref<'loading' | 'ready' | 'locked' | 'empty' | 'failed'>('loading')
const enableCommand = ref('')
const profiles = shallowRef<Schemas['AgentProfile'][]>([])
const projects = shallowRef<Schemas['AgentProject'][]>([])
let request: AbortController | undefined
let timer: ReturnType<typeof setTimeout> | undefined

function pause() {
  clearTimeout(timer)
}
function dismissLater() {
  pause()
  if (launcher.notice) timer = setTimeout(launcher.close, 9000)
}

async function load() {
  request?.abort()
  request = new AbortController()
  const { signal } = request
  state.value = 'loading'
  try {
    const { data: status } = await apiClient.GET('/api/v1/agents/status', { signal })
    if (signal.aborted) return
    if (!status) return void (state.value = 'failed')
    if (!status.enabled) {
      enableCommand.value = status.enable_command || 'sudo mingyue feature enable agents'
      state.value = 'locked'
      return
    }
    const { data } = await apiClient.GET('/api/v1/agents/projects', { signal })
    if (signal.aborted) return
    if (!data) return void (state.value = 'failed')
    projects.value = (data.projects ?? []).filter(p => !p.archived)
    profiles.value = (status.profiles ?? []).filter(p => p.enabled && !engineIssue(p, status.agents ?? []))
    state.value = projects.value.length ? 'ready' : 'empty'
  } catch {
    if (!signal.aborted) state.value = 'failed'
  }
}

watch(() => launcher.prefill, prefill => {
  pause()
  if (prefill) void load()
  else request?.abort()
}, { immediate: true, flush: 'sync' })

onBeforeUnmount(() => {
  pause()
  request?.abort()
})

function created(result: Schemas['AgentTaskCreateOutputBody']) {
  launcher.taskOrigin = launcher.sourceDir ? { taskId: result.task.id, dir: launcher.sourceDir } : undefined
  launcher.sourceDir = ''
  launcher.prefill = undefined
  launcher.notice = { id: result.task.id, message: taskCreatedMessage(result), failed: !!result.dispatch_error }
  dismissLater()
}

function openSettings() {
  launcher.close()
  void router.push('/system/agents')
}

function visit(id?: number) {
  launcher.close()
  if (!id) workspace.setActiveTask(0)
  openAppTarget(id ? `/apps/agents?task=${id}` : '/apps/agents')
}
</script>

<style scoped>
.task-notice {
  position: fixed;
  top: calc(var(--my-safe-top) + .875rem);
  left: 50%;
  transform: translateX(-50%);
  width: max-content;
  max-width: min(28rem, 94vw);
  z-index: 55;
  --my-lg-popover-alpha: .97;
}
</style>
