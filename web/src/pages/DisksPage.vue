<template>
  <div class="space-y-4">
    <AppLoadingState v-if="!initialized" />

    <template v-else>
    <!-- 顶部悬浮液态水晶状态与操作栏 -->
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="glass-capsule h-[38px] px-3.5 inline-flex flex-wrap items-center gap-2.5 text-xs">
        <span class="inline-flex items-center gap-1.5 text-emerald-400 font-medium">
          <HardDrive class="w-3.5 h-3.5" />
          <span>{{ t('disks.devicesCount', { count: devices.length }) }}</span>
        </span>
        <div class="h-3.5 w-px bg-[var(--canvas-border)] shrink-0" />
        <span class="text-zinc-200 font-medium">
          {{ t('disks.mountsCount', { count: mounts.length }) }}
        </span>
        <div class="h-3.5 w-px bg-[var(--canvas-border)] shrink-0" />
        <span
          class="inline-flex items-center gap-1.5 font-medium"
          :class="diskFeatureEnabled ? 'text-emerald-400' : 'text-amber-400'"
        >
          <span
            class="w-1.5 h-1.5 rounded-full"
            :class="diskFeatureEnabled ? 'bg-emerald-400 shadow-[0_0_6px_rgba(52,211,153,0.6)]' : 'bg-amber-400'"
          />
          <span>{{ diskFeatureEnabled ? t('disks.unlocked') : t('disks.readOnlyMode') }}</span>
        </span>
      </div>

      <button
        v-if="diskFeatureEnabled"
        type="button"
        class="btn-primary h-[38px] px-4 shrink-0"
        @click="openMountModal()"
      >
        <Plus class="w-3.5 h-3.5" />
        <span>{{ t('disks.newMount') }}</span>
      </button>
    </div>

    <!-- 若 disk 特权未解锁，保留只读查看的同时提示如何解锁挂载/SMART/休眠 -->
    <section v-if="!diskFeatureEnabled && diskFeature" class="max-w-3xl">
      <FeatureGateCard :feature="diskFeature" @probed="loadDisks" />
    </section>

    <!-- 物理磁盘与分区树 -->
    <section class="app-panel rounded-2xl p-5 space-y-4">
      <div class="flex items-center justify-between">
        <div>
          <h3 class="text-base font-semibold text-white">{{ t('disks.topologyTitle') }}</h3>
          <p class="text-xs text-zinc-400 mt-0.5">
            {{ t('disks.topologySub') }}
          </p>
        </div>
        <span class="text-xs text-zinc-400">{{ t('disks.topDevices', { count: devices.length }) }}</span>
      </div>

      <div v-if="devices.length === 0" class="py-10 text-center text-sm text-zinc-500">
        {{ t('disks.emptyDevices') }}
      </div>

      <div v-else class="space-y-3">
        <div
          v-for="dev in devices"
          :key="dev.path"
          class="app-subpanel rounded-2xl p-4 space-y-3"
        >
          <!-- 整盘信息头 -->
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-3 min-w-0">
              <div
                class="w-10 h-10 rounded-xl bg-emerald-500/15 border border-emerald-400/25 flex items-center justify-center shrink-0"
              >
                <HardDrive class="w-5 h-5 text-emerald-300" />
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-semibold text-white font-mono">{{ dev.path }}</span>
                  <span class="text-[11px] px-2 py-0.5 rounded bg-white/8 text-zinc-300">
                    {{ formatBytes(dev.size_bytes) }}
                  </span>
                  <span
                    v-if="dev.removable"
                    class="text-[10px] px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-300"
                  >
                    可移动设备
                  </span>
                </div>
                <div class="text-xs text-zinc-400 truncate mt-0.5">
                  {{ dev.model || '标准块设备' }}
                  <span v-if="dev.serial" class="text-zinc-500"> · SN: {{ dev.serial }}</span>
                </div>
              </div>
            </div>

            <div class="flex items-center gap-2">
              <button
                v-if="diskFeatureEnabled && dev.type === 'disk'"
                type="button"
                class="btn-secondary btn-sm"
                @click="openSmartModal(dev.path)"
              >
                <Activity class="w-3.5 h-3.5 text-sky-400" />
                <span>{{ t('disks.smartBtn') }}</span>
              </button>
              <button
                v-if="diskFeatureEnabled && dev.type === 'disk'"
                type="button"
                class="btn-secondary btn-sm"
                @click="openPowerModal(dev.path)"
              >
                <Moon class="w-3.5 h-3.5 text-amber-400" />
                <span>{{ t('disks.powerBtn') }}</span>
              </button>
              <button
                v-if="diskFeatureEnabled && !dev.mount_point && (dev.children ?? []).length === 0"
                type="button"
                class="btn-soft btn-sm"
                @click="openMountModal(dev.path, dev.fs_type)"
              >
                {{ t('disks.mount') }}
              </button>
            </div>
          </div>

          <!-- 子分区表格 -->
          <div v-if="(dev.children ?? []).length > 0" class="overflow-x-auto pt-1">
            <table class="w-full text-left text-xs">
              <thead class="text-zinc-500 border-b border-[var(--canvas-border)]">
                <tr>
                  <th class="py-2 pr-3 font-medium">{{ t('disks.colPartition') }}</th>
                  <th class="py-2 px-3 font-medium">{{ t('disks.colFs') }}</th>
                  <th class="py-2 px-3 font-medium">{{ t('disks.colUsage') }}</th>
                  <th class="py-2 px-3 font-medium">{{ t('disks.colMountPoint') }}</th>
                  <th class="py-2 pl-3 font-medium text-right">{{ t('files.colActions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[var(--canvas-border)] text-zinc-200">
                <tr v-for="part in dev.children ?? []" :key="part.path" class="hover:bg-[var(--canvas-row-hover)]">
                  <td class="py-2.5 pr-3 font-mono text-zinc-100">
                    {{ part.path }}
                    <span v-if="part.label" class="text-[10px] text-zinc-400 ml-1">({{ part.label }})</span>
                  </td>
                  <td class="py-2.5 px-3 font-mono text-zinc-400">{{ part.fs_type || '-' }}</td>
                  <td class="py-2.5 px-3">
                    <div class="flex items-center gap-2">
                      <span>{{ formatBytes(part.size_bytes) }}</span>
                      <template v-if="part.mount_point">
                        <div class="w-16 h-1.5 rounded-full bg-white/10 overflow-hidden">
                          <div
                            class="h-full bg-emerald-400"
                            :style="{ width: `${Math.min(100, part.used_percent)}%` }"
                          />
                        </div>
                        <span class="text-zinc-400">{{ part.used_percent }}%</span>
                      </template>
                    </div>
                  </td>
                  <td class="py-2.5 px-3 font-mono text-sky-300">{{ part.mount_point || t('disks.unmounted') }}</td>
                  <td class="py-2.5 pl-3 text-right">
                    <button
                      v-if="diskFeatureEnabled && !part.mount_point && part.fs_type"
                      type="button"
                      class="btn-soft btn-sm"
                      @click="openMountModal(part.path, part.fs_type)"
                    >
                      {{ t('disks.mount') }}
                    </button>
                    <button
                      v-else-if="diskFeatureEnabled && part.mount_point && isRemovableMount(part.mount_point)"
                      type="button"
                      class="btn-danger btn-sm"
                      @click="handleUmount(part.mount_point, true)"
                    >
                      {{ t('disks.unmount') }}
                    </button>
                    <span v-else class="text-zinc-500 text-[11px]">{{ t('disks.sysPart') }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </section>

    <!-- 当前活跃挂载点（含本地/CIFS/NFS） -->
    <section class="app-panel rounded-2xl p-5 space-y-4">
      <div class="flex items-center justify-between">
        <h3 class="text-base font-semibold text-white">{{ t('disks.activeMountsTitle') }}</h3>
        <span class="text-xs text-zinc-400">{{ t('disks.mountsBadge', { count: mounts.length }) }}</span>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left text-xs">
          <thead class="text-zinc-400 border-b border-[var(--canvas-border)]">
            <tr>
              <th class="py-2.5 pr-3 font-medium">{{ t('disks.colType') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('disks.colSource') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('disks.colMountPoint') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('disks.colSpace') }}</th>
              <th class="py-2.5 px-3 font-medium">{{ t('disks.colPersist') }}</th>
              <th class="py-2.5 pl-3 font-medium text-right">{{ t('files.colActions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-[var(--canvas-border)] text-zinc-200">
            <tr v-for="m in mounts" :key="m.mount_point" class="hover:bg-[var(--canvas-row-hover)]">
              <td class="py-2.5 pr-3">
                <span
                  class="px-2 py-0.5 rounded-full text-[10px] font-medium uppercase"
                  :class="{
                    'bg-emerald-500/15 text-emerald-300': m.kind === 'local',
                    'bg-sky-500/15 text-sky-300': m.kind === 'cifs',
                    'bg-violet-500/15 text-violet-300': m.kind === 'nfs',
                  }"
                >
                  {{ m.kind }} ({{ m.fs_type }})
                </span>
              </td>
              <td class="py-2.5 px-3 font-mono text-zinc-300 max-w-xs truncate">{{ m.source }}</td>
              <td class="py-2.5 px-3 font-mono text-sky-300">{{ m.mount_point }}</td>
              <td class="py-2.5 px-3 text-zinc-300 whitespace-nowrap">
                {{ formatBytes(m.used_bytes) }} / {{ formatBytes(m.total_bytes) }} ({{ m.used_percent }}%)
              </td>
              <td class="py-2.5 px-3">
                <span :class="m.persistent ? 'text-emerald-400' : 'text-zinc-500'">
                  {{ m.persistent ? t('disks.persisted') : t('disks.tempMount') }}
                </span>
              </td>
              <td class="py-2.5 pl-3 text-right">
                <button
                  v-if="diskFeatureEnabled && isRemovableMount(m.mount_point)"
                  type="button"
                  class="btn-danger btn-sm"
                  @click="handleUmount(m.mount_point, m.persistent)"
                >
                  {{ t('disks.unmount') }}
                </button>
                <span v-else class="text-zinc-500 text-[11px]">{{ t('disks.protected') }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>
    </template>

    <!-- 弹窗 1：新建挂载向导 -->
    <Teleport to="body">
      <div
        v-if="mountModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="mountModalOpen = false"
      >
        <form
          class="fluent-popover w-full max-w-lg max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4"
          @submit.prevent="submitMount"
        >
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">{{ t('disks.mountModalTitle') }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="mountModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="ui-segmented w-full grid grid-cols-3">
            <button
              v-for="k in (['local', 'cifs', 'nfs'] as const)"
              :key="k"
              type="button"
              class="ui-tab"
              :class="mountForm.kind === k ? 'ui-tab-active' : ''"
              @click="mountForm.kind = k"
            >
              {{ k === 'local' ? t('disks.kindLocal') : k === 'cifs' ? t('disks.kindCifs') : t('disks.kindNfs') }}
            </button>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">
              {{ mountForm.kind === 'local' ? '块设备或 UUID *' : mountForm.kind === 'cifs' ? 'SMB 共享地址 *' : 'NFS 导出地址 *' }}
            </label>
            <input
              v-model="mountForm.source"
              required
              :placeholder="
                mountForm.kind === 'local'
                  ? '/dev/sdb1 或 UUID=...'
                  : mountForm.kind === 'cifs'
                    ? '//192.168.100.10/media'
                    : '192.168.100.10:/srv/media'
              "
              class="ui-input font-mono"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">挂载目标目录 *</label>
              <PathInput
                v-model="mountForm.mount_point"
                required
                placeholder="/mnt/data"
              />
            </div>
            <div v-if="mountForm.kind === 'local'">
              <label class="block text-xs text-zinc-400 mb-1">文件系统 (留空 auto)</label>
              <input
                v-model="mountForm.fs_type"
                placeholder="ext4 / xfs / btrfs / ntfs3"
                class="ui-input font-mono"
              />
            </div>
          </div>

          <div v-if="mountForm.kind === 'cifs'" class="grid grid-cols-2 gap-3">
            <div>
              <label class="block text-xs text-zinc-400 mb-1">SMB 用户名 (留空访客)</label>
              <input
                v-model="mountForm.username"
                class="ui-input"
              />
            </div>
            <div>
              <label class="block text-xs text-zinc-400 mb-1">SMB 密码 (安全写入 0600 文件)</label>
              <input
                v-model="mountForm.password"
                type="password"
                class="ui-input"
              />
            </div>
          </div>

          <div class="space-y-2 pt-1 text-xs text-zinc-300">
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.persistent" type="checkbox" class="ui-checkbox" />
              <span>开机自动挂载（安全写入 <code>/etc/fstab</code> MingYue 隔离托管块）</span>
            </label>
            <label v-if="currentOSUser" class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.alignOwner" type="checkbox" class="ui-checkbox" />
              <span>自动授权目录给当前账号 <code class="text-sky-300">{{ currentOSUser }}</code>（文件管理器可直接写入）</span>
            </label>
            <label class="flex items-center gap-2 cursor-pointer">
              <input v-model="mountForm.read_only" type="checkbox" class="ui-checkbox" />
              <span>以只读模式 (ro) 挂载</span>
            </label>
          </div>

          <div class="flex justify-end gap-2 pt-3 border-t border-[var(--canvas-border)]">
            <button type="button" class="btn-ghost" @click="mountModalOpen = false">
              {{ t('common.cancel') }}
            </button>
            <button
              type="submit"
              :disabled="submittingMount"
              class="btn-primary px-5"
            >
              {{ submittingMount ? t('disks.mounting') : t('disks.confirmMount') }}
            </button>
          </div>
        </form>
      </div>
    </Teleport>

    <!-- 弹窗 2：SMART 健康详情 -->
    <Teleport to="body">
      <div
        v-if="smartModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="smartModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-2xl max-h-[85vh] rounded-2xl flex flex-col overflow-hidden">
          <div class="flex items-center justify-between px-5 py-3.5 border-b border-[var(--canvas-border)]">
            <h3 class="text-sm font-semibold text-white">SMART 健康检测 · {{ smartDevice }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="smartModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="flex-1 overflow-auto p-5 space-y-4">
            <div v-if="smartLoading" class="py-10 text-center text-sm text-zinc-400">正在读取磁盘 SMART 传感器数据...</div>
            <div v-else-if="smartError" class="rounded-xl bg-amber-500/15 border border-amber-400/30 p-4 text-xs text-amber-200">
              {{ smartError }}
            </div>
            <template v-else-if="smartData">
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                <div class="app-subpanel rounded-xl p-3">
                  <div class="text-zinc-400">总体健康</div>
                  <div class="text-base font-semibold mt-1" :class="smartData.health_ok ? 'text-emerald-400' : 'text-rose-400'">
                    {{ smartData.health_ok ? '✔ 健康' : '⚠ 异常警告' }}
                  </div>
                </div>
                <div class="app-subpanel rounded-xl p-3">
                  <div class="text-zinc-400">当前温度</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.temperature_c || '-' }} ℃</div>
                </div>
                <div class="app-subpanel rounded-xl p-3">
                  <div class="text-zinc-400">累计通电</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.power_on_hours }} 小时</div>
                </div>
                <div class="app-subpanel rounded-xl p-3">
                  <div class="text-zinc-400">通电次数</div>
                  <div class="text-base font-semibold text-white mt-1">{{ smartData.power_cycles }} 次</div>
                </div>
              </div>

              <div v-if="(smartData.attributes ?? []).length > 0" class="overflow-x-auto">
                <table class="w-full text-left text-xs">
                  <thead class="text-zinc-400 border-b border-white/10">
                    <tr>
                      <th class="py-2 pr-3">ID</th>
                      <th class="py-2 px-3">指标名称</th>
                      <th class="py-2 px-3">当前值</th>
                      <th class="py-2 pl-3">原始值 (Raw)</th>
                    </tr>
                  </thead>
                  <tbody class="divide-y divide-white/6 text-zinc-200 font-mono">
                    <tr v-for="attr in smartData.attributes ?? []" :key="attr.id + attr.name">
                      <td class="py-2 pr-3 text-zinc-400">{{ attr.id }}</td>
                      <td class="py-2 px-3">{{ attr.name }}</td>
                      <td class="py-2 px-3">{{ attr.value }}</td>
                      <td class="py-2 pl-3 text-sky-300">{{ attr.raw }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </template>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 弹窗 3：磁盘电源休眠 -->
    <Teleport to="body">
      <div
        v-if="powerModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="powerModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-sm rounded-2xl p-6 space-y-4">
          <div class="flex items-center justify-between">
            <h3 class="text-base font-semibold text-white">磁盘电源管理 · {{ powerDevice }}</h3>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="powerModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="app-subpanel rounded-xl p-4 text-center space-y-1">
            <div class="text-xs text-zinc-400">当前硬盘电源状态</div>
            <div class="text-lg font-semibold text-sky-300 font-mono">{{ powerMode || '读取中...' }}</div>
          </div>

          <div class="grid grid-cols-2 gap-2.5">
            <button
              type="button"
              class="btn-soft"
              @click="triggerPowerAction('standby')"
            >
              {{ t('disks.standby') }}
            </button>
            <button
              type="button"
              class="btn-secondary"
              @click="triggerPowerAction('sleep')"
            >
              {{ t('disks.sleep') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Activity, HardDrive, Moon, Plus, X } from 'lucide-vue-next'
import PathInput from '@/components/PathInput.vue'
import { useAppHeader } from '@/composables/useAppHeader'
import {
  apiClient,
  extractApiError,
  type BlockDevice,
  type MountInfo,
  type SmartInfo,
} from '@/api/client'
import AppLoadingState from '@/components/AppLoadingState.vue'
import FeatureGateCard from '@/components/FeatureGateCard.vue'
import { useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import { formatBytes } from '@/utils/format'

const { t } = useI18n()
const telemetry = useTelemetryStore()
const toast = useToastStore()

const initialized = ref(false)
const loading = ref(false)
const diskFeatureEnabled = ref(false)
const currentOSUser = ref('')
const devices = ref<BlockDevice[]>([])
const mounts = ref<MountInfo[]>([])

const diskFeature = computed(() => telemetry.features.find((f) => f.id === 'disk') ?? null)

// Mount modal
const mountModalOpen = ref(false)
const submittingMount = ref(false)
const mountForm = reactive({
  kind: 'local' as 'local' | 'cifs' | 'nfs',
  source: '',
  mount_point: '/mnt/data',
  fs_type: '',
  username: '',
  password: '',
  persistent: true,
  read_only: false,
  alignOwner: true,
})

// SMART modal
const smartModalOpen = ref(false)
const smartDevice = ref('')
const smartLoading = ref(false)
const smartError = ref('')
const smartData = ref<SmartInfo | null>(null)

// Power modal
const powerModalOpen = ref(false)
const powerDevice = ref('')
const powerMode = ref('')

function isRemovableMount(mp: string): boolean {
  return mp.startsWith('/mnt/') || mp.startsWith('/media/') || mp.startsWith('/srv/')
}

async function loadDisks() {
  loading.value = true
  try {
    await telemetry.fetchFeatures()
    const { data, error } = await apiClient.GET('/api/v1/storage/disks')
    if (error || !data) {
      toast.error(extractApiError(error, '读取磁盘列表失败'))
      return
    }
    diskFeatureEnabled.value = data.disk_feature_enabled
    currentOSUser.value = data.current_os_user
    devices.value = data.devices ?? []
    mounts.value = data.mounts ?? []
  } finally {
    initialized.value = true
    loading.value = false
  }
}

function openMountModal(source = '', fsType = '') {
  mountForm.kind = 'local'
  mountForm.source = source
  mountForm.fs_type = fsType
  mountForm.mount_point = source ? `/mnt/${source.split('/').pop()}` : '/mnt/data'
  mountForm.username = ''
  mountForm.password = ''
  mountForm.persistent = true
  mountForm.read_only = false
  mountForm.alignOwner = true
  mountModalOpen.value = true
}

async function submitMount() {
  submittingMount.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/storage/mounts', {
      body: {
        kind: mountForm.kind,
        source: mountForm.source.trim(),
        mount_point: mountForm.mount_point.trim(),
        fs_type: mountForm.fs_type.trim() || undefined,
        username: mountForm.username.trim() || undefined,
        password: mountForm.password || undefined,
        persistent: mountForm.persistent,
        read_only: mountForm.read_only,
        chown_user: mountForm.alignOwner ? currentOSUser.value : undefined,
      },
    })
    mountForm.password = ''
    if (error) {
      toast.error(extractApiError(error, '挂载失败'))
      return
    }
    toast.success(`已成功挂载至 ${mountForm.mount_point}`)
    mountModalOpen.value = false
    await loadDisks()
  } finally {
    submittingMount.value = false
  }
}

async function handleUmount(mp: string, removeFstab: boolean) {
  if (!window.confirm(`确认安全卸载 ${mp}${removeFstab ? ' 并从 fstab 托管块中移除' : ''} 吗？`)) return
  const { error } = await apiClient.POST('/api/v1/storage/umount', {
    body: { mount_point: mp, remove_fstab: removeFstab },
  })
  if (error) {
    toast.error(extractApiError(error, '卸载失败'))
    return
  }
  toast.success(`已安全卸载 ${mp}`)
  await loadDisks()
}

async function openSmartModal(device: string) {
  smartDevice.value = device
  smartModalOpen.value = true
  smartLoading.value = true
  smartError.value = ''
  smartData.value = null
  try {
    const { data, error } = await apiClient.GET('/api/v1/storage/smart', {
      params: { query: { device } },
    })
    if (error || !data) {
      smartError.value = extractApiError(error, '无法读取 SMART 数据')
      return
    }
    smartData.value = data
  } finally {
    smartLoading.value = false
  }
}

async function openPowerModal(device: string) {
  powerDevice.value = device
  powerMode.value = ''
  powerModalOpen.value = true
  const { data, error } = await apiClient.GET('/api/v1/storage/power', {
    params: { query: { device } },
  })
  if (error || !data) {
    powerMode.value = extractApiError(error, '查询失败')
    return
  }
  powerMode.value = data.power_mode
}

async function triggerPowerAction(action: 'standby' | 'sleep') {
  const { error } = await apiClient.POST('/api/v1/storage/power', {
    body: { device: powerDevice.value, action },
  })
  if (error) {
    toast.error(extractApiError(error, '发送休眠指令失败'))
    return
  }
  toast.success(`已向 ${powerDevice.value} 下发 ${action} 指令`)
  await openPowerModal(powerDevice.value)
}

// SSE 实时感知终端 sudo mingyue feature enable disk 自动解锁页面
watch(
  () => telemetry.featuresTick,
  () => {
    loadDisks()
  },
)

useAppHeader({ refresh: { handler: () => loadDisks(), loading } })

onMounted(() => {
  loadDisks()
})
</script>
