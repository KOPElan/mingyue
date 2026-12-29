<template>
  <div class="space-y-6">
    <!-- 架构与宿主机环境横幅 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1">
            <h2 class="text-xl font-semibold text-white flex items-center gap-2">
              <ShieldCheck class="w-5 h-5 my-accent-text" />
              <span>{{ t('features.title') }}</span>
            </h2>
            <p class="text-xs text-zinc-400 leading-relaxed max-w-3xl">
              {{ t('features.subtitle') }}
            </p>
          </div>

          <MyButton
            variant="secondary"
            @click="refreshAll"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
            <span>{{ t('features.refreshBtn') }}</span>
          </MyButton>
        </div>
      </template>

      <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
        <MyPanel sub class="rounded-xl px-4 py-3 space-y-1">
          <span class="text-zinc-400">{{ t('features.distroLabel') }}</span>
          <div class="text-sm font-medium text-white truncate">
            {{ telemetry.distro?.pretty_name || t('features.detecting') }}
          </div>
          <div class="text-zinc-400">
            {{ t('features.pkgManager') }}
            <code class="text-sky-300">{{ telemetry.distro?.package_manager || 'unknown' }}</code>
            · systemd: {{ telemetry.distro?.has_systemd ? t('features.systemdOk') : t('features.systemdDev') }}
          </div>
        </MyPanel>

        <MyPanel sub class="rounded-xl px-4 py-3 space-y-1">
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
        </MyPanel>

        <MyPanel sub class="rounded-xl px-4 py-3 space-y-1">
          <span class="text-zinc-400">{{ t('features.lockFileLabel') }}</span>
          <div class="text-sm font-medium text-white">
            {{ t('features.unlockedCount', { enabled: enabledCount, total: telemetry.features.length }) }}
          </div>
          <div class="text-zinc-400 font-mono truncate" :title="telemetry.featuresFile">
            {{ telemetry.featuresFile || '/etc/mingyue/features.json' }}
          </div>
        </MyPanel>
      </div>
    </MyCard>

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
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-6 gap-4">
      <template #header>
        <div class="flex items-center justify-between">
          <div>
            <h3 class="text-base font-semibold text-white">{{ t('features.auditTitle') }}</h3>
            <p class="text-xs text-zinc-400 mt-0.5">
              {{ t('features.auditDesc') }}
            </p>
          </div>
          <span class="text-xs text-zinc-400">{{ t('features.auditRecent', { count: auditEntries.length }) }}</span>
        </div>
      </template>

      <MyDataTable
        responsive
        :label="t('features.auditTitle')"
        :columns="auditColumns"
        :rows="auditEntries"
        :loading="loading && !auditEntries.length"
        :empty-title="t('features.auditEmpty')"
        class="text-xs"
      >
        <template #cell-timestamp="{ value }">
          <span class="font-mono text-zinc-400 whitespace-nowrap">{{ formatTime(value) }}</span>
        </template>
        <template #cell-source="{ value }">
          <code class="px-2 py-0.5 rounded bg-white/8 text-zinc-300">{{ value }}</code>
        </template>
        <template #cell-action="{ row }">
          <span class="font-mono text-sky-300">{{ row.feature ? `[${row.feature}] ` : '' }}{{ row.action }}</span>
        </template>
        <template #cell-status="{ value }">
          <MyBadge :tone="auditTone(value)">{{ value }}</MyBadge>
        </template>
        <template #cell-detail="{ row }">
          <div class="text-zinc-400 max-w-xs truncate">{{ row.detail || row.target || '-' }}</div>
        </template>
      </MyDataTable>
    </MyCard>
  </div>
</template>

<script setup lang="ts">
import { onAppLaunch } from '@/composables/useAppLaunch'
import { MyBadge, MyButton, MyCard, MyDataTable, MyPanel } from '@mingyue-ui/vue'
import { computed, ref } from 'vue'
import { RefreshCw, ShieldCheck } from 'lucide-vue-next'
import { apiClient, type AuditEntry } from '@/api/client'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'

const { t, locale } = useI18n()
const telemetry = useTelemetryStore()
const auditEntries = ref<AuditEntry[]>([])
const loading = ref(false)

const auditColumns = computed(() => [
  { key: 'timestamp', label: t('features.colTime') },
  { key: 'actor', label: t('features.colActor') },
  { key: 'source', label: t('features.colSource') },
  { key: 'action', label: t('features.colAction') },
  { key: 'status', label: t('features.colStatus') },
  { key: 'detail', label: t('features.colDetail') },
])

function auditTone(status: string) {
  switch (status) {
    case 'success': return 'success'
    case 'denied': return 'warning'
    case 'error': return 'danger'
    default: return 'neutral'
  }
}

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

onAppLaunch(refreshAll)
</script>
