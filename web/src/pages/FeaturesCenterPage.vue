<template>
  <div class="space-y-6">
    <!-- 架构与宿主机环境横幅 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="space-y-1">
          <h2 class="text-xl font-semibold text-white flex items-center gap-2">
            <ShieldCheck class="w-5 h-5 text-sky-400" />
            <span>双进程特权分离与模块自举中心</span>
          </h2>
          <p class="text-xs text-zinc-400 leading-relaxed max-w-3xl">
            当前 Web 服务以普通宿主账号非特权运行（文件属主与日常 SSH / Docker 天然一致）；敏感系统操作由终端
            <code class="text-sky-300">sudo mingyue feature enable &lt;模块&gt;</code>
            一键完成软件依赖安装、隔离配置打补丁与 UNIX Socket 特权白名单解锁。
          </p>
        </div>

        <button
          type="button"
          class="px-3.5 py-1.5 rounded-xl text-xs bg-white/8 hover:bg-white/15 text-zinc-200 flex items-center gap-1.5 transition-colors"
          @click="refreshAll"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
          <span>刷新体检</span>
        </button>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">宿主机发行版 & 包管理器</span>
          <div class="text-sm font-medium text-white truncate">
            {{ telemetry.distro?.pretty_name || '检测中...' }}
          </div>
          <div class="text-zinc-400">
            包管理器:
            <code class="text-sky-300">{{ telemetry.distro?.package_manager || 'unknown' }}</code>
            · systemd: {{ telemetry.distro?.has_systemd ? '支持' : '本地开发模式' }}
          </div>
        </div>

        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">特权 Helper UNIX Socket 通道</span>
          <div class="flex items-center gap-2 text-sm font-medium">
            <span
              class="w-2 h-2 rounded-full"
              :class="telemetry.helperReachable ? 'bg-emerald-400' : 'bg-amber-400'"
            />
            <span :class="telemetry.helperReachable ? 'text-emerald-300' : 'text-amber-200'">
              {{ telemetry.helperReachable ? '在线就绪 (白名单受控)' : '未启动 (执行 --dev 或 systemd socket)' }}
            </span>
          </div>
          <div class="text-zinc-400 font-mono truncate" :title="telemetry.helperSocket">
            {{ telemetry.helperSocket || '/run/mingyue/helper.sock' }}
          </div>
        </div>

        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">特权能力锁文件 (仅 root 可写)</span>
          <div class="text-sm font-medium text-white">
            已解锁 {{ enabledCount }} / {{ telemetry.features.length }} 个特权模块
          </div>
          <div class="text-zinc-400 font-mono truncate" :title="telemetry.featuresFile">
            {{ telemetry.featuresFile || '/etc/mingyue/features.json' }}
          </div>
        </div>
      </div>
    </section>

    <!-- 5 大可插拔特权模块卡片网格 -->
    <section class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <FeatureGateCard
        v-for="f in telemetry.features"
        :key="f.id"
        :feature="f"
        @probed="loadAuditLogs"
      />
    </section>

    <!-- 特权与安全审计日志面板 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-base font-semibold text-white">安全与特权操作审计流水</h3>
          <p class="text-xs text-zinc-400 mt-0.5">
            记录所有管理员登录、CLI 赋权变更以及 UNIX Socket 特权 Helper 调用与拦截事件
          </p>
        </div>
        <span class="text-xs text-zinc-400">最近 {{ auditEntries.length }} 条</span>
      </div>

      <div v-if="auditEntries.length === 0" class="py-8 text-center text-sm text-zinc-500">
        暂无审计记录
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="text-zinc-400 border-b border-white/10">
            <tr>
              <th class="py-2.5 pr-4 font-medium">时间</th>
              <th class="py-2.5 px-3 font-medium">执行主体</th>
              <th class="py-2.5 px-3 font-medium">来源通道</th>
              <th class="py-2.5 px-3 font-medium">模块 / 动作</th>
              <th class="py-2.5 px-3 font-medium">状态</th>
              <th class="py-2.5 pl-3 font-medium">详情</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/6 text-zinc-200">
            <tr v-for="(item, idx) in auditEntries" :key="idx" class="hover:bg-white/4">
              <td class="py-2.5 pr-4 font-mono text-zinc-400 whitespace-nowrap">
                {{ formatTime(item.timestamp) }}
              </td>
              <td class="py-2.5 px-3 font-medium">{{ item.actor }}</td>
              <td class="py-2.5 px-3">
                <span class="px-2 py-0.5 rounded bg-white/8 text-zinc-300 font-mono">
                  {{ item.source }}
                </span>
              </td>
              <td class="py-2.5 px-3 font-mono text-sky-300">
                {{ item.feature ? `[${item.feature}] ` : '' }}{{ item.action }}
              </td>
              <td class="py-2.5 px-3">
                <span
                  class="px-2 py-0.5 rounded-full text-[11px] font-medium"
                  :class="{
                    'bg-emerald-500/15 text-emerald-300': item.status === 'success',
                    'bg-amber-500/15 text-amber-300': item.status === 'denied',
                    'bg-rose-500/15 text-rose-300': item.status === 'error',
                  }"
                >
                  {{ item.status }}
                </span>
              </td>
              <td class="py-2.5 pl-3 text-zinc-400 max-w-xs truncate">
                {{ item.detail || item.target || '-' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RefreshCw, ShieldCheck } from 'lucide-vue-next'
import { apiClient, type AuditEntry } from '@/api/client'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useTelemetryStore } from '@/stores/telemetry'

const telemetry = useTelemetryStore()
const auditEntries = ref<AuditEntry[]>([])
const loading = ref(false)

const enabledCount = computed(() => telemetry.features.filter((f) => f.enabled).length)

async function loadAuditLogs() {
  const { data } = await apiClient.GET('/api/v1/system/audit', {
    params: { query: { limit: 25 } },
  })
  if (data) {
    auditEntries.value = data.entries ?? []
  }
}

async function refreshAll() {
  loading.value = true
  try {
    await Promise.all([telemetry.fetchFeatures(), loadAuditLogs()])
  } finally {
    loading.value = false
  }
}

function formatTime(iso: string): string {
  try {
    return new Date(iso).toLocaleString('zh-CN', { hour12: false })
  } catch {
    return iso
  }
}

onMounted(() => {
  refreshAll()
})
</script>
