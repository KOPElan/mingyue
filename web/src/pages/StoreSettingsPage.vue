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

    <!-- 远程商店源管理 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
      <div>
        <h2 class="text-sm font-semibold text-white">{{ t('storeSettings.remoteTitle') }}</h2>
        <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.remoteSub') }}</p>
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
              <span
                class="px-1.5 py-0.5 rounded text-[10px] font-mono uppercase"
                :class="adapterBadgeClass(src.adapter)"
              >
                {{ src.adapter }}
              </span>
              <span v-if="src.built_in" class="px-1.5 py-0.5 rounded text-[10px] bg-white/10 text-zinc-300">
                {{ t('store.builtInTag') }}
              </span>
              <span class="px-1.5 py-0.5 rounded text-[10px] bg-white/8 text-zinc-300 font-mono">
                {{ t('store.appCount', { count: src.app_count }) }}
              </span>
            </div>
            <div class="text-[11px] font-mono text-zinc-400 truncate">{{ src.repo_url }} ({{ src.branch }})</div>
            <div v-if="src.last_error" class="text-[11px] text-rose-300">{{ src.last_error }}</div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <label class="inline-flex items-center gap-1.5 text-[11px] text-zinc-300 cursor-pointer">
              <input
                type="checkbox"
                class="ui-switch"
                :checked="src.enabled"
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

      <!-- 添加自定义远程源 -->
      <form class="pt-3 border-t border-white/10 space-y-2.5" @submit.prevent="addCustomSource">
        <div class="text-xs font-medium text-zinc-200">{{ t('store.addSourceTitle') }}</div>
        <div class="grid grid-cols-1 sm:grid-cols-12 gap-2">
          <input
            v-model="newSource.name"
            required
            :placeholder="t('store.sourceNamePh')"
            class="ui-input ui-input-sm sm:col-span-3"
          />
          <select v-model="newSource.adapter" class="ui-select !py-1.5 !text-xs sm:col-span-2">
            <option v-for="ad in remoteAdapters" :key="ad.id" :value="ad.id">
              {{ ad.id }}
            </option>
          </select>
          <input
            v-model="newSource.repo_url"
            required
            :placeholder="t('store.sourceUrlPh')"
            class="ui-input ui-input-sm sm:col-span-5 font-mono"
          />
          <input
            v-model="newSource.branch"
            placeholder="main"
            class="ui-input ui-input-sm sm:col-span-2 font-mono"
          />
        </div>
        <div class="flex items-center justify-between gap-2">
          <span class="text-[11px] text-zinc-400 truncate">{{ selectedAdapterDesc }}</span>
          <button type="submit" :disabled="addingSource" class="btn-primary btn-sm shrink-0">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('store.addSourceBtn') }}</span>
          </button>
        </div>
      </form>
    </section>

    <!-- 本地私有商店 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-4">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 class="text-sm font-semibold text-white">{{ t('storeSettings.localTitle') }}</h2>
          <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.localSub') }}</p>
        </div>
      </div>

      <!-- 创建私有商店 -->
      <form class="flex flex-wrap items-center gap-2" @submit.prevent="createLocalStore">
        <input
          v-model="newLocalStore.name"
          required
          :placeholder="t('storeSettings.localNamePh')"
          class="ui-input ui-input-sm flex-1 min-w-[200px] max-w-xs"
        />
        <input
          v-model="newLocalStore.id"
          :placeholder="t('storeSettings.localIdPh')"
          class="ui-input ui-input-sm w-44 font-mono"
        />
        <button type="submit" :disabled="creatingLocal" class="btn-primary btn-sm">
          <FolderPlus class="w-3.5 h-3.5" />
          <span>{{ t('storeSettings.createLocalBtn') }}</span>
        </button>
      </form>

      <div v-if="localSources.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-6 text-center text-xs text-zinc-400">
        {{ t('storeSettings.localEmpty') }}
      </div>

      <div v-else class="space-y-2.5">
        <div
          v-for="src in localSources"
          :key="src.id"
          class="rounded-xl bg-black/25 border p-3.5 space-y-3"
          :class="selectedLocalId === src.id ? 'border-sky-400/45' : 'border-white/8'"
        >
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="min-w-0 flex-1 space-y-0.5">
              <div class="flex flex-wrap items-center gap-2">
                <span class="text-sm font-medium text-white truncate">{{ src.name }}</span>
                <span class="px-1.5 py-0.5 rounded text-[10px] font-mono uppercase bg-emerald-500/15 text-emerald-300">
                  local
                </span>
                <span class="px-1.5 py-0.5 rounded text-[10px] bg-white/8 text-zinc-300 font-mono">
                  {{ t('store.appCount', { count: src.app_count }) }}
                </span>
              </div>
              <div class="text-[11px] font-mono text-zinc-400">ID: {{ src.id }}</div>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <label class="inline-flex items-center cursor-pointer">
                <input
                  type="checkbox"
                  class="ui-switch"
                  :checked="src.enabled"
                  @change="toggleSourceEnabled(src)"
                />
              </label>
              <button type="button" class="btn-soft btn-xs" @click="selectLocalStore(src.id)">
                {{ selectedLocalId === src.id ? t('storeSettings.closeManage') : t('storeSettings.manageApps') }}
              </button>
              <a
                :href="`/api/v1/appstore/local/${encodeURIComponent(src.id)}/export`"
                class="btn-secondary btn-xs"
                :title="t('storeSettings.exportZip')"
              >
                <Download class="w-3 h-3" />
                <span>{{ t('storeSettings.exportZip') }}</span>
              </a>
              <button
                type="button"
                class="btn-ghost btn-icon-sm hover:!text-rose-400"
                @click="deleteSource(src.id)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <!-- 展开的私有商店应用管理 -->
          <div v-if="selectedLocalId === src.id" class="pt-3 border-t border-white/10 space-y-3">
            <div class="flex items-center justify-between gap-2">
              <span class="text-xs font-medium text-zinc-200">
                {{ t('storeSettings.localAppsList', { count: localApps.length }) }}
              </span>
              <button type="button" class="btn-primary btn-xs" @click="openNewLocalApp">
                <Plus class="w-3 h-3" />
                <span>{{ t('storeSettings.addAppBtn') }}</span>
              </button>
            </div>

            <div v-if="localApps.length === 0" class="text-xs text-zinc-400 py-2">
              {{ t('storeSettings.noLocalApps') }}
            </div>

            <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2">
              <div
                v-for="app in localApps"
                :key="app.slug"
                class="rounded-lg bg-black/30 border border-white/8 p-3 flex items-center justify-between gap-2"
              >
                <div class="min-w-0">
                  <div class="text-xs font-medium text-white truncate">
                    {{ app.title_zh || app.title }}
                    <span class="ml-1 font-mono text-[10px] text-zinc-400">({{ app.slug }})</span>
                  </div>
                  <div class="text-[11px] text-zinc-400 truncate">
                    {{ app.category }} · {{ app.port_map ? `:${app.port_map}` : 'no port' }}
                  </div>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <button type="button" class="btn-ghost btn-icon-sm" @click="openEditLocalApp(app)">
                    <Pencil class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="btn-ghost btn-icon-sm hover:!text-rose-400"
                    @click="deleteLocalApp(app.slug)"
                  >
                    <Trash2 class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 添加 / 编辑私有商店应用弹窗 -->
    <Teleport to="body">
      <div
        v-if="appModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-2xl max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">
                {{ editingSlug ? t('storeSettings.editAppTitle') : t('storeSettings.addAppTitle') }}
              </h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.appModalSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="appModalOpen = false">✕</button>
          </div>

          <form class="space-y-3" @submit.prevent="saveLocalApp">
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">Slug *</label>
                <input
                  v-model="appForm.slug"
                  required
                  :disabled="Boolean(editingSlug)"
                  placeholder="my-app"
                  class="ui-input ui-input-sm font-mono"
                />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTitleEN') }} *</label>
                <input v-model="appForm.title" required placeholder="My App" class="ui-input ui-input-sm" />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTitleZH') }}</label>
                <input v-model="appForm.title_zh" placeholder="我的应用" class="ui-input ui-input-sm" />
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldTaglineZH') }}</label>
                <input v-model="appForm.tagline_zh" placeholder="一句话介绍" class="ui-input ui-input-sm" />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldCategory') }}</label>
                <input v-model="appForm.category" placeholder="Utilities" class="ui-input ui-input-sm" />
              </div>
            </div>

            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldPort') }}</label>
                <input v-model="appForm.port" placeholder="8080" class="ui-input ui-input-sm font-mono" />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldScheme') }}</label>
                <select v-model="appForm.scheme" class="ui-select !py-1.5 !text-xs">
                  <option value="http">http</option>
                  <option value="https">https</option>
                </select>
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldVersion') }}</label>
                <input v-model="appForm.version" placeholder="latest" class="ui-input ui-input-sm font-mono" />
              </div>
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">Index Path</label>
                <input v-model="appForm.index_path" placeholder="/" class="ui-input ui-input-sm font-mono" />
              </div>
            </div>

            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.fieldIcon') }}</label>
              <input v-model="appForm.icon" placeholder="https://... or icon.svg" class="ui-input ui-input-sm font-mono" />
            </div>

            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">docker-compose.yml *</label>
              <textarea
                v-model="appForm.compose_yaml"
                required
                rows="9"
                class="w-full rounded-xl bg-[#090c14] border border-white/10 p-3 font-mono text-[11px] text-sky-200 focus:outline-none focus:border-sky-400/50"
              />
            </div>

            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="appModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="savingApp" class="btn-primary btn-sm px-5">
                {{ savingApp ? t('common.saving') : t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { Download, FolderPlus, Pencil, Plus, RefreshCw, ShoppingBag, Trash2 } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const router = useRouter()
const toast = useToastStore()

interface AdapterInfo {
  id: string
  name: string
  description: string
  remote: boolean
}

interface StoreSource {
  id: string
  name: string
  adapter: string
  repo_url?: string
  branch?: string
  enabled: boolean
  built_in: boolean
  app_count: number
  last_synced_at?: string
  syncing: boolean
  last_error?: string
}

interface LocalAppDetail {
  slug: string
  title: string
  title_zh?: string
  tagline?: string
  tagline_zh?: string
  description?: string
  description_zh?: string
  category: string
  version?: string
  icon_url?: string
  port_map?: string
  scheme: string
  index_path: string
  compose_yaml: string
}

const adapters = ref<AdapterInfo[]>([])
const sources = ref<StoreSource[]>([])
const syncing = ref(false)
const addingSource = ref(false)
const creatingLocal = ref(false)
const selectedLocalId = ref('')
const localApps = ref<LocalAppDetail[]>([])

const newSource = reactive({
  name: '',
  adapter: 'native',
  repo_url: '',
  branch: 'main',
})

const newLocalStore = reactive({
  name: '',
  id: '',
})

const appModalOpen = ref(false)
const editingSlug = ref('')
const savingApp = ref(false)
const appForm = reactive({
  slug: '',
  title: '',
  title_zh: '',
  tagline_zh: '',
  category: 'Utilities',
  version: 'latest',
  icon: '',
  port: '',
  scheme: 'http',
  index_path: '/',
  compose_yaml: '',
})

let pollTimer: ReturnType<typeof setInterval> | null = null

const remoteAdapters = computed(() => adapters.value.filter((a) => a.remote))
const remoteSources = computed(() => sources.value.filter((s) => s.adapter !== 'local'))
const localSources = computed(() => sources.value.filter((s) => s.adapter === 'local'))

const selectedAdapterDesc = computed(() => {
  const found = remoteAdapters.value.find((a) => a.id === newSource.adapter)
  return found?.description ?? ''
})

function adapterBadgeClass(adapter: string): string {
  if (adapter === 'native') return 'bg-sky-500/15 text-sky-300'
  if (adapter === 'casaos') return 'bg-amber-500/15 text-amber-300'
  return 'bg-emerald-500/15 text-emerald-300'
}

async function loadAdapters() {
  const { data } = await apiClient.GET('/api/v1/appstore/adapters')
  if (data?.adapters) {
    adapters.value = data.adapters as AdapterInfo[]
  }
}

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

async function toggleSourceEnabled(src: StoreSource) {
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

async function addCustomSource() {
  addingSource.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/sources', {
      body: {
        name: newSource.name.trim(),
        adapter: newSource.adapter,
        repo_url: newSource.repo_url.trim(),
        branch: newSource.branch.trim() || 'main',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Add failed'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    newSource.name = ''
    newSource.repo_url = ''
    newSource.branch = 'main'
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
  if (selectedLocalId.value === id) {
    selectedLocalId.value = ''
    localApps.value = []
  }
}

async function createLocalStore() {
  creatingLocal.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/stores', {
      body: {
        name: newLocalStore.name.trim(),
        id: newLocalStore.id.trim() || undefined,
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Create failed'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    newLocalStore.name = ''
    newLocalStore.id = ''
    const lastLocal = sources.value.filter((s) => s.adapter === 'local').slice(-1)[0]
    if (lastLocal) {
      await selectLocalStore(lastLocal.id)
    }
    toast.success(t('storeSettings.localCreated'))
  } finally {
    creatingLocal.value = false
  }
}

async function selectLocalStore(storeId: string) {
  if (selectedLocalId.value === storeId) {
    selectedLocalId.value = ''
    localApps.value = []
    return
  }
  selectedLocalId.value = storeId
  const { data, error } = await apiClient.GET('/api/v1/appstore/local/{storeId}/apps', {
    params: { path: { storeId } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Load failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
}

function openNewLocalApp() {
  editingSlug.value = ''
  appForm.slug = ''
  appForm.title = ''
  appForm.title_zh = ''
  appForm.tagline_zh = ''
  appForm.category = 'Utilities'
  appForm.version = 'latest'
  appForm.icon = ''
  appForm.port = ''
  appForm.scheme = 'http'
  appForm.index_path = '/'
  appForm.compose_yaml = 'name: my-app\nservices:\n  app:\n    image: nginx:alpine\n    restart: unless-stopped\n    ports:\n      - "8080:80"\n'
  appModalOpen.value = true
}

function openEditLocalApp(app: LocalAppDetail) {
  editingSlug.value = app.slug
  appForm.slug = app.slug
  appForm.title = app.title
  appForm.title_zh = app.title_zh ?? ''
  appForm.tagline_zh = app.tagline_zh ?? ''
  appForm.category = app.category || 'Utilities'
  appForm.version = app.version ?? 'latest'
  appForm.icon = app.icon_url ?? ''
  appForm.port = app.port_map ?? ''
  appForm.scheme = app.scheme || 'http'
  appForm.index_path = app.index_path || '/'
  appForm.compose_yaml = app.compose_yaml
  appModalOpen.value = true
}

async function saveLocalApp() {
  if (!selectedLocalId.value) return
  savingApp.value = true
  try {
    const payload = {
      slug: appForm.slug.trim(),
      title: appForm.title.trim(),
      title_zh: appForm.title_zh.trim() || undefined,
      tagline_zh: appForm.tagline_zh.trim() || undefined,
      category: appForm.category.trim() || 'Utilities',
      version: appForm.version.trim() || undefined,
      icon: appForm.icon.trim() || undefined,
      port: appForm.port.trim() || undefined,
      scheme: appForm.scheme,
      index_path: appForm.index_path.trim() || '/',
      compose_yaml: appForm.compose_yaml,
    }
    const res = editingSlug.value
      ? await apiClient.PUT('/api/v1/appstore/local/{storeId}/apps/{slug}', {
          params: { path: { storeId: selectedLocalId.value, slug: editingSlug.value } },
          body: payload,
        })
      : await apiClient.POST('/api/v1/appstore/local/{storeId}/apps', {
          params: { path: { storeId: selectedLocalId.value } },
          body: payload,
        })
    if (res.error || !res.data) {
      toast.error(extractApiError(res.error, 'Save failed'))
      return
    }
    localApps.value = (res.data.items ?? []) as LocalAppDetail[]
    appModalOpen.value = false
    await loadSources()
    toast.success(t('storeSettings.saved'))
  } finally {
    savingApp.value = false
  }
}

async function deleteLocalApp(slug: string) {
  if (!selectedLocalId.value) return
  const { data, error } = await apiClient.DELETE('/api/v1/appstore/local/{storeId}/apps/{slug}', {
    params: { path: { storeId: selectedLocalId.value, slug } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Delete failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
  await loadSources()
}

onMounted(async () => {
  await Promise.all([loadAdapters(), loadSources()])
})

onUnmounted(() => {
  stopPolling()
})
</script>
