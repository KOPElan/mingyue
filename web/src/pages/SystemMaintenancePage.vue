<template>
  <div class="space-y-5 min-w-0">
    <!-- 1. 版本信息与更新检测 -->
    <MyCard body-class="gap-[inherit]" class="rounded-2xl p-5 sm:p-6 gap-4">
      <template #header>
        <div class="flex flex-wrap items-start justify-between gap-4">
          <div class="space-y-1">
            <div class="flex flex-wrap items-center gap-2.5">
              <h2 class="text-base font-semibold text-white">{{ t('maint.versionTitle') }}</h2>
              <span class="max-w-full wrap-anywhere px-2.5 py-0.5 rounded-full text-xs font-mono font-medium bg-sky-500/15 text-info border border-sky-400/25">
                {{ versionLabel }}
              </span>
            </div>
            <p class="text-xs text-muted">{{ t('maint.versionSub') }}</p>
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
        role="status"
        class="min-w-0 rounded-xl p-4 border space-y-2.5 text-xs"
        :class="
          updateResult.check_error || updateResult.check_status === 'unavailable'
            ? 'bg-amber-500/10 border-amber-400/25 text-warning'
            : updateResult.has_update
              ? 'bg-sky-500/12 border-sky-400/30 text-info'
              : 'bg-emerald-500/10 border-emerald-400/25 text-success'
        "
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="font-medium wrap-anywhere">
            {{ updateMessage }}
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
          <div class="text-[11px] text-muted">{{ t('maint.upgradeCmdLabel') }}</div>
          <div class="keep-light-text flex items-center gap-2 rounded-lg app-code-surface border border-white/10 px-3 py-2 font-mono text-[11px] text-zinc-200">
            <span class="min-w-0 flex-1 wrap-anywhere select-all">{{ upgradeCommand }}</span>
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
          <p class="text-xs text-muted leading-relaxed">{{ t('maint.backupSub') }}</p>
          <p class="text-xs text-muted leading-relaxed">{{ t('maint.backupLocal') }}</p>
        </div>
      </template>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <!-- 导出备份 -->
        <MyPanel sub class="rounded-xl p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="text-sm font-medium text-white">{{ t('maint.exportTitle') }}</div>
            <p class="text-xs text-muted">{{ t('maint.exportDesc') }}</p>
          </div>
          <MyButton variant="soft" size="sm" class="self-start" :disabled="exporting || restoring" @click="exportBackup">
            <Download class="w-3.5 h-3.5" />
            <span>{{ exporting ? t('maint.exporting') : t('maint.exportBtn') }}</span>
          </MyButton>
        </MyPanel>

        <!-- 恢复备份 -->
        <MyPanel sub class="rounded-xl p-4 flex flex-col justify-between gap-3">
          <div class="space-y-1">
            <div class="text-sm font-medium text-white">{{ t('maint.restoreTitle') }}</div>
            <p class="text-xs text-muted">{{ t('maint.restoreDesc') }}</p>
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
              :disabled="restoring || exporting"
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
import { onAppLaunch } from '@/composables/useAppLaunch'
import { confirmAction } from '@/composables/useAppDialog'
import { MyButton, MyCard, MyPanel } from '@mingyue-ui/vue'
import { computed, reactive, ref } from 'vue'
import { Copy, Download, ExternalLink, RefreshCw, Upload } from 'lucide-vue-next'
import { apiClient, type Schemas } from '@/api/client'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t, locale } = useI18n()
const portal = usePortalStore()
const toast = useToastStore()

const versionInfo = reactive({
  current_version: '',
  releases_url: 'https://github.com/KOPElan/mingyue/releases',
})

const checkingUpdate = ref(false)
const versionLabel = computed(() => {
  const current = versionInfo.current_version.trim()
  return /^\d/.test(current) ? 'v' + current : current || '—'
})
const updateResult = ref<Schemas['UpdateCheckOutputBody'] | null>(null)
const updateMessage = computed(() => {
  const result = updateResult.value
  if (!result) return ''
  const version = result.latest_version ?? ''
  switch (result.check_status) {
    case 'development': return t('maint.development')
    case 'unknown': return t('maint.unknown')
    case 'no_release': return t('maint.noRelease')
    case 'invalid_release': return t('maint.invalidRelease')
    case 'available': return t('maint.updateAvailable', { version })
    case 'current': return t('maint.upToDate')
    case 'ahead': return t('maint.ahead', { version })
    default: return t('maint.checkFailed')
  }
})
const upgradeCommand = computed(() =>
  'curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --lang ' + locale.value,
)

const fileInputRef = ref<HTMLInputElement | null>(null)
const restoring = ref(false)
const exporting = ref(false)

async function loadVersion() {
  try {
    const { data } = await apiClient.GET('/api/v1/system/version')
    if (data) {
      versionInfo.current_version = data.current_version
      versionInfo.releases_url = data.releases_url
    }
  } catch {
    // The explicit check below can still recover the installed version.
  }
}

async function checkUpdate() {
  if (checkingUpdate.value) return
  checkingUpdate.value = true
  updateResult.value = null
  try {
    const { data, error } = await apiClient.GET('/api/v1/system/update/check')
    if (error || !data) throw new Error('update check failed')
    versionInfo.current_version = data.current_version
    updateResult.value = data
  } catch {
    updateResult.value = {
      current_version: versionInfo.current_version,
      has_update: false,
      check_status: 'unavailable',
      release_url: versionInfo.releases_url,
    }
  } finally {
    checkingUpdate.value = false
  }
}

async function copyCmd() {
  const ok = await copyToClipboard(upgradeCommand.value)
  if (ok) toast.success(t('common.copied'))
  else toast.error(t('common.copyFailedManual', { text: upgradeCommand.value }))
}

function parseSnapshot(text: string): Schemas['BackupSnapshot'] | null {
  try {
    const snapshot = JSON.parse(text)
    if (snapshot?.format_version !== 1 || typeof snapshot.exported_at !== 'string'
      || !snapshot.settings || typeof snapshot.settings !== 'object' || Array.isArray(snapshot.settings)
      || !(snapshot.portal_apps === null || Array.isArray(snapshot.portal_apps))
      || !(snapshot.file_bookmarks === null || Array.isArray(snapshot.file_bookmarks))) return null
    return snapshot
  } catch {
    return null
  }
}

async function exportBackup() {
  if (exporting.value || restoring.value) return
  exporting.value = true
  try {
    const response = await fetch('/api/v1/system/backup/export', { cache: 'no-store' })
    if (!response.ok) throw new Error('export failed')
    const text = await response.text()
    if (!parseSnapshot(text)) throw new Error('invalid snapshot')
    const file = new Blob([text], { type: 'application/json' })
    const url = URL.createObjectURL(file)
    try {
      const link = document.createElement('a')
      link.download = response.headers.get('Content-Disposition')?.match(/mingyue-backup-\d{8}-\d{6}\.json/)?.[0]
        ?? 'mingyue-backup.json'
      link.href = url
      link.click()
    } finally {
      setTimeout(() => URL.revokeObjectURL(url), 1000)
    }
  } catch {
    toast.error(t('maint.exportFailed'))
  } finally {
    exporting.value = false
  }
}

function triggerRestore() {
  fileInputRef.value?.click()
}

async function handleRestoreFile(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || restoring.value || exporting.value) return

  restoring.value = true
  try {
    const parsed = parseSnapshot(await file.text())
    if (!parsed) {
      toast.error(t('maint.invalidBackup'))
      return
    }
    if (!(await confirmAction(t('maint.confirmRestore')))) return
    const { data, error } = await apiClient.POST('/api/v1/system/backup/restore', {
      body: parsed,
    })
    if (error || !data) {
      toast.error(t('maint.restoreFailed'))
      return
    }
    try {
      await portal.fetchHome()
    } catch {
      toast.info(t('maint.reloadAfterRestore'))
      return
    }
    toast.success(
      t('maint.restoreSuccess', {
        settings: data.restored_settings,
        apps: data.restored_apps,
        bookmarks: data.restored_bookmarks,
      }),
    )
  } catch {
    toast.error(t('maint.restoreFailed'))
  } finally {
    restoring.value = false
  }
}

onAppLaunch(loadVersion)
</script>
