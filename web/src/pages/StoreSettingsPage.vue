<template>
  <div class="space-y-5">
    <!-- 顶部标题 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 flex flex-wrap items-center justify-between gap-3">
      <div class="space-y-1">
        <h1 class="text-lg font-semibold text-white">{{ t('storeSettings.title') }}</h1>
        <p class="text-xs text-zinc-400">{{ t('storeSettings.subtitle') }}</p>
      </div>
      <div class="flex items-center gap-2">
        <button type="button" class="btn-secondary btn-sm" @click="router.push('/apps/store')">
          <ShoppingBag class="w-3.5 h-3.5" />
          <span>{{ t('storeSettings.openStoreBtn') }}</span>
        </button>
        <button type="button" :disabled="syncing" class="btn-primary btn-sm" @click="syncAllSources">
          <RefreshCw class="w-3.5 h-3.5" :class="syncing ? 'animate-spin' : ''" />
          <span>{{ syncing ? t('store.syncing') : t('store.syncBtn') }}</span>
        </button>
      </div>
    </section>

    <!-- 商店源 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-sm font-semibold text-white">{{ t('storeSettings.remoteTitle') }}</h2>
          <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.remoteSub') }}</p>
        </div>
        <button type="button" class="btn-primary btn-sm shrink-0" @click="openAddSourceModal">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('store.addSourceBtn') }}</span>
        </button>
      </div>

      <div class="space-y-2.5">
        <div
          v-for="src in remoteSources"
          :key="src.id"
          class="rounded-xl bg-black/25 border border-white/8 p-3.5 flex flex-wrap items-center justify-between gap-3"
        >
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm font-medium text-white truncate">{{ src.name }}</span>
              <span v-if="src.built_in" class="px-1.5 py-0.5 rounded text-[10px] bg-white/10 text-zinc-300">
                {{ t('store.builtInTag') }}
              </span>
              <span
                class="px-1.5 py-0.5 rounded text-[10px] font-medium"
                :class="src.enabled ? 'bg-emerald-500/15 text-emerald-300' : 'bg-zinc-700/60 text-zinc-400'"
              >
                {{ src.enabled ? '已启用' : '已停用' }}
              </span>
              <span class="px-1.5 py-0.5 rounded text-[10px] bg-white/8 text-zinc-300 font-mono">
                {{ t('store.appCount', { count: src.app_count }) }}
              </span>
            </div>
            <div class="text-[11px] font-mono text-zinc-400 truncate">{{ src.repo_url }} ({{ src.branch }})</div>
            <div v-if="src.last_error" class="text-[11px] text-rose-300">{{ src.last_error }}</div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <label
              class="inline-flex items-center"
              :class="src.id === 'mingyue-official' ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'"
              :title="src.id === 'mingyue-official' ? '官方商店源不可停用' : ''"
            >
              <input
                type="checkbox"
                class="ui-switch"
                :checked="src.enabled"
                :disabled="src.id === 'mingyue-official'"
                @change="toggleSourceEnabled(src)"
              />
            </label>
            <button
              type="button"
              :disabled="src.syncing || !src.enabled"
              class="btn-secondary btn-xs"
              :title="t('store.syncBtn')"
              @click="syncSingleSource(src.id)"
            >
              <RefreshCw class="w-3 h-3" :class="src.syncing ? 'animate-spin' : ''" />
            </button>
            <button
              v-if="!src.built_in"
              type="button"
              class="btn-ghost btn-icon-sm hover:!text-rose-400"
              @click="deleteSource(src.id)"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 本地私有商店 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 class="text-sm font-semibold text-white">{{ t('storeSettings.localTitle') }}</h2>
          <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.localSub') }}</p>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <button type="button" class="btn-secondary btn-sm" @click="openImportModal">
            <FolderInput class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.importBtn') }}</span>
          </button>
          <button type="button" class="btn-primary btn-sm" @click="openCreateLocalModal">
            <FolderPlus class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.createLocalBtn') }}</span>
          </button>
        </div>
      </div>

      <div v-if="localSources.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-6 text-center text-xs text-zinc-400">
        {{ t('storeSettings.localEmpty') }}
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <div
          v-for="src in localSources"
          :key="src.id"
          class="rounded-xl bg-black/25 border border-white/8 p-4 flex items-start justify-between gap-3 hover:border-sky-400/40 transition-colors cursor-pointer"
          @click="router.push(`/system/store/${encodeURIComponent(src.id)}`)"
        >
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex flex-wrap items-center gap-2">
              <span class="text-sm font-semibold text-white truncate">{{ src.name }}</span>
              <span class="px-1.5 py-0.5 rounded text-[10px] font-mono uppercase bg-emerald-500/15 text-emerald-300">
                local
              </span>
              <span
                class="px-1.5 py-0.5 rounded text-[10px] font-medium"
                :class="src.enabled ? 'bg-emerald-500/15 text-emerald-300' : 'bg-zinc-700/60 text-zinc-400'"
              >
                {{ src.enabled ? '已启用' : '已停用' }}
              </span>
              <span class="px-1.5 py-0.5 rounded text-[10px] bg-white/8 text-zinc-300 font-mono">
                {{ t('store.appCount', { count: src.app_count }) }}
              </span>
            </div>
            <div v-if="src.local_path" class="text-[11px] font-mono text-zinc-400 truncate">{{ src.local_path }}</div>
            <div v-if="src.git_remote" class="text-[11px] font-mono text-sky-300/85 truncate">
              Git: {{ src.git_remote }} ({{ src.git_branch || 'main' }})
            </div>
          </div>

          <div class="flex items-center gap-1.5 shrink-0" @click.stop>
            <label
              class="inline-flex items-center"
              :class="src.id === 'mingyue-official' ? 'cursor-not-allowed opacity-60' : 'cursor-pointer'"
              :title="src.id === 'mingyue-official' ? '官方商店源不可停用' : ''"
            >
              <input
                type="checkbox"
                class="ui-switch"
                :checked="src.enabled"
                :disabled="src.id === 'mingyue-official'"
                @change="toggleSourceEnabled(src)"
              />
            </label>
            <button
              type="button"
              class="btn-ghost btn-icon-sm hover:!text-rose-400"
              :title="t('common.delete')"
              @click="requestDeleteLocalStore(src)"
            >
              <Trash2 class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- 添加商店源弹窗（固定 MingYue Store 格式，不可选适配器） -->
    <Teleport to="body">
      <div
        v-if="addSourceModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-lg rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('store.addSourceTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.addSourceSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="addSourceModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="space-y-3" @submit.prevent="addCustomSource">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.sourceNamePh') }} *</label>
              <input v-model="newSource.name" required placeholder="My MingYue Store" class="ui-input ui-input-sm" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.sourceUrlPh') }} *</label>
              <input
                v-model="newSource.repo_url"
                required
                placeholder="https://github.com/user/my-mingyue-store"
                class="ui-input ui-input-sm font-mono"
              />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitBranchLabel') }}</label>
              <input v-model="newSource.branch" placeholder="main" class="ui-input ui-input-sm font-mono" />
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="addSourceModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="addingSource" class="btn-primary btn-sm px-5">
                {{ t('store.addSourceBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 新建本地私有商店弹窗 -->
    <Teleport to="body">
      <div
        v-if="createLocalModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-lg rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('storeSettings.createLocalTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.createLocalSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="createLocalModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <form class="space-y-3" @submit.prevent="createLocalStore">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.localNamePh') }} *</label>
                <input v-model="newLocalStore.name" required placeholder="My Lab Store" class="ui-input ui-input-sm" />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.localIdPh') }}</label>
                <input v-model="newLocalStore.id" placeholder="my-lab" class="ui-input ui-input-sm font-mono" />
              </div>
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.localPathLabel') }}</label>
              <PathInput
                v-model="newLocalStore.local_path"
                :placeholder="t('storeSettings.localPathPh')"
                input-class="ui-input-sm"
              />
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <div class="sm:col-span-2">
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitRemoteLabel') }}</label>
                <input
                  v-model="newLocalStore.git_remote"
                  placeholder="git@github.com:user/my-store.git"
                  class="ui-input ui-input-sm font-mono"
                />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitBranchLabel') }}</label>
                <input v-model="newLocalStore.git_branch" placeholder="main" class="ui-input ui-input-sm font-mono" />
              </div>
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="createLocalModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="creatingLocal" class="btn-primary btn-sm px-5">
                {{ t('storeSettings.createLocalBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 导入已有商店弹窗（本地目录 / Git 仓库） -->
    <Teleport to="body">
      <div
        v-if="importModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-lg rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('storeSettings.importTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.importSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="importModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="ui-pill !py-1 !px-3 !text-xs"
              :class="importForm.mode === 'dir' ? 'ui-pill-active' : ''"
              @click="importForm.mode = 'dir'"
            >
              {{ t('storeSettings.importModeDir') }}
            </button>
            <button
              type="button"
              class="ui-pill !py-1 !px-3 !text-xs"
              :class="importForm.mode === 'git' ? 'ui-pill-active' : ''"
              @click="importForm.mode = 'git'"
            >
              {{ t('storeSettings.importModeGit') }}
            </button>
          </div>

          <form class="space-y-3" @submit.prevent="importLocalStore">
            <div v-if="importForm.mode === 'git'" class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <div class="sm:col-span-2">
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitRemoteLabel') }} *</label>
                <input
                  v-model="importForm.git_remote"
                  required
                  placeholder="git@github.com:user/my-store.git"
                  class="ui-input ui-input-sm font-mono"
                />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitBranchLabel') }}</label>
                <input v-model="importForm.git_branch" placeholder="main" class="ui-input ui-input-sm font-mono" />
              </div>
            </div>

            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">
                {{ importForm.mode === 'git' ? t('storeSettings.cloneDestLabel') : t('storeSettings.localPathLabel') }} *
              </label>
              <PathInput
                v-model="importForm.local_path"
                required
                placeholder="/home/user/my-mingyue-store"
                input-class="ui-input-sm"
              />
            </div>

            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.localNamePh') }}</label>
              <input v-model="importForm.name" :placeholder="t('storeSettings.importNamePh')" class="ui-input ui-input-sm" />
            </div>

            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="importModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="importingLocal" class="btn-primary btn-sm px-5">
                {{ importingLocal ? t('storeSettings.importing') : t('storeSettings.importConfirmBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 删除本地私有商店二次确认弹窗 -->
    <Teleport to="body">
      <div
        v-if="deleteConfirmTarget"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="deleteConfirmTarget = null"
      >
        <div class="fluent-popover w-full max-w-md rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="space-y-1.5">
            <h3 class="text-base font-semibold text-white">确认移除私有商店</h3>
            <p class="text-xs text-zinc-300 leading-relaxed">
              确定要从 MingYue 中移除本地私有商店 <span class="font-semibold text-white">「{{ deleteConfirmTarget.name }}」</span> 吗？
              移除后不会删除宿主机上的商店目录文件。
            </p>
          </div>
          <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
            <button type="button" class="btn-ghost btn-sm" @click="deleteConfirmTarget = null">
              {{ t('common.cancel') }}
            </button>
            <button
              type="button"
              class="btn-danger-solid btn-sm px-4"
              @click="confirmDeleteLocalStore"
            >
              {{ t('common.delete') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { FolderInput, FolderPlus, Plus, RefreshCw, ShoppingBag, Trash2, X } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import PathInput from '@/components/PathInput.vue'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const toast = useToastStore()

interface StoreSource {
  id: string
  name: string
  adapter: string
  repo_url?: string
  branch?: string
  local_path?: string
  git_remote?: string
  git_branch?: string
  enabled: boolean
  built_in: boolean
  app_count: number
  last_synced_at?: string
  syncing: boolean
  last_error?: string
}

const sources = ref<StoreSource[]>([])
const syncing = ref(false)

const addSourceModalOpen = ref(false)
const addingSource = ref(false)
const newSource = reactive({
  name: '',
  repo_url: '',
  branch: 'main',
})

const createLocalModalOpen = ref(false)
const creatingLocal = ref(false)
const newLocalStore = reactive({
  name: '',
  id: '',
  local_path: '',
  git_remote: '',
  git_branch: 'main',
})

const importModalOpen = ref(false)
const importingLocal = ref(false)
const importForm = reactive<{
  mode: 'dir' | 'git'
  name: string
  local_path: string
  git_remote: string
  git_branch: string
}>({
  mode: 'dir',
  name: '',
  local_path: '',
  git_remote: '',
  git_branch: 'main',
})

let pollTimer: ReturnType<typeof setInterval> | null = null

const remoteSources = computed(() => sources.value.filter((s) => s.adapter !== 'local'))
const localSources = computed(() => sources.value.filter((s) => s.adapter === 'local'))

async function loadSources() {
  const { data } = await apiClient.GET('/api/v1/appstore/sources')
  if (!data) return
  const wasSyncing = syncing.value
  sources.value = (data.sources ?? []) as StoreSource[]
  syncing.value = Boolean(data.syncing)
  if (syncing.value) {
    startPolling()
  } else {
    stopPolling()
    if (wasSyncing) {
      toast.success(t('store.syncDone'))
    }
  }
}

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(() => {
    void loadSources()
  }, 2000)
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

async function syncAllSources() {
  const { error } = await apiClient.POST('/api/v1/appstore/sync', { body: {} })
  if (error) {
    toast.error(extractApiError(error, 'Sync failed'))
    return
  }
  syncing.value = true
  startPolling()
  toast.info(t('store.syncStarted'))
}

async function syncSingleSource(sourceId: string) {
  const { error } = await apiClient.POST('/api/v1/appstore/sync', { body: { source_id: sourceId } })
  if (error) {
    toast.error(extractApiError(error, 'Sync failed'))
    return
  }
  syncing.value = true
  startPolling()
  toast.info(t('store.syncStarted'))
}

const deleteConfirmTarget = ref<StoreSource | null>(null)

function requestDeleteLocalStore(src: StoreSource) {
  deleteConfirmTarget.value = src
}

async function confirmDeleteLocalStore() {
  if (!deleteConfirmTarget.value) return
  const id = deleteConfirmTarget.value.id
  deleteConfirmTarget.value = null
  await deleteSource(id)
}

async function toggleSourceEnabled(src: StoreSource) {
  if (src.id === 'mingyue-official' && src.enabled) return
  const { data, error } = await apiClient.PUT('/api/v1/appstore/sources/{id}', {
    params: { path: { id: src.id } },
    body: { enabled: !src.enabled },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Update failed'))
    return
  }
  sources.value = (data.sources ?? []) as StoreSource[]
}

function openAddSourceModal() {
  newSource.name = ''
  newSource.repo_url = ''
  newSource.branch = 'main'
  addSourceModalOpen.value = true
}

async function addCustomSource() {
  addingSource.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/sources', {
      body: {
        name: newSource.name.trim(),
        repo_url: newSource.repo_url.trim(),
        branch: newSource.branch.trim() || 'main',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Add failed'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    addSourceModalOpen.value = false
    toast.success(t('storeSettings.saved'))
  } finally {
    addingSource.value = false
  }
}

async function deleteSource(id: string) {
  const { data, error } = await apiClient.DELETE('/api/v1/appstore/sources/{id}', {
    params: { path: { id } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Delete failed'))
    return
  }
  sources.value = (data.sources ?? []) as StoreSource[]
}

function openCreateLocalModal() {
  newLocalStore.name = ''
  newLocalStore.id = ''
  newLocalStore.local_path = ''
  newLocalStore.git_remote = ''
  newLocalStore.git_branch = 'main'
  createLocalModalOpen.value = true
}

async function createLocalStore() {
  creatingLocal.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/stores', {
      body: {
        name: newLocalStore.name.trim(),
        id: newLocalStore.id.trim() || undefined,
        local_path: newLocalStore.local_path.trim() || undefined,
        git_remote: newLocalStore.git_remote.trim() || undefined,
        git_branch: newLocalStore.git_branch.trim() || 'main',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Create failed'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    createLocalModalOpen.value = false
    toast.success(t('storeSettings.localCreated'))
    const lastLocal = sources.value.filter((s) => s.adapter === 'local').slice(-1)[0]
    if (lastLocal) {
      await router.push(`/system/store/${encodeURIComponent(lastLocal.id)}`)
    }
  } finally {
    creatingLocal.value = false
  }
}

function openImportModal() {
  importForm.mode = 'dir'
  importForm.name = ''
  importForm.local_path = ''
  importForm.git_remote = ''
  importForm.git_branch = 'main'
  importModalOpen.value = true
}

async function importLocalStore() {
  importingLocal.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/import', {
      body: {
        mode: importForm.mode,
        name: importForm.name.trim() || undefined,
        local_path: importForm.local_path.trim(),
        git_remote: importForm.mode === 'git' ? importForm.git_remote.trim() : undefined,
        git_branch: importForm.git_branch.trim() || 'main',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Import failed'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    importModalOpen.value = false
    toast.success(t('storeSettings.imported'))
    const lastLocal = sources.value.filter((s) => s.adapter === 'local').slice(-1)[0]
    if (lastLocal) {
      await router.push(`/system/store/${encodeURIComponent(lastLocal.id)}`)
    }
  } finally {
    importingLocal.value = false
  }
}

onMounted(async () => {
  await loadSources()
})

onUnmounted(() => {
  stopPolling()
})
</script>
