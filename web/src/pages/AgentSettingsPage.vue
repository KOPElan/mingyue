<template>
  <div class="space-y-6 max-w-4xl">
    <!-- 页面标题 -->
    <section class="app-panel rounded-2xl p-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold text-white">{{ t('agentSet.title') }}</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          {{ t('agentSet.subtitle') }}
        </p>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="btn-secondary btn-sm" @click="router.push('/apps/agents')">
          <Bot class="w-3.5 h-3.5" />
          <span>打开 Agent Hub</span>
        </button>
        <button type="button" class="btn-secondary btn-sm" @click="loadAll">
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
          <span>{{ t('common.refresh') }}</span>
        </button>
      </div>
    </section>

    <!-- 1. Agent 实例管理（昵称 / @标识 / CLI / 模型 / 思考强度） -->
    <section class="app-panel rounded-2xl p-6 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <AppIcon icon="bot" accent="violet" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('agentSet.profilesTitle') }}</h3>
            <p class="text-xs text-zinc-400">{{ t('agentSet.profilesSub') }}</p>
          </div>
        </div>
        <button type="button" class="btn-primary btn-sm" @click="openProfileModal()">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('agentSet.newProfile') }}</span>
        </button>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <div
          v-for="prof in profiles"
          :key="prof.id"
          class="app-subpanel rounded-2xl p-4 space-y-2.5 transition-colors"
          :class="prof.enabled ? '' : 'opacity-60'"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="min-w-0">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="text-sm font-semibold text-white truncate">{{ prof.name }}</span>
                <span class="px-1.5 py-0.5 rounded-md bg-violet-500/20 text-violet-200 font-mono text-[11px]">
                  @{{ prof.slug }}
                </span>
                <span
                  v-if="prof.is_default"
                  class="px-1.5 py-0.5 rounded-md bg-sky-500/15 text-sky-300 text-[10px]"
                >
                  默认
                </span>
              </div>
              <div class="flex flex-wrap items-center gap-1.5 mt-1.5 text-[11px] text-zinc-400 font-mono">
                <span class="px-1.5 py-0.5 rounded bg-white/8 text-zinc-200">{{ prof.cli_type }}</span>
                <span>{{ prof.model || '默认模型' }}</span>
                <span>·</span>
                <span>{{ effortLabel(prof.reasoning_effort) }}</span>
              </div>
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                class="btn-secondary btn-xs"
                @click="openProfileModal(prof)"
              >
                <Pencil class="w-3 h-3" />
                <span>{{ t('common.edit') }}</span>
              </button>
              <button
                v-if="!prof.is_default"
                type="button"
                class="btn-secondary btn-icon-sm text-zinc-400 hover:text-rose-300"
                :title="t('common.delete')"
                @click="deleteProfile(prof)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <p v-if="prof.system_prompt" class="text-xs text-zinc-400 line-clamp-2 leading-relaxed">
            {{ prof.system_prompt }}
          </p>
        </div>
      </div>
    </section>

    <!-- 2. 宿主机 CLI 运行环境与路径配置 -->
    <section class="app-panel rounded-2xl p-6 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <AppIcon icon="terminal" accent="obsidian" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('agentSet.cliTitle') }}</h3>
            <p class="text-xs text-zinc-400">{{ t('agentSet.cliSub') }}</p>
          </div>
        </div>
        <button
          type="button"
          class="btn-secondary btn-sm"
          @click="router.push('/apps/terminal')"
        >
          <Terminal class="w-3.5 h-3.5" />
          <span>{{ t('agents.loginTerminal') }}</span>
        </button>
      </div>

      <!-- CLI 探测状态列表 -->
      <div class="grid grid-cols-1 md:grid-cols-3 gap-3">
        <div
          v-for="ag in detectedAgents"
          :key="ag.id"
          class="app-subpanel rounded-xl p-3.5 space-y-1.5"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-semibold text-white truncate">{{ ag.name }}</span>
            <span
              v-if="ag.planned"
              class="px-1.5 py-0.5 rounded-md text-[10px] bg-white/8 text-zinc-400 shrink-0"
            >
              {{ t('agents.plannedBadge') }}
            </span>
            <span
              v-else-if="ag.installed"
              class="px-1.5 py-0.5 rounded-md text-[10px] bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/25 shrink-0"
            >
              {{ t('agents.installed') }}
            </span>
            <span
              v-else
              class="px-1.5 py-0.5 rounded-md text-[10px] bg-amber-500/15 text-amber-300 ring-1 ring-amber-400/25 shrink-0"
            >
              {{ t('agents.notInstalled') }}
            </span>
          </div>
          <div v-if="ag.version" class="text-[11px] font-mono text-zinc-300 truncate" :title="ag.binary_path">
            {{ ag.version }}
          </div>
          <div v-if="ag.binary_path" class="text-[10px] font-mono text-zinc-500 truncate" :title="ag.binary_path">
            {{ ag.binary_path }}
          </div>
          <div v-else-if="ag.error && !ag.planned" class="text-[11px] text-amber-300/85 leading-snug">
            {{ ag.error }}
          </div>
          <div v-else-if="ag.planned" class="text-[11px] text-zinc-500 leading-snug">
            {{ ag.description }}
          </div>
          <div v-if="ag.login_command && !ag.planned" class="pt-0.5 flex items-center gap-1.5 text-[10px] text-zinc-400">
            <span>登录:</span>
            <code class="px-1.5 py-0.5 rounded bg-black/30 font-mono text-zinc-300">{{ ag.login_command }}</code>
          </div>
        </div>
      </div>

      <!-- 路径与默认策略表单 -->
      <form class="app-subpanel rounded-xl p-4 space-y-3.5" @submit.prevent="saveSettings">
        <div class="space-y-1">
          <label class="text-xs text-zinc-300">{{ t('agents.defaultProjectsDir') }}</label>
          <PathInput
            v-model="settingsForm.default_projects_dir"
            mode="dir"
            placeholder="/home/user/projects"
          />
          <p class="text-[11px] text-zinc-500">{{ t('agents.defaultProjectsDirHint') }}</p>
        </div>

        <div class="space-y-1">
          <label class="text-xs text-zinc-300">{{ t('agents.codexBin') }}</label>
          <PathInput
            v-model="settingsForm.codex_bin"
            mode="all"
            placeholder="/usr/local/bin/codex"
          />
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-3.5">
          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.antigravityBin') }}</label>
            <PathInput
              v-model="settingsForm.antigravity_bin"
              mode="all"
              placeholder="/usr/local/bin/agy"
            />
          </div>
          <div class="space-y-1">
            <label class="text-xs text-zinc-300">{{ t('agents.copilotBin') }}</label>
            <PathInput
              v-model="settingsForm.copilot_bin"
              mode="all"
              placeholder="/usr/local/bin/copilot"
            />
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs text-zinc-300">{{ t('agents.extraPaths') }}</label>
          <textarea
            v-model="settingsForm.extra_paths_text"
            rows="3"
            class="ui-input font-mono text-xs w-full"
            :placeholder="t('agents.extraPathsHint')"
          />
        </div>

        <div class="space-y-1">
          <label class="text-xs text-zinc-300">{{ t('agents.defaultApprovalMode') }}</label>
          <select v-model="settingsForm.default_approval_mode" class="ui-input w-full">
            <option value="approval">{{ t('agents.modeApproval') }}</option>
            <option value="unattended">{{ t('agents.modeUnattended') }}</option>
          </select>
        </div>

        <div class="flex justify-end pt-1">
          <button type="submit" class="btn-primary btn-sm" :disabled="savingSettings">
            {{ savingSettings ? t('common.saving') : t('common.save') }}
          </button>
        </div>
      </form>
    </section>

    <!-- 新建/编辑 Agent 实例弹窗 -->
    <Teleport to="body">
      <div
        v-if="profileModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="profileModalOpen = false"
      >
        <div class="fluent-popover rounded-2xl w-full max-w-lg max-h-[90dvh] overflow-y-auto p-5 space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">
              {{ editingProfileId ? t('agentSet.editProfile') : t('agentSet.newProfile') }}
            </h3>
            <button type="button" class="btn-secondary btn-icon-sm" @click="profileModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="space-y-3.5" @submit.prevent="saveProfile">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agentSet.fieldName') }}</label>
                <input v-model="profileForm.name" type="text" required class="ui-input w-full" placeholder="例如：架构评审" />
              </div>
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agentSet.fieldSlug') }}</label>
                <input
                  v-model="profileForm.slug"
                  type="text"
                  required
                  :disabled="editingIsDefault"
                  class="ui-input font-mono w-full disabled:opacity-60"
                  placeholder="例如：codex-arch"
                />
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agentSet.fieldCLI') }}</label>
                <select v-model="profileForm.cli_type" :disabled="editingIsDefault" class="ui-input w-full disabled:opacity-60">
                  <option value="codex">Codex CLI</option>
                  <option value="antigravity">Antigravity CLI</option>
                  <option value="copilot">GitHub Copilot CLI</option>
                </select>
              </div>
              <div class="space-y-1">
                <label class="text-xs text-zinc-300">{{ t('agentSet.fieldEffort') }}</label>
                <select v-model="profileForm.reasoning_effort" class="ui-input w-full">
                  <option value="">默认思考强度（由 CLI 决定）</option>
                  <option value="low">低 (low)</option>
                  <option value="medium">中 (medium)</option>
                  <option value="high">高 (high)</option>
                  <option value="xhigh">极高 (xhigh)</option>
                  <option value="minimal">极简 (minimal)</option>
                  <option value="none">关闭思考 (none)</option>
                </select>
              </div>
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agentSet.fieldModel') }}</label>
              <input
                v-model="profileForm.model"
                type="text"
                class="ui-input font-mono w-full"
                placeholder="留空则使用 CLI 默认模型（如 gpt-5.4 / claude-sonnet-4.5 / gemini-4-neon）"
              />
            </div>

            <div class="space-y-1">
              <label class="text-xs text-zinc-300">{{ t('agentSet.fieldPrompt') }}</label>
              <textarea
                v-model="profileForm.system_prompt"
                rows="3"
                class="ui-input text-xs w-full resize-y"
                placeholder="可选：为该 Agent 附加固定角色偏好或审查要求..."
              />
            </div>

            <label class="inline-flex items-center gap-2 text-xs text-zinc-300 cursor-pointer select-none">
              <input v-model="profileForm.enabled" type="checkbox" class="ui-checkbox" />
              <span>启用该 Agent（停用后不会出现在 @ 下拉列表中）</span>
            </label>

            <div class="flex justify-end gap-2 pt-2">
              <button type="button" class="btn-secondary btn-sm" @click="profileModalOpen = false">
                {{ t('common.cancel') }}
              </button>
              <button type="submit" class="btn-primary btn-sm" :disabled="savingProfile">
                {{ savingProfile ? t('common.saving') : t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Bot, Pencil, Plus, RefreshCw, Terminal, Trash2, X } from 'lucide-vue-next'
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
  if (!window.confirm(t('agentSet.deleteProfileConfirm', { name: prof.name, slug: prof.slug }))) return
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
