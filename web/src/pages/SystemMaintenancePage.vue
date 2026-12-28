<template>
  <div class="space-y-5">
    <!-- 1. 版本信息与更新检测 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 sm:p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex items-center gap-2.5">
              <h2 class="text-base font-semibold text-white">{{ t('maint.versionTitle') }}</h2>
              <span class="px-2.5 py-0.5 rounded-full text-xs font-mono font-medium bg-sky-500/15 text-sky-300 border border-sky-400/25">
                v{{ versionInfo.current_version.replace(/^v/i, '') }}
              </span>
            </div>
            <p class="text-xs text-zinc-400">{{ t('maint.versionSub') }}</p>
          </div>

          <MyButton
            :disabled="checkingUpdate"
            variant="primary" size="sm" class="shrink-0"
            @click="checkUpdate"
          >
            <RefreshCw class="w-3.5 h-3.5" :class="checkingUpdate ? 'animate-spin' : ''" />
            <span>{{ checkingUpdate ? t('maint.checking') : t('maint.checkUpdateBtn') }}</span>
          </MyButton>
        </div>
      </template>

      <!-- 检测结果 -->
      <div
        v-if="updateResult"
        class="rounded-xl p-4 border space-y-2.5 text-xs"
        :class="
          updateResult.check_error
            ? 'bg-amber-500/10 border-amber-400/25 text-amber-200'
            : updateResult.has_update
              ? 'bg-sky-500/12 border-sky-400/30 text-sky-100'
              : 'bg-emerald-500/10 border-emerald-400/25 text-emerald-200'
        "
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="font-medium">
            <template v-if="updateResult.check_error">
              {{ updateResult.check_error }}
            </template>
            <template v-else-if="updateResult.has_update">
              {{ t('maint.updateAvailable', { version: updateResult.latest_version ?? '' }) }}
            </template>
            <template v-else>
              {{ t('maint.upToDate') }}
            </template>
          </div>
          <a
            v-if="updateResult.release_url"
            :href="updateResult.release_url"
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1 underline hover:opacity-80"
          >
            <span>{{ t('maint.viewRelease') }}</span>
            <ExternalLink class="w-3 h-3" />
          </a>
        </div>

        <div v-if="updateResult.has_update" class="space-y-1.5 pt-1">
          <div class="text-[11px] text-zinc-300">{{ t('maint.upgradeCmdLabel') }}</div>
          <div class="keep-light-text flex items-center gap-2 rounded-lg app-code-surface border border-white/10 px-3 py-2 font-mono text-[11px] text-zinc-200">
            <span class="truncate flex-1 select-all">{{ upgradeCommand }}</span>
            <MyButton variant="ghost" size="xs" class="shrink-0" @click="copyCmd">
              <Copy class="w-3 h-3" />
              <span>{{ t('common.copy') }}</span>
            </MyButton>
          </div>
        </div>
      </div>
    </MyCard>

    <!-- 2. 数据备份与恢复 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 sm:p-6 gap-4">
      <template #header>
        <div class="space-y-1">
          <h3 class="text-base font-semibold text-white">{{ t('maint.backupTitle') }}</h3>
          <p class="text-xs text-zinc-400 leading-relaxed">{{ t('maint.backupSub') }}</p>
        </div>
      </template>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <!-- 导出备份 -->
        <MyPanel sub class="rounded-xl p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="text-sm font-medium text-white">{{ t('maint.exportTitle') }}</div>
            <p class="text-xs text-zinc-400">{{ t('maint.exportDesc') }}</p>
          </div>
          <MyButton variant="soft" size="sm" class="self-start" @click="exportBackup">
            <Download class="w-3.5 h-3.5" />
            <span>{{ t('maint.exportBtn') }}</span>
          </MyButton>
        </MyPanel>

        <!-- 恢复备份 -->
        <MyPanel sub class="rounded-xl p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="text-sm font-medium text-white">{{ t('maint.restoreTitle') }}</div>
            <p class="text-xs text-zinc-400">{{ t('maint.restoreDesc') }}</p>
          </div>
          <div class="flex items-center gap-2">
            <input
              ref="fileInputRef"
              type="file"
              accept="application/json,.json"
              class="hidden"
              @change="handleRestoreFile"
            />
            <MyButton
              :disabled="restoring"
              variant="secondary" size="sm"
              @click="triggerRestore"
            >
              <Upload class="w-3.5 h-3.5" />
              <span>{{ restoring ? t('common.saving') : t('maint.restoreBtn') }}</span>
            </MyButton>
          </div>
        </MyPanel>
      </div>
    </MyCard>
  </div>
</template>

<script setup lang="ts">
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyCard, MyPanel } from '@mingyue-ui/vue'
import { onMounted, reactive, ref } from 'vue'
import { Copy, Download, ExternalLink, RefreshCw, Upload } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()
const portal = usePortalStore()
const toast = useToastStore()

const versionInfo = reactive({
  current_version: '3.0.0-dev',
  repo_url: 'https://github.com/KOPElan/mingyue',
  releases_url: 'https://github.com/KOPElan/mingyue/releases',
})

const checkingUpdate = ref(false)
const updateResult = ref<{
  current_version: string
  latest_version?: string
  has_update: boolean
  release_url?: string
  published_at?: string
  notes?: string
  check_error?: string
} | null>(null)

const upgradeCommand = 'curl -fsSL https://github.com/KOPElan/mingyue/releases/latest/download/mingyue-linux-amd64 -o /tmp/mingyue && chmod +x /tmp/mingyue && sudo /tmp/mingyue install'

const fileInputRef = ref<HTMLInputElement | null>(null)
const restoring = ref(false)

async function loadVersion() {
  const { data } = await apiClient.GET('/api/v1/system/version')
  if (data) {
    versionInfo.current_version = data.current_version
    versionInfo.repo_url = data.repo_url
    versionInfo.releases_url = data.releases_url
  }
}

async function checkUpdate() {
  checkingUpdate.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/system/update/check')
    if (data) {
      updateResult.value = data
    }
  } finally {
    checkingUpdate.value = false
  }
}

async function copyCmd() {
  const ok = await copyToClipboard(upgradeCommand)
  if (ok) toast.success(t('common.copied'))
  else toast.error(t('common.copy'))
}

function exportBackup() {
  window.location.href = '/api/v1/system/backup/export'
}

function triggerRestore() {
  fileInputRef.value?.click()
}

async function handleRestoreFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  if (!(await confirmAction(t('maint.confirmRestore')))) return

  restoring.value = true
  try {
    const text = await file.text()
    const parsed = JSON.parse(text)
    const { data, error } = await apiClient.POST('/api/v1/system/backup/restore', {
      body: parsed,
    })
    if (error || !data) {
      toast.error(t('maint.restoreFailed'))
      return
    }
    await portal.fetchHome()
    toast.success(
      t('maint.restoreSuccess', {
        settings: data.restored_settings,
        apps: data.restored_apps,
      }),
    )
  } catch (err) {
    toast.error(err instanceof Error ? err.message : t('maint.restoreFailed'))
  } finally {
    restoring.value = false
  }
}

onMounted(() => {
  void loadVersion()
})
</script>
