<template>
  <div class="space-y-4">
    <!-- 顶部检索、来源筛选与同步工具栏 -->
    <section class="fluent-acrylic rounded-2xl p-3.5 sm:p-4 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <div class="flex flex-wrap items-center gap-2 flex-1 min-w-[220px]">
          <div class="relative flex-1 min-w-[180px] max-w-md">
            <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
            <input
              v-model="searchQuery"
              type="text"
              :placeholder="t('store.searchPlaceholder')"
              class="ui-input ui-input-sm !pl-8"
              @input="debouncedLoadApps"
            />
          </div>

          <select v-model="sourceFilter" class="ui-select !py-1.5 !text-xs !w-auto" @change="loadApps">
            <option value="">{{ t('store.allSources') }}</option>
            <option v-for="s in sources" :key="s.id" :value="s.id">
              {{ s.name }} ({{ s.app_count }})
            </option>
          </select>
        </div>

        <div class="flex items-center gap-2 shrink-0">
          <button type="button" class="btn-secondary btn-sm" @click="sourcesModalOpen = true">
            <Settings2 class="w-3.5 h-3.5" />
            <span>{{ t('store.sourcesBtn') }}</span>
          </button>
          <button type="button" :disabled="syncing" class="btn-primary btn-sm" @click="syncAllSources">
            <RefreshCw class="w-3.5 h-3.5" :class="syncing ? 'animate-spin' : ''" />
            <span>{{ syncing ? t('store.syncing') : t('store.syncBtn') }}</span>
          </button>
        </div>
      </div>

      <!-- 分类筛选胶囊 -->
      <div v-if="categories.length > 0" class="flex items-center gap-1.5 overflow-x-auto no-scrollbar py-0.5">
        <button
          type="button"
          class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap"
          :class="activeCategory === 'ALL' ? 'ui-pill-active' : ''"
          @click="selectCategory('ALL')"
        >
          {{ t('store.allCategories', { count: totalApps }) }}
        </button>
        <button
          v-for="cat in categories"
          :key="cat"
          type="button"
          class="ui-pill !py-1 !px-3 !text-xs whitespace-nowrap"
          :class="activeCategory === cat ? 'ui-pill-active' : ''"
          @click="selectCategory(cat)"
        >
          {{ cat }}
        </button>
      </div>
    </section>

    <!-- 应用网格 -->
    <section v-if="apps.length === 0" class="fluent-acrylic rounded-2xl p-12 text-center space-y-3">
      <ShoppingBag class="w-10 h-10 text-zinc-500 mx-auto" />
      <p class="text-sm text-zinc-400 max-w-md mx-auto leading-relaxed">
        {{ hasAnyCachedApps ? t('store.noMatch') : t('store.emptyHint') }}
      </p>
      <button v-if="!hasAnyCachedApps" type="button" :disabled="syncing" class="btn-primary btn-sm" @click="syncAllSources">
        <RefreshCw class="w-3.5 h-3.5" :class="syncing ? 'animate-spin' : ''" />
        <span>{{ syncing ? t('store.syncing') : t('store.syncBtn') }}</span>
      </button>
    </section>

    <section v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
      <div
        v-for="item in apps"
        :key="item.id"
        class="fluent-card rounded-2xl p-4 flex flex-col justify-between gap-3 hover:border-sky-400/35 transition-colors cursor-pointer"
        @click="openDetail(item)"
      >
        <div class="flex items-start gap-3.5 min-w-0">
          <div class="w-12 h-12 rounded-[22.5%] bg-white/95 p-1.5 flex items-center justify-center shrink-0 shadow-md overflow-hidden">
            <img
              v-if="item.icon_url && !brokenIcons.has(item.id)"
              :src="item.icon_url"
              :alt="displayTitle(item)"
              class="w-full h-full object-contain"
              loading="lazy"
              @error="markIconBroken(item.id)"
            />
            <Box v-else class="w-6 h-6 text-slate-500" />
          </div>

          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-center justify-between gap-2">
              <h3 class="text-sm font-semibold text-white truncate">{{ displayTitle(item) }}</h3>
              <span v-if="item.version" class="text-[10px] font-mono text-zinc-400 shrink-0">{{ item.version }}</span>
            </div>
            <p class="text-xs text-zinc-400 line-clamp-2 leading-relaxed">
              {{ displayTagline(item) || item.category }}
            </p>
          </div>
        </div>

        <div class="flex items-center justify-between gap-2 pt-1 border-t border-white/6">
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="px-2 py-0.5 rounded-full text-[10px] bg-white/8 text-zinc-300 truncate">{{ item.category }}</span>
            <span class="px-2 py-0.5 rounded-full text-[10px] bg-sky-500/12 text-sky-300 truncate">{{ item.source_name }}</span>
          </div>
          <button
            type="button"
            class="btn-soft btn-xs shrink-0"
            @click.stop="openDetail(item)"
          >
            {{ t('store.installBtn') }}
          </button>
        </div>
      </div>
    </section>

    <!-- 商店源管理弹窗 -->
    <Teleport to="body">
      <div
        v-if="sourcesModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="sourcesModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-xl max-h-[85dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('store.sourcesTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('store.sourcesSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="sourcesModalOpen = false">✕</button>
          </div>

          <div class="space-y-2">
            <div
              v-for="src in sources"
              :key="src.id"
              class="rounded-xl bg-black/25 border border-white/8 p-3.5 flex items-start justify-between gap-3"
            >
              <div class="min-w-0 flex-1 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-sm font-medium text-white truncate">{{ src.name }}</span>
                  <span v-if="src.built_in" class="px-1.5 py-0.5 rounded text-[10px] bg-sky-500/15 text-sky-300">
                    {{ t('store.builtInTag') }}
                  </span>
                  <span class="px-1.5 py-0.5 rounded text-[10px] bg-white/8 text-zinc-300 font-mono">
                    {{ t('store.appCount', { count: src.app_count }) }}
                  </span>
                </div>
                <div class="text-[11px] font-mono text-zinc-400 truncate">{{ src.repo_url }} ({{ src.branch }})</div>
                <div v-if="src.last_error" class="text-[11px] text-rose-300">{{ src.last_error }}</div>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  :disabled="src.syncing"
                  class="btn-secondary btn-xs"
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

          <form class="pt-3 border-t border-white/10 space-y-2.5" @submit.prevent="addCustomSource">
            <div class="text-xs font-medium text-zinc-200">{{ t('store.addSourceTitle') }}</div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
              <input v-model="newSource.name" required :placeholder="t('store.sourceNamePh')" class="ui-input ui-input-sm" />
              <input v-model="newSource.repo_url" required :placeholder="t('store.sourceUrlPh')" class="ui-input ui-input-sm sm:col-span-2 font-mono" />
            </div>
            <div class="flex items-center justify-end gap-2">
              <input v-model="newSource.branch" placeholder="main" class="ui-input ui-input-sm !w-24 font-mono" />
              <button type="submit" :disabled="addingSource" class="btn-primary btn-sm">
                {{ t('store.addSourceBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 应用详情与一键部署弹窗 -->
    <Teleport to="body">
      <div
        v-if="detailOpen && selectedDetail"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="detailOpen = false"
      >
        <div class="fluent-popover w-full max-w-2xl max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3.5 min-w-0">
              <div class="w-14 h-14 rounded-[22.5%] bg-white/95 p-2 flex items-center justify-center shrink-0 shadow-md">
                <img
                  v-if="selectedDetail.icon_url && !brokenIcons.has(selectedDetail.id)"
                  :src="selectedDetail.icon_url"
                  class="w-full h-full object-contain"
                />
                <Box v-else class="w-7 h-7 text-slate-500" />
              </div>
              <div class="min-w-0">
                <h3 class="text-lg font-semibold text-white truncate">{{ displayTitle(selectedDetail) }}</h3>
                <p class="text-xs text-zinc-400 mt-0.5">{{ displayTagline(selectedDetail) }}</p>
              </div>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="detailOpen = false">✕</button>
          </div>

          <div class="flex flex-wrap items-center gap-2 text-[11px] text-zinc-300">
            <span v-if="selectedDetail.version" class="px-2 py-0.5 rounded bg-white/8">
              {{ t('store.detailVersion') }}: {{ selectedDetail.version }}
            </span>
            <span v-if="selectedDetail.developer" class="px-2 py-0.5 rounded bg-white/8">
              {{ t('store.detailDeveloper') }}: {{ selectedDetail.developer }}
            </span>
            <span v-if="(selectedDetail.architectures ?? []).length > 0" class="px-2 py-0.5 rounded bg-white/8 font-mono">
              {{ t('store.detailArch') }}: {{ (selectedDetail.architectures ?? []).join(', ') }}
            </span>
          </div>

          <p v-if="displayDescription(selectedDetail)" class="text-xs text-zinc-300 leading-relaxed whitespace-pre-line">
            {{ displayDescription(selectedDetail) }}
          </p>

          <!-- 截图预览 -->
          <div v-if="(selectedDetail.screenshots ?? []).length > 0" class="flex gap-2.5 overflow-x-auto pb-1">
            <img
              v-for="(shot, i) in selectedDetail.screenshots"
              :key="i"
              :src="shot"
              class="h-36 rounded-xl border border-white/10 object-cover shrink-0"
              loading="lazy"
            />
          </div>

          <!-- 部署参数表单 -->
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 pt-2 border-t border-white/10">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.detailStackName') }}</label>
              <input v-model="installForm.app_id" class="ui-input ui-input-sm font-mono" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.detailHostPort') }}</label>
              <input v-model="installForm.host_port" class="ui-input ui-input-sm font-mono" placeholder="auto" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('store.detailDataRoot') }}</label>
              <input v-model="installForm.data_root" class="ui-input ui-input-sm font-mono" />
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-5 text-xs text-zinc-300">
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="installForm.add_to_home" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>{{ t('store.detailAddHome') }}</span>
            </label>
            <label class="inline-flex items-center gap-2 cursor-pointer">
              <input v-model="installForm.add_to_dock" type="checkbox" class="rounded accent-sky-400 w-4 h-4" />
              <span>{{ t('store.detailAddDock') }}</span>
            </label>
          </div>

          <!-- 可折叠 Compose YAML 微调 -->
          <div>
            <button
              type="button"
              class="text-xs text-sky-300 hover:underline"
              @click="showComposeEditor = !showComposeEditor"
            >
              {{ t('store.detailComposePreview') }}
            </button>
            <textarea
              v-if="showComposeEditor"
              v-model="installForm.compose_yaml"
              rows="10"
              class="mt-2 w-full rounded-xl bg-[#090c14] border border-white/10 p-3 font-mono text-[11px] text-sky-200 focus:outline-none focus:border-sky-400/50"
            />
          </div>

          <div
            v-if="!dockerEnabled"
            class="rounded-xl bg-amber-500/12 border border-amber-400/25 px-3.5 py-2.5 text-xs text-amber-200"
          >
            {{ t('store.dockerLockedHint') }}
            <code class="font-mono text-amber-100 ml-1">sudo mingyue feature enable docker</code>
          </div>

          <div class="flex items-center justify-end gap-2.5 pt-2 border-t border-white/10">
            <button type="button" class="btn-ghost btn-sm" @click="detailOpen = false">{{ t('common.cancel') }}</button>
            <button
              type="button"
              :disabled="deploying || !dockerEnabled"
              class="btn-primary btn-sm px-5"
              @click="deploySelectedApp"
            >
              {{ deploying ? t('store.deploying') : t('store.deployBtn') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { Box, RefreshCw, Search, Settings2, ShoppingBag, Trash2 } from 'lucide-vue-next'
import { apiClient, extractApiError } from '@/api/client'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'

const { t, locale } = useI18n()
const portal = usePortalStore()
const telemetry = useTelemetryStore()
const toast = useToastStore()

interface StoreSource {
  id: string
  name: string
  repo_url: string
  branch: string
  enabled: boolean
  built_in: boolean
  app_count: number
  last_synced_at?: string
  syncing: boolean
  last_error?: string
}

interface StoreApp {
  id: string
  source_id: string
  source_name: string
  slug: string
  app_id: string
  title: string
  title_zh?: string
  tagline: string
  tagline_zh?: string
  description?: string
  description_zh?: string
  category: string
  icon_url?: string
  thumbnail_url?: string
  screenshots?: string[]
  architectures?: string[]
  developer?: string
  author?: string
  version?: string
  scheme: string
  port_map?: string
  index_path: string
}

interface StoreAppDetail extends StoreApp {
  compose_yaml: string
}

const sources = ref<StoreSource[]>([])
const apps = ref<StoreApp[]>([])
const categories = ref<string[]>([])
const totalApps = ref(0)
const syncing = ref(false)
const searchQuery = ref('')
const activeCategory = ref('ALL')
const sourceFilter = ref('')
const brokenIcons = ref<Set<string>>(new Set())

const sourcesModalOpen = ref(false)
const addingSource = ref(false)
const newSource = reactive({ name: '', repo_url: '', branch: 'main' })

const detailOpen = ref(false)
const selectedDetail = ref<StoreAppDetail | null>(null)
const showComposeEditor = ref(false)
const deploying = ref(false)
const installForm = reactive({
  app_id: '',
  host_port: '',
  data_root: '/srv/mingyue/apps',
  compose_yaml: '',
  add_to_home: true,
  add_to_dock: false,
})

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let pollTimer: ReturnType<typeof setInterval> | null = null

const dockerEnabled = computed(() =>
  telemetry.features.some((f) => f.id === 'docker' && f.enabled),
)

const hasAnyCachedApps = computed(() => sources.value.some((s) => s.app_count > 0))

function displayTitle(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.title_zh) return item.title_zh
  return item.title
}

function displayTagline(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.tagline_zh) return item.tagline_zh
  return item.tagline
}

function displayDescription(item: StoreApp): string {
  if (locale.value.startsWith('zh') && item.description_zh) return item.description_zh
  return item.description ?? ''
}

function markIconBroken(id: string) {
  const next = new Set(brokenIcons.value)
  next.add(id)
  brokenIcons.value = next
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
      await loadApps()
      toast.success(t('store.syncDone'))
    }
  }
}

async function loadApps() {
  const { data } = await apiClient.GET('/api/v1/appstore/apps', {
    params: {
      query: {
        q: searchQuery.value.trim() || undefined,
        category: activeCategory.value !== 'ALL' ? activeCategory.value : undefined,
        source_id: sourceFilter.value || undefined,
        limit: 120,
      },
    },
  })
  if (data) {
    apps.value = (data.items ?? []) as StoreApp[]
    categories.value = data.categories ?? []
    totalApps.value = data.total ?? 0
    syncing.value = Boolean(data.syncing)
  }
}

function debouncedLoadApps() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    void loadApps()
  }, 180)
}

function selectCategory(cat: string) {
  activeCategory.value = cat
  void loadApps()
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
  const { error } = await apiClient.POST('/api/v1/appstore/sync', {
    body: { source_id: sourceId },
  })
  if (error) {
    toast.error(extractApiError(error, 'Sync failed'))
    return
  }
  syncing.value = true
  startPolling()
  toast.info(t('store.syncStarted'))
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
      toast.error(extractApiError(error, 'Failed to add source'))
      return
    }
    sources.value = (data.sources ?? []) as StoreSource[]
    newSource.name = ''
    newSource.repo_url = ''
    newSource.branch = 'main'
  } finally {
    addingSource.value = false
  }
}

async function deleteSource(id: string) {
  const { data, error } = await apiClient.DELETE('/api/v1/appstore/sources/{id}', {
    params: { path: { id } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Failed to delete source'))
    return
  }
  sources.value = (data.sources ?? []) as StoreSource[]
  await loadApps()
}

async function openDetail(item: StoreApp) {
  const { data, error } = await apiClient.GET('/api/v1/appstore/apps/{id}', {
    params: { path: { id: item.id } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Failed to load app detail'))
    return
  }
  selectedDetail.value = data as StoreAppDetail
  installForm.app_id = data.app_id || data.slug.toLowerCase()
  installForm.host_port = data.port_map || ''
  installForm.compose_yaml = data.compose_yaml
  installForm.add_to_home = true
  installForm.add_to_dock = false
  showComposeEditor.value = false
  detailOpen.value = true
}

async function deploySelectedApp() {
  if (!selectedDetail.value) return
  deploying.value = true
  try {
    const { error } = await apiClient.POST('/api/v1/appstore/install', {
      body: {
        id: selectedDetail.value.id,
        app_id: installForm.app_id.trim(),
        host_port: installForm.host_port.trim() || undefined,
        data_root: installForm.data_root.trim() || undefined,
        compose_yaml: showComposeEditor.value ? installForm.compose_yaml : undefined,
        add_to_home: installForm.add_to_home,
        add_to_dock: installForm.add_to_dock,
        portal_host: window.location.hostname || '127.0.0.1',
      },
    })
    if (error) {
      toast.error(extractApiError(error, 'Deploy failed'))
      return
    }
    toast.success(t('store.deployed', { name: displayTitle(selectedDetail.value) }))
    detailOpen.value = false
    if (installForm.add_to_home || installForm.add_to_dock) {
      await portal.fetchHome()
    }
  } finally {
    deploying.value = false
  }
}

onMounted(async () => {
  if (telemetry.features.length === 0) {
    void telemetry.fetchFeatures()
  }
  await loadSources()
  await loadApps()
})

onUnmounted(() => {
  stopPolling()
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
