<template>
  <div class="space-y-5">
    <!-- 顶部概览 -->
    <section class="fluent-acrylic rounded-2xl p-5 flex flex-wrap items-center justify-between gap-4">
      <div class="space-y-1">
        <h2 class="text-xl font-semibold text-white flex items-center gap-2">
          <Box class="w-5 h-5 text-cyan-400" />
          <span>Docker 容器与一键上墙</span>
        </h2>
        <p class="text-xs text-zinc-400">
          所有容器操作均通过 <code class="text-sky-300">mingyue-helper</code> 受控白名单通道执行并记录审计，支持一键将容器端口发布到个人门户桌面。
        </p>
      </div>

      <div class="flex items-center gap-2.5">
        <span
          v-if="enabled && running"
          class="px-3 py-1 rounded-full text-xs bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30"
        >
          Engine v{{ serverVersion || 'active' }} · 运行中 {{ runningCount }}/{{ containers.length }}
        </span>
        <button
          type="button"
          class="px-3.5 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-xs text-zinc-200 inline-flex items-center gap-1.5"
          @click="loadSummary"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
          <span>刷新</span>
        </button>
      </div>
    </section>

    <!-- 特权未启用引导卡 (CLI 解锁后通过 SSE 自动切换为管理视图！) -->
    <section v-if="!enabled && dockerFeature" class="max-w-2xl">
      <FeatureGateCard :feature="dockerFeature" @probed="loadSummary" />
    </section>

    <!-- 已启用但 Docker 服务异常提示 -->
    <section
      v-else-if="enabled && (!helperReachable || !running || errorMessage)"
      class="fluent-acrylic rounded-2xl p-6 space-y-2 border border-amber-400/30"
    >
      <div class="text-sm font-semibold text-amber-200">Docker 引擎暂不可用</div>
      <p class="text-xs text-zinc-300">
        {{ errorMessage || '未检测到运行中的 Docker Daemon，请确认宿主机已启动 docker 服务。' }}
      </p>
    </section>

    <!-- 容器与镜像管理主工作区 -->
    <template v-else-if="enabled">
      <div class="flex items-center gap-2">
        <button
          type="button"
          class="px-4 py-1.5 rounded-full text-xs font-medium transition-colors"
          :class="activeTab === 'containers' ? 'bg-cyan-400 text-slate-950' : 'bg-white/6 text-zinc-300 hover:bg-white/12'"
          @click="activeTab = 'containers'"
        >
          容器列表 ({{ containers.length }})
        </button>
        <button
          type="button"
          class="px-4 py-1.5 rounded-full text-xs font-medium transition-colors"
          :class="activeTab === 'images' ? 'bg-cyan-400 text-slate-950' : 'bg-white/6 text-zinc-300 hover:bg-white/12'"
          @click="activeTab = 'images'"
        >
          本地镜像 ({{ images.length }})
        </button>
      </div>

      <!-- 容器列表 -->
      <section v-if="activeTab === 'containers'" class="space-y-3">
        <div v-if="containers.length === 0" class="fluent-card rounded-2xl p-10 text-center text-sm text-zinc-400">
          宿主机当前没有任何 Docker 容器
        </div>

        <div
          v-for="c in containers"
          :key="c.id"
          class="fluent-card rounded-2xl p-4 flex flex-wrap items-center justify-between gap-4"
        >
          <div class="space-y-1 min-w-0 flex-1">
            <div class="flex flex-wrap items-center gap-2">
              <span
                class="w-2 h-2 rounded-full shrink-0"
                :class="c.state === 'running' ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-zinc-500'"
              />
              <span class="text-sm font-semibold text-white">{{ c.name }}</span>
              <span class="text-[11px] font-mono text-zinc-400">{{ c.id }}</span>
              <span
                v-if="c.compose_project"
                class="text-[10px] px-2 py-0.5 rounded-full bg-cyan-500/15 text-cyan-300"
              >
                compose: {{ c.compose_project }}
              </span>
            </div>

            <div class="text-xs text-zinc-400 truncate">
              镜像: <code class="text-zinc-300">{{ c.image }}</code> · {{ c.status }}
            </div>

            <div v-if="(c.ports ?? []).length > 0" class="flex flex-wrap items-center gap-1.5 pt-1">
              <span
                v-for="p in c.ports ?? []"
                :key="`${p.host_port}-${p.protocol}`"
                class="text-[11px] font-mono px-2 py-0.5 rounded-md bg-white/6 text-sky-300 border border-white/8"
              >
                :{{ p.host_port }} → {{ p.container_port }}/{{ p.protocol }}
              </span>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <!-- 一键上墙到门户桌面 -->
            <button
              v-if="(c.ports ?? []).length > 0"
              type="button"
              class="px-3 py-1.5 rounded-xl bg-sky-500/20 hover:bg-sky-500/35 text-sky-200 ring-1 ring-sky-400/30 text-xs font-medium inline-flex items-center gap-1"
              @click="openPublishModal(c)"
            >
              <Sparkles class="w-3.5 h-3.5" />
              <span>一键上墙</span>
            </button>

            <button
              v-if="c.state !== 'running'"
              type="button"
              :disabled="busyId === c.id"
              class="px-3 py-1.5 rounded-xl bg-emerald-500/20 hover:bg-emerald-500/35 text-emerald-200 text-xs inline-flex items-center gap-1"
              @click="runAction(c, 'start')"
            >
              <Play class="w-3.5 h-3.5" />
              <span>启动</span>
            </button>

            <button
              v-if="c.state === 'running'"
              type="button"
              :disabled="busyId === c.id"
              class="px-3 py-1.5 rounded-xl bg-amber-500/20 hover:bg-amber-500/35 text-amber-200 text-xs inline-flex items-center gap-1"
              @click="runAction(c, 'stop')"
            >
              <Square class="w-3.5 h-3.5" />
              <span>停止</span>
            </button>

            <button
              type="button"
              :disabled="busyId === c.id"
              class="px-3 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-zinc-200 text-xs inline-flex items-center gap-1"
              @click="runAction(c, 'restart')"
            >
              <RotateCw class="w-3.5 h-3.5" />
              <span>重启</span>
            </button>

            <button
              type="button"
              class="px-3 py-1.5 rounded-xl bg-white/8 hover:bg-white/15 text-zinc-200 text-xs inline-flex items-center gap-1"
              @click="openLogs(c)"
            >
              <Terminal class="w-3.5 h-3.5" />
              <span>日志</span>
            </button>

            <button
              type="button"
              :disabled="busyId === c.id"
              title="删除容器"
              class="p-1.5 rounded-xl hover:bg-rose-500/20 text-zinc-400 hover:text-rose-300"
              @click="runAction(c, 'remove')"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </section>

      <!-- 镜像列表 -->
      <section v-else class="fluent-acrylic rounded-2xl overflow-hidden">
        <div v-if="images.length === 0" class="p-10 text-center text-sm text-zinc-400">
          暂无本地镜像
        </div>
        <div v-else class="overflow-x-auto">
          <table class="w-full text-left text-xs">
            <thead class="text-zinc-400 bg-black/25 border-b border-white/8">
              <tr>
                <th class="py-3 pl-4 pr-3 font-medium">仓库名称</th>
                <th class="py-3 px-3 font-medium">标签</th>
                <th class="py-3 px-3 font-medium">镜像 ID</th>
                <th class="py-3 px-3 font-medium">体积</th>
                <th class="py-3 px-3 font-medium">创建时间</th>
                <th class="py-3 pl-3 pr-4 font-medium text-right">操作</th>
              </tr>
            </thead>
            <tbody class="divide-y divide-white/6">
              <tr v-for="img in images" :key="img.id + img.tag" class="hover:bg-white/5">
                <td class="py-2.5 pl-4 pr-3 font-medium text-white">{{ img.repository }}</td>
                <td class="py-2.5 px-3 font-mono text-cyan-300">{{ img.tag }}</td>
                <td class="py-2.5 px-3 font-mono text-zinc-400">{{ img.id }}</td>
                <td class="py-2.5 px-3 text-zinc-300">{{ img.size }}</td>
                <td class="py-2.5 px-3 text-zinc-400">{{ img.created }}</td>
                <td class="py-2.5 pl-3 pr-4 text-right">
                  <button
                    type="button"
                    class="px-2.5 py-1 rounded-lg hover:bg-rose-500/20 text-rose-300 text-xs"
                    @click="removeImage(img)"
                  >
                    删除
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </template>

    <!-- 容器日志弹窗 -->
    <Teleport to="body">
      <div
        v-if="logContainer"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/78 backdrop-blur-sm"
        @click.self="logContainer = null"
      >
        <div class="fluent-acrylic w-full max-w-4xl max-h-[85vh] rounded-2xl border border-white/15 flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-white/10">
            <div class="text-sm font-semibold text-white">
              容器日志 · <code class="text-cyan-300">{{ logContainer.name }}</code>
            </div>
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="px-3 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-xs text-zinc-200"
                @click="fetchLogs(logContainer.id)"
              >
                刷新日志
              </button>
              <button type="button" class="text-zinc-400 hover:text-white px-1" @click="logContainer = null">
                ✕
              </button>
            </div>
          </div>
          <pre
            class="flex-1 overflow-auto p-4 bg-[#07090f] font-mono text-xs text-zinc-200 leading-relaxed whitespace-pre-wrap"
          >{{ logsLoading ? '正在从特权 Helper 读取容器日志...' : logsText || '(暂无日志输出)' }}</pre>
        </div>
      </div>
    </Teleport>

    <!-- 一键上墙到门户桌面弹窗 -->
    <AppFormModal
      :open="publishModalOpen"
      :editing-app="publishDraft"
      @close="publishModalOpen = false"
      @save="confirmPublishToPortal"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Box, Play, RefreshCw, RotateCw, Sparkles, Square, Terminal, Trash2 } from 'lucide-vue-next'
import {
  apiClient,
  extractApiError,
  type DockerContainer,
  type DockerImage,
  type PortalApp,
  type PortalAppInput,
} from '@/api/client'
import AppFormModal from '@/components/AppFormModal.vue'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const telemetry = useTelemetryStore()
const portal = usePortalStore()
const toast = useToastStore()

const loading = ref(false)
const enabled = ref(false)
const helperReachable = ref(false)
const running = ref(false)
const serverVersion = ref('')
const errorMessage = ref('')
const containers = ref<DockerContainer[]>([])
const images = ref<DockerImage[]>([])
const activeTab = ref<'containers' | 'images'>('containers')
const busyId = ref('')

const logContainer = ref<DockerContainer | null>(null)
const logsText = ref('')
const logsLoading = ref(false)

const publishModalOpen = ref(false)
const publishDraft = ref<PortalApp | null>(null)

const dockerFeature = computed(() => telemetry.features.find((f) => f.id === 'docker') ?? null)
const runningCount = computed(() => containers.value.filter((c) => c.state === 'running').length)

async function loadSummary() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/docker/summary')
    if (error || !data) {
      toast.error(extractApiError(error, '读取 Docker 状态失败'))
      return
    }
    enabled.value = data.enabled
    helperReachable.value = data.helper_reachable
    running.value = data.running
    serverVersion.value = data.server_version ?? ''
    errorMessage.value = data.error_message ?? ''
    containers.value = data.containers ?? []
    images.value = data.images ?? []
  } finally {
    loading.value = false
  }
}

async function runAction(c: DockerContainer, action: 'start' | 'stop' | 'restart' | 'remove') {
  if (action === 'remove' && !window.confirm(`确认强制删除容器「${c.name}」吗？此操作不可撤销。`)) {
    return
  }
  busyId.value = c.id
  try {
    const { error } = await apiClient.POST('/api/v1/docker/containers/{id}/{action}', {
      params: { path: { id: c.id, action } },
    })
    if (error) {
      toast.error(extractApiError(error, '执行容器操作失败'))
      return
    }
    toast.success(`容器 ${c.name} 已执行 ${action}`)
    await loadSummary()
  } finally {
    busyId.value = ''
  }
}

async function openLogs(c: DockerContainer) {
  logContainer.value = c
  await fetchLogs(c.id)
}

async function fetchLogs(containerId: string) {
  logsLoading.value = true
  try {
    const { data, error } = await apiClient.GET('/api/v1/docker/containers/{id}/logs', {
      params: { path: { id: containerId }, query: { tail: 200 } },
    })
    if (error || !data) {
      logsText.value = extractApiError(error, '读取日志失败')
      return
    }
    logsText.value = data.logs
  } finally {
    logsLoading.value = false
  }
}

async function removeImage(img: DockerImage) {
  const label = `${img.repository}:${img.tag}`
  if (!window.confirm(`确认删除本地镜像「${label}」吗？`)) return
  const { error } = await apiClient.DELETE('/api/v1/docker/images/{id}', {
    params: { path: { id: img.id }, query: { force: false } },
  })
  if (error) {
    toast.error(extractApiError(error, '删除镜像失败（可能正被容器占用）'))
    return
  }
  toast.success(`已删除镜像 ${label}`)
  await loadSummary()
}

function openPublishModal(c: DockerContainer) {
  const firstPort = (c.ports ?? [])[0]?.host_port ?? 80
  const host = window.location.hostname || '127.0.0.1'
  publishDraft.value = {
    id: 0,
    title: c.name,
    subtitle: `${c.image} (:${firstPort})`,
    url: `http://${host}:${firstPort}`,
    icon: 'box',
    accent: 'cyan',
    category: 'Docker 应用',
    open_mode: 'new_tab',
    is_dock: false,
    sort_order: 80,
    dock_order: 80,
    created_at: '',
    updated_at: '',
  }
  publishModalOpen.value = true
}

async function confirmPublishToPortal(payload: PortalAppInput) {
  try {
    await portal.createApp(payload)
    toast.success(`已将「${payload.title}」发布到个人门户桌面！`)
    publishModalOpen.value = false
  } catch (err) {
    toast.error(err instanceof Error ? err.message : '发布失败')
  }
}

watch(
  () => telemetry.featuresTick,
  () => {
    loadSummary()
  },
)

onMounted(() => {
  loadSummary()
})
</script>
