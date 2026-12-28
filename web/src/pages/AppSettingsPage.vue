<template>
  <div class="space-y-6 max-w-4xl">
    <!-- 页面标题 -->
    <MyPanel as="section" class="rounded-2xl p-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold text-white">{{ t('appSet.title') }}</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          {{ t('appSet.subtitle') }}
        </p>
      </div>
      <MyButton
        variant="secondary"
        @click="loadAll"
      >
        <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
        <span>{{ t('appSet.refresh') }}</span>
      </MyButton>
    </MyPanel>

    <!-- 1. 应用商店与 Docker 默认数据目录 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center gap-3">
          <AppIcon icon="box" accent="blue" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">应用商店与 Docker 数据目录</h3>
            <p class="text-xs text-zinc-400">
              统一存放每个应用的 compose.yml 与持久化数据（&lt;目录&gt;/&lt;应用名&gt;/），备份迁移只需打包此目录
            </p>
          </div>
        </div>
      </template>

      <MyForm :novalidate="false"
        class="my-subpanel rounded-xl p-4 gap-3"
        @submit="saveAppSettings('默认应用数据目录已保存')"
      >
        <div class="flex flex-wrap gap-2">
          <PathInput
            v-model="appCfg.apps_data_root"
            class="flex-1 min-w-[220px]"
            required
            :disabled="appsDataRootLocked"
            placeholder="/srv/mingyue/apps"
            input-class="disabled:opacity-65 disabled:cursor-not-allowed"
          />
          <MyButton
            :disabled="appsDataRootLocked"
            variant="secondary" class="disabled:opacity-50 disabled:cursor-not-allowed"
            @click="appCfg.apps_data_root = defaultAppsDataRoot"
          >
            {{ t('appSet.fillDefault') }}
          </MyButton>
          <MyButton
            type="submit"
            :disabled="savingCfg || appsDataRootLocked"
            variant="primary" class="disabled:opacity-50 disabled:cursor-not-allowed"
          >
            {{ t('common.save') }}
          </MyButton>
        </div>

        <p
          v-if="appsDataRootLocked"
          class="rounded-lg bg-amber-500/12 border border-amber-400/25 px-3 py-2 text-xs text-amber-200 leading-relaxed"
        >
          当前数据目录已被使用（检测到 {{ appsDataRootAppCount }} 个应用目录），暂不支持修改。如需更换路径，请先删除所有相关容器并清理该目录下的应用后再修改。
        </p>
      </MyForm>
    </MyCard>

    <!-- 2. 文件管理设置 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center gap-3">
          <AppIcon icon="folder-open" accent="amber" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('appSet.filesTitle') }}</h3>
            <p class="text-xs text-zinc-400">{{ t('appSet.filesSubtitle') }}</p>
          </div>
        </div>
      </template>

      <MyPanel sub class="rounded-xl p-4 flex flex-wrap items-center justify-between gap-4">
        <div class="space-y-1 max-w-xl">
          <div class="text-sm font-medium text-white">{{ t('appSet.filesAllowSys') }}</div>
          <p class="text-xs text-zinc-400 leading-relaxed">
            {{ t('appSet.filesAllowSysDesc') }}
          </p>
        </div>

        <MySwitch
          v-model="appCfg.files_allow_system_dirs"
          :aria-label="t('appSet.filesAllowSys')"
          :disabled="savingCfg"
          @update:model-value="saveAppSettings('文件管理目录访问策略已更新')"
          class="shrink-0"
        />
      </MyPanel>
    </MyCard>

    <!-- 2. Anydrop 快传存储目录与迁移 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center gap-3">
          <AppIcon icon="send" accent="violet" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('appSet.anydropTitle') }}</h3>
            <p class="text-xs text-zinc-400">{{ t('appSet.anydropSubtitle') }}</p>
          </div>
        </div>
      </template>

      <MyPanel sub class="rounded-xl p-4 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span class="text-zinc-400">{{ t('appSet.anydropCurrentDir') }}</span>
          <code class="px-2.5 py-1 rounded-lg bg-violet-500/15 text-violet-200 font-mono">
            {{ appCfg.anydrop_storage_dir || defaultAnydropDir }}
          </code>
        </div>

        <MyForm :novalidate="false" class="gap-3 pt-2 border-t border-white/8" @submit="runAnydropMigrate">
          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">{{ t('appSet.anydropNewDirLabel') }}</label>
            <div class="flex flex-wrap gap-2">
              <PathInput
                v-model="anydropTargetDir"
                class="flex-1 min-w-[220px]"
                required
                placeholder="/mnt/data/Anydrop"
              />
              <MyButton
                variant="secondary"
                @click="anydropTargetDir = defaultAnydropDir"
              >
                {{ t('appSet.fillDefault') }}
              </MyButton>
            </div>
          </div>

          <MyCheckbox v-model="anydropMoveFiles" class="text-zinc-300">
            {{ t('appSet.anydropMoveFiles') }}
          </MyCheckbox>

          <div class="flex flex-wrap items-center gap-3 pt-1">
            <MyButton
              type="submit"
              :disabled="migratingAnydrop || !anydropTargetDir.trim()"
              variant="primary"
            >
              <FolderSync class="w-3.5 h-3.5" />
              <span>{{ migratingAnydrop ? t('appSet.migrating') : anydropMoveFiles ? t('appSet.switchAndMigrate') : t('appSet.switchOnly') }}</span>
            </MyButton>
          </div>

          <div
            v-if="lastMigrateResult"
            class="rounded-xl bg-emerald-500/12 border border-emerald-400/30 p-3 text-xs text-emerald-200 space-y-1"
          >
            <div class="font-medium">{{ t('appSet.migratedTo', { dir: lastMigrateResult.new_dir }) }}</div>
            <div class="text-emerald-300/85">
              {{ t('appSet.migratedStats', { files: lastMigrateResult.moved_files, bytes: formatBytes(lastMigrateResult.total_bytes), msgs: lastMigrateResult.updated_messages }) }}
            </div>
          </div>
        </MyForm>
      </MyPanel>
    </MyCard>

    <!-- 3. 终端管理 sudo 状态与切换指引 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3">
            <AppIcon icon="terminal" accent="obsidian" size="sm" />
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('appSet.terminalTitle') }}</h3>
              <p class="text-xs text-zinc-400">{{ t('appSet.terminalSubtitle') }}</p>
            </div>
          </div>

          <span
            class="px-3 py-1 rounded-full text-xs font-medium"
            :class="
              !termStatus.enabled
                ? 'bg-zinc-800 text-zinc-300 ring-1 ring-white/10'
                : termStatus.allow_sudo
                  ? 'bg-amber-500/15 text-amber-200 ring-1 ring-amber-400/35'
                  : 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
            "
          >
            {{
              !termStatus.enabled
                ? t('appSet.termLocked')
                : termStatus.allow_sudo
                  ? t('appSet.termSudo')
                  : t('appSet.termRestricted')
            }}
          </span>
        </div>
      </template>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
        <MyPanel sub class="rounded-xl p-3 space-y-1">
          <div class="text-zinc-400">{{ t('appSet.termGate') }}</div>
          <div class="font-semibold" :class="termStatus.enabled ? 'text-emerald-300' : 'text-zinc-300'">
            {{ termStatus.enabled ? t('appSet.termUnlocked') : t('appSet.termDefaultLock') }}
          </div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3 space-y-1">
          <div class="text-zinc-400">{{ t('appSet.termKernelSudo') }}</div>
          <div class="font-semibold" :class="termStatus.allow_sudo ? 'text-amber-300' : 'text-emerald-300'">
            {{ termStatus.allow_sudo ? t('appSet.termSudoAllowed') : t('appSet.termSudoDenied') }}
          </div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3 space-y-1">
          <div class="text-zinc-400">{{ t('appSet.termIdentity') }}</div>
          <div class="font-mono text-zinc-100 truncate">
            {{ termStatus.os_user || '-' }} · {{ termStatus.shell || '-' }}
          </div>
        </MyPanel>
        <MyPanel sub class="rounded-xl p-3 space-y-1">
          <div class="text-zinc-400">{{ t('appSet.termSessions') }}</div>
          <div class="font-mono text-sky-300">
            {{ termStatus.active_sessions }} / {{ termStatus.max_sessions }}
          </div>
        </MyPanel>
      </div>

      <MyPanel sub class="rounded-xl p-4 space-y-3">
        <p class="text-xs text-zinc-400 leading-relaxed">
          {{ t('appSet.termGuide') }}
        </p>

        <div class="space-y-2">
          <div
            v-for="item in terminalCmds"
            :key="item.cmd"
            class="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-[#090c14] border border-white/10 px-3.5 py-2.5"
          >
            <div class="min-w-0 space-y-0.5">
              <div class="text-[11px] text-zinc-400">{{ item.label }}</div>
              <code class="text-xs font-mono block truncate" :class="item.color">{{ item.cmd }}</code>
            </div>
            <MyButton
              variant="secondary" size="xs" class="shrink-0 keep-light-text"
              @click="copyCmd(item.cmd)"
            >
              <Copy class="w-3.5 h-3.5" />
              <span>{{ t('common.copy') }}</span>
            </MyButton>
          </div>
        </div>
      </MyPanel>
    </MyCard>

    <!-- 4. 共享管理外部配置策略 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center gap-3">
          <AppIcon icon="share-2" accent="indigo" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('appSet.sharesTitle') }}</h3>
            <p class="text-xs text-zinc-400">
              {{ t('appSet.sharesSubtitle') }}
            </p>
          </div>
        </div>
      </template>

      <div class="space-y-3">
        <MyPanel sub class="rounded-xl p-4 flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-1 max-w-xl">
            <div class="text-sm font-medium text-white">{{ t('appSet.sharesInclude') }}</div>
            <p class="text-xs text-zinc-400 leading-relaxed">
              {{ t('appSet.sharesIncludeDesc') }}
            </p>
          </div>
          <MySwitch
            v-model="appCfg.shares_include_external"
            :aria-label="t('appSet.sharesInclude')"
            :disabled="savingCfg"
            @update:model-value="onIncludeExternalChanged"
            class="shrink-0"
          />
        </MyPanel>

        <MyPanel sub
          class="rounded-xl p-4 flex flex-wrap items-center justify-between gap-4 transition-opacity"
          :class="
            appCfg.shares_include_external
              ? '!border-amber-400/30 opacity-100'
              : 'opacity-50'
          "
        >
          <div class="space-y-1 max-w-xl">
            <div class="flex items-center gap-2">
              <span class="text-sm font-medium text-white">{{ t('appSet.sharesManage') }}</span>
              <span class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300">{{ t('appSet.caution') }}</span>
            </div>
            <p class="text-xs text-zinc-400 leading-relaxed">
              {{ t('appSet.sharesManageDesc') }}
            </p>
          </div>
          <MySwitch
            v-model="appCfg.shares_manage_external"
            :aria-label="t('appSet.sharesManage')"
            :disabled="savingCfg || !appCfg.shares_include_external"
            @update:model-value="saveAppSettings('外部共享纳管策略已更新')"
            class="shrink-0"
          />
        </MyPanel>
      </div>
    </MyCard>

    <!-- 5. 站内通知与外部 Webhook 告警策略 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center gap-3">
          <AppIcon icon="activity" accent="rose" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('alerts.title') }}</h3>
            <p class="text-xs text-zinc-400">{{ t('alerts.subtitle') }}</p>
          </div>
        </div>
      </template>

      <MyPanel sub class="rounded-xl p-4 flex items-center justify-between gap-4">
        <span class="text-sm font-medium text-white">{{ t('alerts.enabled') }}</span>
        <MySwitch
          v-model="alertCfg.enabled"
          :aria-label="t('alerts.enabled')"
          class="shrink-0"
        />
      </MyPanel>

      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.cpuThreshold') }}</label>
          <MyInput v-model.number="alertCfg.cpu_threshold" type="number" min="0" max="100" size="sm" class="font-mono" />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.memThreshold') }}</label>
          <MyInput v-model.number="alertCfg.mem_threshold" type="number" min="0" max="100" size="sm" class="font-mono" />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.diskThreshold') }}</label>
          <MyInput v-model.number="alertCfg.disk_threshold" type="number" min="0" max="100" size="sm" class="font-mono" />
        </div>
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.cooldown') }}</label>
          <MyInput v-model.number="alertCfg.cooldown_min" type="number" min="1" max="1440" size="sm" class="font-mono" />
        </div>
      </div>

      <MyPanel sub class="rounded-xl p-4 flex items-center justify-between gap-4">
        <span class="text-xs sm:text-sm text-zinc-200">{{ t('alerts.notifyCronFailure') }}</span>
        <MySwitch
          v-model="alertCfg.notify_cron_failure"
          :aria-label="t('alerts.notifyCronFailure')"
          class="shrink-0"
        />
      </MyPanel>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.webhookType') }}</label>
          <MySelect v-model="alertCfg.webhook_type" data-size="sm">
            <option value="generic">Generic JSON</option>
            <option value="feishu">飞书 / Lark</option>
            <option value="wecom">企业微信 (WeCom)</option>
            <option value="discord">Discord</option>
            <option value="gotify">Gotify</option>
          </MySelect>
        </div>
        <div class="sm:col-span-2">
          <label class="block text-xs text-zinc-400 mb-1">{{ t('alerts.webhookUrl') }}</label>
          <MyInput
            v-model="alertCfg.webhook_url"
            type="url"
            placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..."
            data-size="sm" class="font-mono"
          />
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2.5 pt-1">
        <MyButton :disabled="savingAlerts" variant="primary" size="sm" @click="saveAlertSettings">
          {{ savingAlerts ? t('common.saving') : t('alerts.saveBtn') }}
        </MyButton>
        <MyButton :disabled="testingAlert" variant="secondary" size="sm" @click="sendTestAlert">
          {{ t('alerts.testBtn') }}
        </MyButton>
      </div>
    </MyCard>
  </div>
</template>

<script setup lang="ts">
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyForm, MyCard, MyCheckbox, MyInput, MyPanel, MySelect, MySwitch } from '@mingyue-ui/vue'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Copy, FolderSync, RefreshCw } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import PathInput from '@/components/PathInput.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'
import { formatBytes } from '@/utils/format'

const { t } = useI18n()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const loading = ref(false)
const savingCfg = ref(false)
const migratingAnydrop = ref(false)
const defaultAnydropDir = ref('')
const defaultAppsDataRoot = ref('/srv/mingyue/apps')
const appsDataRootLocked = ref(false)
const appsDataRootAppCount = ref(0)
const anydropTargetDir = ref('')
const anydropMoveFiles = ref(true)

const lastMigrateResult = ref<{
  old_dir: string
  new_dir: string
  moved_files: number
  updated_messages: number
  total_bytes: number
} | null>(null)

const appCfg = reactive({
  files_allow_system_dirs: false,
  anydrop_storage_dir: '',
  shares_include_external: false,
  shares_manage_external: false,
  apps_data_root: '/srv/mingyue/apps',
})

const termStatus = reactive({
  enabled: false,
  allow_sudo: false,
  os_user: '',
  shell: '',
  active_sessions: 0,
  max_sessions: 4,
  enable_command: 'sudo mingyue feature enable terminal',
  enable_sudo_command: 'sudo mingyue feature enable terminal --allow-sudo',
  disable_command: 'sudo mingyue feature disable terminal',
})

const terminalCmds = computed(() => [
  {
    label: '启用 / 切回安全受限模式（纯普通用户，禁止 sudo）',
    cmd: termStatus.enable_command,
    color: 'text-emerald-300',
  },
  {
    label: '显式放开应急手输密码 sudo（写入 systemd drop-in 并重启主服务）',
    cmd: termStatus.enable_sudo_command,
    color: 'text-amber-200',
  },
  {
    label: '关闭网页终端入口并自动恢复 NoNewPrivileges=true 保护',
    cmd: termStatus.disable_command,
    color: 'text-zinc-300',
  },
  {
    label: '安装部署时直接开启终端 sudo 权限',
    cmd: 'sudo ./mingyue install --allow-terminal-sudo',
    color: 'text-sky-300',
  },
])

async function loadAll() {
  loading.value = true
  try {
    const [appRes, termRes] = await Promise.all([
      apiClient.GET('/api/v1/settings/apps'),
      apiClient.GET('/api/v1/terminal/status'),
    ])
    if (appRes.data) {
      appCfg.files_allow_system_dirs = appRes.data.files_allow_system_dirs
      appCfg.anydrop_storage_dir = appRes.data.anydrop_storage_dir
      appCfg.shares_include_external = appRes.data.shares_include_external
      appCfg.shares_manage_external = appRes.data.shares_manage_external
      appCfg.apps_data_root = appRes.data.apps_data_root || appRes.data.default_apps_data_root || '/srv/mingyue/apps'
      defaultAnydropDir.value = appRes.data.default_anydrop_dir
      defaultAppsDataRoot.value = appRes.data.default_apps_data_root || '/srv/mingyue/apps'
      appsDataRootLocked.value = Boolean(appRes.data.apps_data_root_locked)
      appsDataRootAppCount.value = appRes.data.apps_data_root_app_count ?? 0
      if (!anydropTargetDir.value) {
        anydropTargetDir.value = appRes.data.anydrop_storage_dir || appRes.data.default_anydrop_dir
      }
    }
    if (termRes.data) {
      Object.assign(termStatus, termRes.data)
    }
  } finally {
    loading.value = false
  }
}

async function saveAppSettings(successMsg: string) {
  savingCfg.value = true
  try {
    const { data, error } = await apiClient.PUT('/api/v1/settings/apps', {
      body: { ...appCfg },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '保存应用设置失败'))
      await loadAll()
      return
    }
    appCfg.files_allow_system_dirs = data.files_allow_system_dirs
    appCfg.anydrop_storage_dir = data.anydrop_storage_dir
    appCfg.shares_include_external = data.shares_include_external
    appCfg.shares_manage_external = data.shares_manage_external
    appCfg.apps_data_root = data.apps_data_root || defaultAppsDataRoot.value
    appsDataRootLocked.value = Boolean(data.apps_data_root_locked)
    appsDataRootAppCount.value = data.apps_data_root_app_count ?? 0
    toast.success(successMsg)
  } finally {
    savingCfg.value = false
  }
}

function onIncludeExternalChanged() {
  if (!appCfg.shares_include_external) {
    appCfg.shares_manage_external = false
  }
  void saveAppSettings('共享发现策略已更新')
}

async function runAnydropMigrate() {
  const target = anydropTargetDir.value.trim()
  if (!target) return
  if (target === appCfg.anydrop_storage_dir) {
    toast.info('目标目录与当前存储目录相同，无需迁移')
    return
  }
  const confirmMsg = anydropMoveFiles.value
    ? `确认将 Anydrop 存储目录迁移至「${target}」并移动所有历史附件吗？`
    : `确认将 Anydrop 新上传附件目录切换至「${target}」吗？（旧文件将保留在原目录）`
  if (!(await confirmAction(confirmMsg))) return

  migratingAnydrop.value = true
  lastMigrateResult.value = null
  try {
    const { data, error } = await apiClient.POST('/api/v1/settings/apps/anydrop/migrate', {
      body: {
        target_dir: target,
        move_files: anydropMoveFiles.value,
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '迁移 Anydrop 存储目录失败'))
      return
    }
    appCfg.anydrop_storage_dir = data.new_dir
    anydropTargetDir.value = data.new_dir
    lastMigrateResult.value = data
    toast.success('Anydrop 存储目录迁移完成')
  } finally {
    migratingAnydrop.value = false
  }
}

async function copyCmd(cmd: string) {
  const ok = await copyToClipboard(cmd)
  if (ok) {
    toast.success(`已复制命令: ${cmd}`)
  } else {
    toast.info(cmd)
  }
}

watch(
  () => telemetry.featuresTick,
  () => {
    void loadAll()
  },
)

const savingAlerts = ref(false)
const testingAlert = ref(false)
const alertCfg = reactive({
  enabled: true,
  cpu_threshold: 90,
  mem_threshold: 90,
  disk_threshold: 90,
  notify_cron_failure: true,
  webhook_type: 'generic',
  webhook_url: '',
  cooldown_min: 15,
})

async function loadAlertSettings() {
  const { data } = await apiClient.GET('/api/v1/notifications/settings')
  if (data) {
    Object.assign(alertCfg, data)
  }
}

async function saveAlertSettings() {
  savingAlerts.value = true
  try {
    const { data, error } = await apiClient.PUT('/api/v1/notifications/settings', {
      body: { ...alertCfg },
    })
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    Object.assign(alertCfg, data)
    toast.success(t('alerts.saved'))
  } finally {
    savingAlerts.value = false
  }
}

async function sendTestAlert() {
  testingAlert.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/notifications/test')
    if (error || !data) {
      toast.error(extractApiError(error))
      return
    }
    toast.success(data.message)
    void telemetry.fetchNotifications()
  } finally {
    testingAlert.value = false
  }
}

onMounted(() => {
  void loadAll()
  void loadAlertSettings()
})
</script>
