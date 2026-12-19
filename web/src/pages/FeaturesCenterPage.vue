<template>
  <div class="space-y-6">
    <!-- 架构与宿主机环境横幅 -->
    <section class="fluent-acrylic rounded-2xl p-6 space-y-4">
      <div class="flex flex-wrap items-start justify-between gap-4">
        <div class="space-y-1">
          <h2 class="text-xl font-semibold text-white flex items-center gap-2">
            <ShieldCheck class="w-5 h-5 ui-accent-text" />
            <span>{{ t('features.title') }}</span>
          </h2>
          <p class="text-xs text-zinc-400 leading-relaxed max-w-3xl">
            {{ t('features.subtitle') }}
          </p>
        </div>

        <button
          type="button"
          class="btn-secondary"
          @click="refreshAll"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
          <span>{{ t('features.refreshBtn') }}</span>
        </button>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">{{ t('features.distroLabel') }}</span>
          <div class="text-sm font-medium text-white truncate">
            {{ telemetry.distro?.pretty_name || t('features.detecting') }}
          </div>
          <div class="text-zinc-400">
            {{ t('features.pkgManager') }}
            <code class="text-sky-300">{{ telemetry.distro?.package_manager || 'unknown' }}</code>
            · systemd: {{ telemetry.distro?.has_systemd ? t('features.systemdOk') : t('features.systemdDev') }}
          </div>
        </div>

        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">{{ t('features.socketLabel') }}</span>
          <div class="flex items-center gap-2 text-sm font-medium">
            <span
              class="w-2 h-2 rounded-full"
              :class="telemetry.helperReachable ? 'bg-emerald-400' : 'bg-amber-400'"
            />
            <span :class="telemetry.helperReachable ? 'text-emerald-300' : 'text-amber-200'">
              {{ telemetry.helperReachable ? t('features.socketOnline') : t('features.socketOffline') }}
            </span>
          </div>
          <div class="text-zinc-400 font-mono truncate" :title="telemetry.helperSocket">
            {{ telemetry.helperSocket || '/run/mingyue/helper.sock' }}
          </div>
        </div>

        <div class="rounded-xl bg-black/30 border border-white/6 px-4 py-3 space-y-1">
          <span class="text-zinc-400">{{ t('features.lockFileLabel') }}</span>
          <div class="text-sm font-medium text-white">
            {{ t('features.unlockedCount', { enabled: enabledCount, total: telemetry.features.length }) }}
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
          <h3 class="text-base font-semibold text-white">{{ t('features.auditTitle') }}</h3>
          <p class="text-xs text-zinc-400 mt-0.5">
            {{ t('features.auditDesc') }}
          </p>
        </div>
        <span class="text-xs text-zinc-400">{{ t('features.auditRecent', { count: auditEntries.length }) }}</span>
      </div>

      <div v-if="auditEntries.length === 0" class="py-8 text-center text-sm text-zinc-500">
        {{ t('features.auditEmpty') }}
      </div>

      <div v-else class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="text-zinc-400 border-b border-white/10">
            <tr>
              <th class="py-2.5 pr-4 font-medium">{{ t('features.colTime') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('features.colActor') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('features.colSource') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('features.colAction') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('features.colStatus') }}</th>
              <th class="py-2.5 pl-3 font-medium">{{ t('features.colDetail') }}</th>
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
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'

const { t, locale } = useI18n()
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
    return new Date(iso).toLocaleString(locale.value, { hour12: false })
  } catch {
    return iso
  }
}

onMounted(() => {
  refreshAll()
})
</script>
