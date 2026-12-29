<template>
  <div class="space-y-6 max-w-4xl">
    <!-- 页面标题 -->
    <MyPanel as="section" class="rounded-2xl p-4 sm:p-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold text-fg">{{ t('agentSet.title') }}</h2>
        <p class="my-xs my-muted mt-0.5">
          {{ t('agentSet.subtitle') }}
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <MyButton variant="secondary" size="sm" @click="router.push('/apps/agents')">
          <Bot class="size-icon-sm" />
          <span>打开 Agent Hub</span>
        </MyButton>
        <MyButton variant="secondary" size="sm" @click="loadAll">
          <RefreshCw class="size-icon-sm" :class="loading ? 'animate-spin' : ''" />
          <span>{{ t('common.refresh') }}</span>
        </MyButton>
      </div>
    </MyPanel>

    <!-- 1. Agent 实例管理（昵称 / @标识 / CLI / 模型 / 思考强度） -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-4 sm:p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <AppIcon class="shrink-0" icon="bot" accent="violet" size="sm" />
            <div>
              <h3 class="text-base font-semibold text-fg">{{ t('agentSet.profilesTitle') }}</h3>
              <p class="my-xs my-muted">{{ t('agentSet.profilesSub') }}</p>
            </div>
          </div>
          <MyButton variant="primary" size="sm" @click="openProfileModal()">
            <Plus class="size-icon-sm" />
            <span>{{ t('agentSet.newProfile') }}</span>
          </MyButton>
        </div>
      </template>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <MyPanel sub
          v-for="prof in profiles"
          :key="prof.id"
          class="rounded-2xl p-4 space-y-2.5 wrap-anywhere transition-colors"
          :class="prof.enabled ? '' : 'opacity-60'"
        >
          <div class="flex flex-wrap items-start justify-between gap-2">
            <div class="min-w-0 grow basis-44">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-sm font-semibold text-fg truncate">{{ prof.name }}</span>
                <MyBadge tone="accent" class="min-w-0 font-mono">@{{ prof.slug }}</MyBadge>
                <MyBadge v-if="prof.is_default" tone="info">默认</MyBadge>
              </div>
              <div class="flex flex-wrap items-center gap-1.5 mt-1.5 my-xs my-muted font-mono">
                <MyBadge>{{ prof.cli_type }}</MyBadge>
                <span>{{ prof.model || t('agents.defaultModel') }}</span>
                <span>·</span>
                <span>{{ effortLabel(prof.reasoning_effort) }}</span>
              </div>
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <MyButton
                variant="secondary" size="xs"
                @click="openProfileModal(prof)"
              >
                <Pencil class="size-icon-xs" />
                <span>{{ t('common.edit') }}</span>
              </MyButton>
              <MyButton
                v-if="!prof.is_default"
                variant="secondary" size="icon-sm" class="text-muted hover:text-danger"
                :title="t('common.delete')"
                @click="deleteProfile(prof)"
              >
                <Trash2 class="size-icon-sm" />
              </MyButton>
            </div>
          </div>

          <p v-if="prof.system_prompt" class="my-xs my-muted line-clamp-2 leading-relaxed">
            {{ prof.system_prompt }}
          </p>
        </MyPanel>
      </div>
    </MyCard>

    <!-- 2. 宿主机 CLI 运行环境与路径配置 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-4 sm:p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <AppIcon class="shrink-0" icon="terminal" accent="obsidian" size="sm" />
            <div>
              <h3 class="text-base font-semibold text-fg">{{ t('agentSet.cliTitle') }}</h3>
              <p class="my-xs my-muted">{{ t('agentSet.cliSub') }}</p>
            </div>
          </div>
          <MyButton
            variant="secondary" size="sm"
            @click="router.push('/apps/terminal')"
          >
            <Terminal class="size-icon-sm" />
            <span>{{ t('agents.loginTerminal') }}</span>
          </MyButton>
        </div>
      </template>

      <!-- CLI 探测状态列表 -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
        <MyPanel sub
          v-for="ag in detectedAgents"
          :key="ag.id"
          class="rounded-xl p-3.5 space-y-1.5"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="my-xs font-semibold text-fg wrap-anywhere">{{ ag.name }}</span>
            <MyBadge v-if="ag.planned" class="shrink-0">{{ t('agents.plannedBadge') }}</MyBadge>
            <MyBadge v-else-if="ag.installed && !ag.error" tone="success" class="shrink-0">
              {{ t('agents.installed') }}
            </MyBadge>
            <MyBadge v-else tone="warning" class="shrink-0">
              {{ ag.binary_path && ag.error ? t('agents.probeFailed') : t('agents.notInstalled') }}
            </MyBadge>
          </div>
          <div v-if="ag.version" class="my-xs font-mono text-fg truncate" :title="ag.binary_path">
            {{ ag.version }}
          </div>
          <div v-if="ag.binary_path" class="my-xs font-mono my-muted truncate" :title="ag.binary_path">
            {{ ag.binary_path }}
          </div>
          <div v-if="ag.error && !ag.planned" class="my-xs text-warning wrap-anywhere leading-snug">
            {{ ag.error }}
          </div>
          <div v-else-if="ag.planned" class="my-xs my-muted leading-snug">
            {{ ag.description }}
          </div>
          <div v-if="ag.login_command && !ag.planned" class="pt-0.5 flex flex-wrap items-center gap-1.5 my-xs my-muted">
            <span>登录:</span>
            <code class="px-1.5 py-0.5 rounded bg-(--my-ctrl-bg) font-mono text-fg wrap-anywhere">{{ ag.login_command }}</code>
          </div>
        </MyPanel>
      </div>

      <!-- 路径与默认策略表单 -->
      <MyForm native-validation class="my-subpanel rounded-xl p-4 gap-3.5" @submit="saveSettings">
        <MyFormField
          :for-id="`${settingsFormId}-default_projects_dir`"
          name="default_projects_dir"
          :label="t('agents.defaultProjectsDir')"
          :hint="t('agents.defaultProjectsDirHint')"
          v-slot="{ control }"
        >
          <PathInput
            v-bind="control"
            v-model="settingsForm.default_projects_dir"
            mode="dir"
            placeholder="/home/user/projects"
          />
        </MyFormField>

        <MyFormField :for-id="`${settingsFormId}-codex_bin`" name="codex_bin" :label="t('agents.codexBin')" v-slot="{ control }">
          <PathInput
            v-bind="control"
            v-model="settingsForm.codex_bin"
            mode="all"
            placeholder="/usr/local/bin/codex"
          />
        </MyFormField>

        <MyFormField :for-id="`${settingsFormId}-antigravity_bin`" name="antigravity_bin" :label="t('agents.antigravityBin')" v-slot="{ control }">
          <PathInput
            v-bind="control"
            v-model="settingsForm.antigravity_bin"
            mode="all"
            placeholder="/usr/local/bin/agy"
          />
        </MyFormField>

        <MyFormField :for-id="`${settingsFormId}-copilot_bin`" name="copilot_bin" :label="t('agents.copilotBin')" v-slot="{ control }">
          <PathInput
            v-bind="control"
            v-model="settingsForm.copilot_bin"
            mode="all"
            placeholder="/usr/local/bin/copilot"
          />
        </MyFormField>

        <MyFormField :for-id="`${settingsFormId}-extra_paths_text`" :label="t('agents.extraPaths')" v-slot="{ control }">
          <MyTextarea
            v-bind="control"
            v-model="settingsForm.extra_paths_text"
            :rows="3"
            class="font-mono text-xs w-full"
            :placeholder="t('agents.extraPathsHint')"
          />
        </MyFormField>

        <MyFormField :for-id="`${settingsFormId}-default_approval_mode`" :label="t('agents.defaultApprovalMode')" v-slot="{ control }">
          <MySelect v-bind="control" v-model="settingsForm.default_approval_mode" class="w-full">
            <option value="approval">{{ t('agents.modeApproval') }}</option>
            <option value="unattended">{{ t('agents.modeUnattended') }}</option>
          </MySelect>
        </MyFormField>

        <div class="flex justify-end pt-1">
          <MyButton type="submit" variant="primary" size="sm" :disabled="savingSettings">
            {{ savingSettings ? t('common.saving') : t('common.save') }}
          </MyButton>
        </div>
      </MyForm>
    </MyCard>

    <!-- 新建/编辑 Agent 实例弹窗 -->
    <MyModal
      v-model:open="profileModalOpen"
      :title="editingProfileId ? t('agentSet.editProfile') : t('agentSet.newProfile')"
      :close-label="t('common.close')"
      width="32rem"
      :z-index="50"
      :close-disabled="savingProfile"
    >
      <MyForm native-validation :id="profileFormId" class="gap-3.5" @submit="saveProfile">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <MyFormField :for-id="`${profileFormId}-name`" :label="t('agentSet.fieldName')" required v-slot="{ control }">
            <MyInput v-bind="control" v-model="profileForm.name" type="text" class="w-full" placeholder="例如：架构评审" />
          </MyFormField>
          <MyFormField :for-id="`${profileFormId}-slug`" :label="t('agentSet.fieldSlug')" required v-slot="{ control }">
            <MyInput
              v-bind="control"
              v-model="profileForm.slug"
              type="text"
              :disabled="editingIsDefault"
              class="font-mono w-full disabled:opacity-60"
              placeholder="例如：codex-arch"
            />
          </MyFormField>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <MyFormField :for-id="`${profileFormId}-cli_type`" :label="t('agentSet.fieldCLI')" v-slot="{ control }">
            <MySelect v-bind="control" v-model="profileForm.cli_type" :disabled="editingIsDefault" class="w-full disabled:opacity-60">
              <option value="codex">Codex CLI</option>
              <option value="antigravity">Antigravity CLI</option>
              <option value="copilot">GitHub Copilot CLI</option>
            </MySelect>
          </MyFormField>
          <MyFormField :for-id="`${profileFormId}-reasoning_effort`" :label="t('agentSet.fieldEffort')" v-slot="{ control }">
            <MySelect v-bind="control" v-model="profileForm.reasoning_effort" class="w-full">
              <option value="">默认思考强度（由 CLI 决定）</option>
              <option value="low">低 (low)</option>
              <option value="medium">中 (medium)</option>
              <option value="high">高 (high)</option>
              <option value="xhigh">极高 (xhigh)</option>
              <option value="minimal">极简 (minimal)</option>
              <option value="none">关闭思考 (none)</option>
            </MySelect>
          </MyFormField>
        </div>
        <MyFormField :for-id="`${profileFormId}-model`" :label="t('agentSet.fieldModel')" v-slot="{ control }">
          <MyInput
            v-bind="control"
            v-model="profileForm.model"
            type="text"
            class="font-mono w-full"
            placeholder="留空则使用 CLI 默认模型（如 gpt-5.4 / claude-sonnet-4.5 / gemini-4-neon）"
          />
        </MyFormField>
        <MyFormField :for-id="`${profileFormId}-system_prompt`" :label="t('agentSet.fieldPrompt')" v-slot="{ control }">
          <MyTextarea
            v-bind="control"
            v-model="profileForm.system_prompt"
            :rows="3"
            class="text-xs w-full resize-y"
            placeholder="可选：为该 Agent 附加固定角色偏好或审查要求..."
          />
        </MyFormField>
        <MyCheckbox v-model="profileForm.enabled" class="my-xs my-muted select-none">启用该 Agent（停用后不会出现在 @ 下拉列表中）</MyCheckbox>
      </MyForm>

      <template #footer>
        <MyButton :disabled="savingProfile" variant="secondary" size="sm" @click="profileModalOpen = false">
          {{ t('common.cancel') }}
        </MyButton>
        <MyButton type="submit" :form="profileFormId" variant="primary" size="sm" :disabled="savingProfile">
          {{ savingProfile ? t('common.saving') : t('common.save') }}
        </MyButton>
      </template>
    </MyModal>
  </div>
</template>

<script setup lang="ts">
import { confirmAction } from '@/composables/useAppDialog'
import { MyBadge, MyButton, MyCard, MyCheckbox, MyForm, MyFormField, MyInput, MyModal, MyPanel, MySelect, MyTextarea } from '@mingyue-ui/vue'
import { useId, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Bot, Pencil, Plus, RefreshCw, Terminal, Trash2 } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import AppIcon from '@/components/AppIcon.vue'
import PathInput from '@/components/PathInput.vue'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

type AgentInfo = components['schemas']['AgentInfo']
type AgentProfile = components['schemas']['AgentProfile']

const router = useRouter()
const { t } = useI18n()
const settingsFormId = useId()
const profileFormId = useId()
const toast = useToastStore()

const loading = ref(false)
const detectedAgents = ref<AgentInfo[]>([])
const profiles = ref<AgentProfile[]>([])

const savingSettings = ref(false)
const settingsForm = reactive({
  default_projects_dir: '',
  codex_bin: '',
  antigravity_bin: '',
  copilot_bin: '',
  extra_paths_text: '',
  default_approval_mode: 'approval',
})

const profileModalOpen = ref(false)
const editingProfileId = ref(0)
const editingIsDefault = ref(false)
const savingProfile = ref(false)
const profileForm = reactive({
  name: '',
  slug: '',
  cli_type: 'codex',
  model: '',
  reasoning_effort: '',
  system_prompt: '',
  enabled: true,
})

function effortLabel(effort?: string) {
  switch (effort) {
    case 'none':
      return '思考: 关闭'
    case 'minimal':
      return '思考: 极简'
    case 'low':
      return '思考: 低'
    case 'medium':
      return '思考: 中'
    case 'high':
      return '思考: 高'
    case 'xhigh':
      return '思考: 极高'
    default:
      return '默认思考强度'
  }
}

async function loadAll() {
  loading.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/agents/status')
    if (data) {
      detectedAgents.value = data.agents ?? []
      profiles.value = data.profiles ?? []
      if (data.settings) {
        settingsForm.default_projects_dir = data.settings.default_projects_dir ?? ''
        settingsForm.codex_bin = data.settings.codex_bin ?? ''
        settingsForm.antigravity_bin = data.settings.antigravity_bin ?? ''
        settingsForm.copilot_bin = data.settings.copilot_bin ?? ''
        settingsForm.extra_paths_text = (data.settings.extra_paths ?? []).join('\n')
        settingsForm.default_approval_mode = data.settings.default_approval_mode ?? 'approval'
      }
    }
  } finally {
    loading.value = false
  }
}

async function saveSettings() {
  savingSettings.value = true
  try {
    const extraPaths = settingsForm.extra_paths_text
      .split(/\r?\n/)
      .map((s) => s.trim())
      .filter(Boolean)
    const { data, error } = await apiClient.PUT('/api/v1/agents/settings', {
      body: {
        default_projects_dir: settingsForm.default_projects_dir.trim(),
        codex_bin: settingsForm.codex_bin.trim(),
        antigravity_bin: settingsForm.antigravity_bin.trim(),
        copilot_bin: settingsForm.copilot_bin.trim(),
        extra_paths: extraPaths,
        default_approval_mode: settingsForm.default_approval_mode,
      },
    })
    if (error || !data) {
      toast.error((error as { detail?: string })?.detail || '保存配置失败')
      return
    }
    detectedAgents.value = data.agents ?? []
    toast.success('Agent Hub 环境配置已保存并重新探测 CLI')
  } finally {
    savingSettings.value = false
  }
}

function openProfileModal(prof?: AgentProfile) {
  if (prof) {
    editingProfileId.value = prof.id
    editingIsDefault.value = prof.is_default
    profileForm.name = prof.name
    profileForm.slug = prof.slug
    profileForm.cli_type = prof.cli_type
    profileForm.model = prof.model
    profileForm.reasoning_effort = prof.reasoning_effort
    profileForm.system_prompt = prof.system_prompt
    profileForm.enabled = prof.enabled
  } else {
    editingProfileId.value = 0
    editingIsDefault.value = false
    profileForm.name = ''
    profileForm.slug = ''
    profileForm.cli_type = 'codex'
    profileForm.model = ''
    profileForm.reasoning_effort = ''
    profileForm.system_prompt = ''
    profileForm.enabled = true
  }
  profileModalOpen.value = true
}

async function saveProfile() {
  savingProfile.value = true
  try {
    const body = {
      name: profileForm.name.trim(),
      slug: profileForm.slug.trim().toLowerCase(),
      cli_type: profileForm.cli_type,
      model: profileForm.model.trim(),
      reasoning_effort: profileForm.reasoning_effort,
      system_prompt: profileForm.system_prompt.trim(),
      enabled: profileForm.enabled,
    }
    const res = editingProfileId.value
      ? await apiClient.PUT('/api/v1/agents/profiles/{id}', {
          params: { path: { id: editingProfileId.value } },
          body,
        })
      : await apiClient.POST('/api/v1/agents/profiles', { body })

    if (res.error) {
      toast.error((res.error as { detail?: string })?.detail || '保存 Agent 失败')
      return
    }
    profileModalOpen.value = false
    toast.success('Agent 配置已保存')
    await loadAll()
  } finally {
    savingProfile.value = false
  }
}

async function deleteProfile(prof: AgentProfile) {
  if (!(await confirmAction(t('agentSet.deleteProfileConfirm', { name: prof.name, slug: prof.slug })))) return
  const { error } = await apiClient.DELETE('/api/v1/agents/profiles/{id}', {
    params: { path: { id: prof.id } },
  })
  if (error) {
    toast.error((error as { detail?: string })?.detail || '删除 Agent 失败')
    return
  }
  toast.success('已删除 Agent')
  await loadAll()
}

onMounted(() => {
  void loadAll()
})
</script>
