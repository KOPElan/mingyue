<template>
  <div class="space-y-6 max-w-4xl">
    <!-- 页面标题 -->
    <section class="fluent-acrylic rounded-2xl p-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h2 class="text-lg font-semibold text-white">应用设置</h2>
        <p class="text-xs text-zinc-400 mt-0.5">
          集中管理各个核心应用的权限边界、存储目录迁移与外部配置兼容策略，所有变更均实时热生效
        </p>
      </div>
      <button
        type="button"
        class="px-3.5 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-xs text-zinc-200 inline-flex items-center gap-1.5"
        @click="loadAll"
      >
        <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
        <span>刷新状态</span>
      </button>
    </section>

    <!-- 1. 文件管理设置 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex items-center gap-3">
        <AppIcon icon="folder-open" accent="amber" size="sm" />
        <div>
          <h3 class="text-base font-semibold text-white">文件管理</h3>
          <p class="text-xs text-zinc-400">控制网页文件管理器可浏览与操作的目录边界</p>
        </div>
      </div>

      <div class="rounded-xl bg-black/28 border border-white/8 p-4 flex flex-wrap items-center justify-between gap-4">
        <div class="space-y-1 max-w-xl">
          <div class="text-sm font-medium text-white">允许访问 Linux 系统目录</div>
          <p class="text-xs text-zinc-400 leading-relaxed">
            关闭时仅允许访问当前运行用户主目录（<code class="text-amber-300">~</code>）、Anydrop 目录以及
            <code class="text-amber-300">/mnt</code>、<code class="text-amber-300">/media</code>、<code class="text-amber-300">/srv</code>；开启后可浏览系统根目录
            <code class="text-zinc-200">/</code> 及 <code class="text-zinc-200">/etc</code>、<code class="text-zinc-200">/var</code> 等路径（仍受当前普通用户 Linux 权限约束）。
          </p>
        </div>

        <label class="relative inline-flex items-center cursor-pointer shrink-0">
          <input
            v-model="appCfg.files_allow_system_dirs"
            type="checkbox"
            class="sr-only peer"
            :disabled="savingCfg"
            @change="saveAppSettings('文件管理目录访问策略已更新')"
          />
          <div
            class="w-11 h-6 rounded-full bg-white/15 peer-checked:bg-amber-400 transition-colors after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-5 after:h-5 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5"
          />
        </label>
      </div>
    </section>

    <!-- 2. Anydrop 快传存储目录与迁移 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex items-center gap-3">
        <AppIcon icon="send" accent="violet" size="sm" />
        <div>
          <h3 class="text-base font-semibold text-white">Anydrop 快传</h3>
          <p class="text-xs text-zinc-400">管理跨设备上传的图片、视频与附件在宿主机上的落盘目录及迁移</p>
        </div>
      </div>

      <div class="rounded-xl bg-black/28 border border-white/8 p-4 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
          <span class="text-zinc-400">当前生效存储目录</span>
          <code class="px-2.5 py-1 rounded-lg bg-violet-500/15 text-violet-200 font-mono">
            {{ appCfg.anydrop_storage_dir || defaultAnydropDir }}
          </code>
        </div>

        <form class="space-y-3 pt-2 border-t border-white/8" @submit.prevent="runAnydropMigrate">
          <div>
            <label class="block text-xs text-zinc-400 mb-1.5">新存储目录绝对路径（例如挂载的大容量硬盘路径 /mnt/data/Anydrop）</label>
            <div class="flex flex-wrap gap-2">
              <input
                v-model="anydropTargetDir"
                required
                placeholder="/mnt/data/Anydrop"
                class="flex-1 min-w-[220px] rounded-xl bg-white/6 border border-white/12 px-3.5 py-2 text-xs font-mono text-white focus:outline-none focus:border-violet-400"
              />
              <button
                type="button"
                class="px-3 py-2 rounded-xl bg-white/6 hover:bg-white/12 text-xs text-zinc-300"
                @click="anydropTargetDir = defaultAnydropDir"
              >
                填入默认路径
              </button>
            </div>
          </div>

          <label class="flex items-start gap-2.5 text-xs text-zinc-300 cursor-pointer">
            <input
              v-model="anydropMoveFiles"
              type="checkbox"
              class="rounded accent-violet-400 w-4 h-4 mt-0.5"
            />
            <span>
              同时将旧目录下的历史附件迁移至新目录，并自动更新数据库中的历史消息路径（支持跨分区/跨硬盘复制迁移）
            </span>
          </label>

          <div class="flex flex-wrap items-center gap-3 pt-1">
            <button
              type="submit"
              :disabled="migratingAnydrop || !anydropTargetDir.trim()"
              class="px-4 py-2 rounded-xl bg-violet-500 hover:bg-violet-400 text-slate-950 font-semibold text-xs inline-flex items-center gap-1.5 disabled:opacity-50"
            >
              <FolderSync class="w-3.5 h-3.5" />
              <span>{{ migratingAnydrop ? '迁移中...' : anydropMoveFiles ? '切换目录并迁移文件' : '仅切换新文件存储目录' }}</span>
            </button>
          </div>

          <div
            v-if="lastMigrateResult"
            class="rounded-xl bg-emerald-500/12 border border-emerald-400/30 p-3 text-xs text-emerald-200 space-y-1"
          >
            <div class="font-medium">✔ 存储目录已切换至 {{ lastMigrateResult.new_dir }}</div>
            <div class="text-emerald-300/85">
              迁移文件：{{ lastMigrateResult.moved_files }} 个（{{ formatBytes(lastMigrateResult.total_bytes) }}） · 更新历史消息路径：{{ lastMigrateResult.updated_messages }} 条
            </div>
          </div>
        </form>
      </div>
    </section>

    <!-- 3. 终端管理 sudo 状态与切换指引 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <AppIcon icon="terminal" accent="obsidian" size="sm" />
          <div>
            <h3 class="text-base font-semibold text-white">终端管理</h3>
            <p class="text-xs text-zinc-400">查看实时 Linux 内核 NoNewPrivs 提权状态及 CLI 模式切换指引</p>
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
              ? '🔒 网页终端未启用'
              : termStatus.allow_sudo
                ? '⚠ 允许应急手输密码 sudo'
                : '🔒 安全受限模式 (禁止 sudo)'
          }}
        </span>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
        <div class="rounded-xl bg-black/28 border border-white/6 p-3 space-y-1">
          <div class="text-zinc-400">特权门禁</div>
          <div class="font-semibold" :class="termStatus.enabled ? 'text-emerald-300' : 'text-zinc-300'">
            {{ termStatus.enabled ? '已解锁' : '默认锁定' }}
          </div>
        </div>
        <div class="rounded-xl bg-black/28 border border-white/6 p-3 space-y-1">
          <div class="text-zinc-400">内核 sudo 策略</div>
          <div class="font-semibold" :class="termStatus.allow_sudo ? 'text-amber-300' : 'text-emerald-300'">
            {{ termStatus.allow_sudo ? '允许 (需密码)' : '禁止 (NoNewPrivs)' }}
          </div>
        </div>
        <div class="rounded-xl bg-black/28 border border-white/6 p-3 space-y-1">
          <div class="text-zinc-400">运行身份 / Shell</div>
          <div class="font-mono text-zinc-100 truncate">
            {{ termStatus.os_user || '-' }} · {{ termStatus.shell || '-' }}
          </div>
        </div>
        <div class="rounded-xl bg-black/28 border border-white/6 p-3 space-y-1">
          <div class="text-zinc-400">活跃终端会话</div>
          <div class="font-mono text-sky-300">
            {{ termStatus.active_sessions }} / {{ termStatus.max_sessions }}
          </div>
        </div>
      </div>

      <div class="rounded-xl bg-black/28 border border-white/8 p-4 space-y-3">
        <p class="text-xs text-zinc-400 leading-relaxed">
          为守住“Web 端无法自行提权”的安全边界，终端的 <code class="text-zinc-200">sudo</code> 策略仅支持通过宿主机终端 CLI 显式切换（自动管理 <code class="text-sky-300">/etc/systemd/system/mingyue.service.d/10-terminal-sudo.conf</code> 隔离配置）：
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
            <button
              type="button"
              class="px-2.5 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-xs text-zinc-200 inline-flex items-center gap-1 shrink-0"
              @click="copyCmd(item.cmd)"
            >
              <Copy class="w-3.5 h-3.5" />
              <span>复制</span>
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 4. 共享管理外部配置策略 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex items-center gap-3">
        <AppIcon icon="share-2" accent="indigo" size="sm" />
        <div>
          <h3 class="text-base font-semibold text-white">共享管理 (Samba / NFS)</h3>
          <p class="text-xs text-zinc-400">
            决定是否扫描并管理非 <code class="text-indigo-300">mingyue.conf</code> / <code class="text-indigo-300">mingyue.exports</code> 中已有的宿主机共享配置
          </p>
        </div>
      </div>

      <div class="space-y-3">
        <div class="rounded-xl bg-black/28 border border-white/8 p-4 flex flex-wrap items-center justify-between gap-4">
          <div class="space-y-1 max-w-xl">
            <div class="text-sm font-medium text-white">展示宿主机已有外部共享（只读发现）</div>
            <p class="text-xs text-zinc-400 leading-relaxed">
              开启后，「共享管理」页将同时读取 <code class="text-zinc-200">/etc/samba/smb.conf</code>、<code class="text-zinc-200">/etc/samba/smb.conf.d/*.conf</code>、<code class="text-zinc-200">/etc/exports</code> 及 <code class="text-zinc-200">/etc/exports.d/*.exports</code> 中非 MingYue 创建的共享，方便统一查看与复制连接地址。
            </p>
          </div>
          <label class="relative inline-flex items-center cursor-pointer shrink-0">
            <input
              v-model="appCfg.shares_include_external"
              type="checkbox"
              class="sr-only peer"
              :disabled="savingCfg"
              @change="onIncludeExternalChanged"
            />
            <div
              class="w-11 h-6 rounded-full bg-white/15 peer-checked:bg-indigo-400 transition-colors after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-5 after:h-5 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5"
            />
          </label>
        </div>

        <div
          class="rounded-xl bg-black/28 border p-4 flex flex-wrap items-center justify-between gap-4 transition-opacity"
          :class="
            appCfg.shares_include_external
              ? 'border-amber-400/20 opacity-100'
              : 'border-white/6 opacity-50'
          "
        >
          <div class="space-y-1 max-w-xl">
            <div class="flex items-center gap-2">
              <span class="text-sm font-medium text-white">允许纳管、编辑与删除宿主机外部共享</span>
              <span class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300">谨慎开启</span>
            </div>
            <p class="text-xs text-zinc-400 leading-relaxed">
              开启后，可在「共享管理」中直接编辑（自动迁移至 MingYue 独立托管片段）或移除系统中原有配置文件里的共享条目。首次修改任意外部文件前会自动备份为 <code class="text-amber-200">*.mingyue.bak</code>，且校验失败自动回滚。
            </p>
          </div>
          <label class="relative inline-flex items-center shrink-0" :class="appCfg.shares_include_external ? 'cursor-pointer' : 'cursor-not-allowed'">
            <input
              v-model="appCfg.shares_manage_external"
              type="checkbox"
              class="sr-only peer"
              :disabled="savingCfg || !appCfg.shares_include_external"
              @change="saveAppSettings('外部共享纳管策略已更新')"
            />
            <div
              class="w-11 h-6 rounded-full bg-white/15 peer-checked:bg-amber-400 transition-colors after:content-[''] after:absolute after:top-0.5 after:left-0.5 after:w-5 after:h-5 after:rounded-full after:bg-white after:transition-transform peer-checked:after:translate-x-5"
            />
          </label>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Copy, FolderSync, RefreshCw } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'
import { formatBytes } from '@/utils/format'

const telemetry = useTelemetryStore()
const toast = useToastStore()

const loading = ref(false)
const savingCfg = ref(false)
const migratingAnydrop = ref(false)
const defaultAnydropDir = ref('')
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
      defaultAnydropDir.value = appRes.data.default_anydrop_dir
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
  if (!window.confirm(confirmMsg)) return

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

onMounted(() => {
  void loadAll()
})
</script>
