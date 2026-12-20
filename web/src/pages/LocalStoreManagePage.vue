<template>
  <div class="space-y-5">
    <!-- 顶部商店管理栏 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-3">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0 space-y-1">
          <button
            type="button"
            class="inline-flex items-center gap-1.5 text-xs ui-accent-text hover:opacity-85 transition-opacity"
            @click="router.push('/system/store')"
          >
            <ArrowLeft class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.backToStores') }}</span>
          </button>
          <div class="flex flex-wrap items-center gap-2 pt-0.5">
            <h1 class="text-lg font-semibold text-white truncate">{{ storeName || storeId }}</h1>
            <button
              type="button"
              class="btn-ghost btn-icon-sm !w-6 !h-6"
              title="编辑商店信息"
              aria-label="编辑商店信息"
              @click="openEditStoreModal"
            >
              <Pencil class="w-3.5 h-3.5" />
            </button>
            <span class="px-1.5 py-0.5 rounded text-[10px] font-mono uppercase bg-emerald-500/15 text-emerald-300">
              local
            </span>
            <span
              class="px-1.5 py-0.5 rounded text-[10px] font-medium"
              :class="storeEnabled ? 'bg-emerald-500/15 text-emerald-300' : 'bg-zinc-700/60 text-zinc-400'"
            >
              {{ storeEnabled ? '已启用' : '已停用' }}
            </span>
            <span v-if="gitStatus.initialized" class="px-2 py-0.5 rounded text-[10px] font-mono bg-white/8 text-zinc-300">
              {{ gitStatus.branch || 'main' }}
              <template v-if="gitStatus.dirty_count > 0"> · {{ gitStatus.dirty_count }} {{ t('storeSettings.gitDirty') }}</template>
            </span>
          </div>
          <div class="text-[11px] font-mono text-zinc-400 break-all">{{ localPath }}</div>
          <div v-if="gitRemote" class="text-[11px] font-mono text-sky-300/90 break-all">Git: {{ gitRemote }} ({{ gitBranch }})</div>
          <div class="flex flex-wrap items-center gap-x-4 gap-y-1 pt-1 text-[11px] text-zinc-400">
            <span>最后索引：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastIndexedAt) }}</span></span>
            <span>最后拉取：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPulledAt) }}</span></span>
            <span>最后推送：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPushedAt) }}</span></span>
            <span>最后发布：<span class="font-mono text-zinc-300">{{ formatTimestamp(lastPublishedAt) }}</span></span>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 shrink-0">
          <button type="button" :disabled="reindexing" class="btn-secondary btn-sm" @click="reindexStore">
            <RefreshCw class="w-3.5 h-3.5" :class="reindexing ? 'animate-spin' : ''" />
            <span>{{ t('storeSettings.reindexBtn') }}</span>
          </button>
          <button v-if="gitStatus.initialized && gitRemote" type="button" :disabled="pulling" class="btn-secondary btn-sm" @click="pullFromGit">
            <GitPullRequestArrow class="w-3.5 h-3.5" :class="pulling ? 'animate-spin' : ''" />
            <span>{{ t('storeSettings.pullBtn') }}</span>
          </button>
          <button type="button" class="btn-secondary btn-sm" @click="openPublishModal">
            <UploadCloud class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.publishBtn') }}</span>
          </button>
          <a
            :href="`/api/v1/appstore/local/${encodeURIComponent(storeId)}/export`"
            class="btn-secondary btn-sm"
          >
            <Download class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.exportZip') }}</span>
          </a>
          <button type="button" class="btn-primary btn-sm" @click="openNewLocalApp">
            <Plus class="w-3.5 h-3.5" />
            <span>{{ t('storeSettings.addAppBtn') }}</span>
          </button>
        </div>
      </div>
    </section>

    <!-- 应用列表 -->
    <section class="fluent-acrylic rounded-2xl p-4 sm:p-5 space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2.5">
        <h2 class="text-sm font-semibold text-white shrink-0">
          {{ t('storeSettings.localAppsList', { count: filteredApps.length }) }}
        </h2>
        <div class="relative w-full sm:w-64">
          <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
          <input
            v-model="appSearchQuery"
            type="text"
            placeholder="搜索名称、Slug 或分类..."
            class="ui-input ui-input-sm !h-8 !pl-8 !pr-7 !rounded-full !text-xs w-full"
          />
          <button
            v-if="appSearchQuery"
            type="button"
            class="absolute right-1.5 top-1/2 -translate-y-1/2 w-5 h-5 rounded-full flex items-center justify-center text-zinc-400 hover:text-white hover:bg-white/10 cursor-pointer"
            @click="appSearchQuery = ''"
          >
            <X class="w-3 h-3" />
          </button>
        </div>
      </div>

      <div v-if="loading" class="text-xs text-zinc-400 py-6 text-center">{{ t('common.loading') }}</div>

      <div v-else-if="localApps.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-10 text-center space-y-3">
        <p class="text-xs text-zinc-400">{{ t('storeSettings.noLocalApps') }}</p>
        <button type="button" class="btn-primary btn-sm" @click="openNewLocalApp">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('storeSettings.addAppBtn') }}</span>
        </button>
      </div>

      <div v-else-if="filteredApps.length === 0" class="rounded-xl bg-black/20 border border-white/6 p-8 text-center text-xs text-zinc-400">
        没有找到匹配的应用
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
        <div
          v-for="app in filteredApps"
          :key="app.slug"
          class="rounded-xl bg-black/25 border border-white/8 p-4 flex flex-col justify-between gap-3"
        >
          <div class="flex items-start gap-3 min-w-0">
            <div class="w-10 h-10 rounded-[22.5%] bg-white/95 p-1.5 flex items-center justify-center shrink-0 shadow-sm overflow-hidden">
              <img
                v-if="app.icon_url && !brokenIcons.has(app.slug)"
                :src="app.icon_url"
                :alt="app.title_zh || app.title"
                class="w-full h-full object-contain"
                loading="lazy"
                @error="markIconBroken(app.slug)"
              />
              <Box v-else class="w-5 h-5 text-slate-500" />
            </div>
            <div class="space-y-1 min-w-0 flex-1">
              <div class="flex items-center justify-between gap-2">
                <div class="text-sm font-semibold text-white truncate">{{ app.title_zh || app.title }}</div>
                <span v-if="app.version" class="text-[10px] font-mono text-zinc-400 shrink-0">{{ app.version }}</span>
              </div>
              <div class="text-[11px] font-mono text-zinc-500 truncate">{{ app.slug }}</div>
              <p class="text-xs text-zinc-400 line-clamp-2">{{ app.tagline_zh || app.tagline || app.category }}</p>
            </div>
          </div>

          <div class="flex items-center justify-between gap-2 pt-2 border-t border-white/6">
            <div class="text-[11px] text-zinc-400 truncate">
              {{ app.category }} · {{ app.port_map ? `:${app.port_map}` : 'no port' }}
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button type="button" class="btn-ghost btn-icon-sm" @click="openEditLocalApp(app)">
                <Pencil class="w-3.5 h-3.5" />
              </button>
              <button type="button" class="btn-ghost btn-icon-sm hover:!text-rose-400" @click="deleteLocalApp(app.slug)">
                <Trash2 class="w-3.5 h-3.5" />
              </button>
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
                rows="10"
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

    <!-- 发布到 Git 弹窗 -->
    <Teleport to="body">
      <div
        v-if="publishModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div class="fluent-popover w-full max-w-lg rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <div>
              <h3 class="text-base font-semibold text-white">{{ t('storeSettings.publishTitle') }}</h3>
              <p class="text-xs text-zinc-400 mt-0.5">{{ t('storeSettings.publishSub') }}</p>
            </div>
            <button type="button" class="btn-ghost btn-icon-sm" @click="publishModalOpen = false">✕</button>
          </div>

          <form class="space-y-3" @submit.prevent="publishToGit">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitRemoteLabel') }} *</label>
              <input
                v-model="publishForm.git_remote"
                required
                placeholder="git@github.com:user/my-mingyue-store.git"
                class="ui-input ui-input-sm font-mono"
              />
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
              <div>
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.gitBranchLabel') }}</label>
                <input v-model="publishForm.git_branch" placeholder="main" class="ui-input ui-input-sm font-mono" />
              </div>
              <div class="sm:col-span-2">
                <label class="block text-[11px] text-zinc-400 mb-1">{{ t('storeSettings.commitMsgLabel') }}</label>
                <input v-model="publishForm.message" placeholder="chore: update store index" class="ui-input ui-input-sm" />
              </div>
            </div>

            <pre
              v-if="publishOutput"
              class="rounded-xl bg-[#090c14] border border-white/10 p-3 text-[11px] font-mono text-zinc-300 max-h-40 overflow-auto whitespace-pre-wrap"
            >{{ publishOutput }}</pre>

            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="publishModalOpen = false">{{ t('common.close') }}</button>
              <button type="submit" :disabled="publishing" class="btn-primary btn-sm px-5">
                {{ publishing ? t('storeSettings.publishing') : t('storeSettings.publishConfirmBtn') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>

    <!-- 编辑商店信息弹窗 -->
    <Teleport to="body">
      <div
        v-if="editStoreModalOpen"
        class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
        @click.self="editStoreModalOpen = false"
      >
        <div class="fluent-popover w-full max-w-md rounded-2xl p-5 sm:p-6 space-y-4">
          <div class="flex items-start justify-between gap-3">
            <h3 class="text-base font-semibold text-white">编辑商店信息</h3>
            <button type="button" class="btn-ghost btn-icon-sm" @click="editStoreModalOpen = false">
              <X class="w-4 h-4" />
            </button>
          </div>
          <form class="space-y-3" @submit.prevent="saveStoreInfo">
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">商店名称 *</label>
              <input v-model="editStoreName" required class="ui-input ui-input-sm" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">商店标识（只读）</label>
              <input :value="storeId" disabled class="ui-input ui-input-sm font-mono opacity-65 cursor-not-allowed" />
            </div>
            <div>
              <label class="block text-[11px] text-zinc-400 mb-1">本地目录（只读）</label>
              <input :value="localPath" disabled class="ui-input ui-input-sm font-mono opacity-65 cursor-not-allowed" />
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t border-white/10">
              <button type="button" class="btn-ghost btn-sm" @click="editStoreModalOpen = false">{{ t('common.cancel') }}</button>
              <button type="submit" :disabled="savingStoreInfo || !editStoreName.trim()" class="btn-primary btn-sm px-5">
                {{ t('common.save') }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ArrowLeft, Box, Download, GitPullRequestArrow, Pencil, Plus, RefreshCw, Search, Trash2, UploadCloud, X } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { apiClient, extractApiError } from '@/api/client'
import { useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const toast = useToastStore()

const storeId = computed(() => String(route.params.storeId || ''))

interface LocalAppDetail {
  slug: string
  title: string
  title_zh?: string
  tagline?: string
  tagline_zh?: string
  category: string
  version?: string
  icon_url?: string
  port_map?: string
  scheme: string
  index_path: string
  compose_yaml: string
}

interface GitStatus {
  initialized: boolean
  remote_url?: string
  branch?: string
  dirty_count: number
}

const loading = ref(true)
const storeName = ref('')
const storeEnabled = ref(true)
const localPath = ref('')
const gitRemote = ref('')
const gitBranch = ref('main')
const lastIndexedAt = ref('')
const lastPulledAt = ref('')
const lastPushedAt = ref('')
const lastPublishedAt = ref('')
const gitStatus = ref<GitStatus>({ initialized: false, dirty_count: 0 })
const localApps = ref<LocalAppDetail[]>([])
const appSearchQuery = ref('')
const brokenIcons = ref<Set<string>>(new Set())

const filteredApps = computed(() => {
  const q = appSearchQuery.value.trim().toLowerCase()
  if (!q) return localApps.value
  return localApps.value.filter((a) => {
    const hay = `${a.title} ${a.title_zh ?? ''} ${a.slug} ${a.tagline ?? ''} ${a.tagline_zh ?? ''} ${a.category}`.toLowerCase()
    return hay.includes(q)
  })
})

function markIconBroken(slug: string) {
  const next = new Set(brokenIcons.value)
  next.add(slug)
  brokenIcons.value = next
}

function formatTimestamp(ts?: string): string {
  if (!ts) return '-'
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return ts
  return d.toLocaleString()
}

const editStoreModalOpen = ref(false)
const editStoreName = ref('')
const savingStoreInfo = ref(false)

function openEditStoreModal() {
  editStoreName.value = storeName.value
  editStoreModalOpen.value = true
}

async function saveStoreInfo() {
  if (!editStoreName.value.trim()) return
  savingStoreInfo.value = true
  try {
    const { data, error } = await apiClient.PUT('/api/v1/appstore/local/{storeId}/config', {
      params: { path: { storeId: storeId.value } },
      body: { name: editStoreName.value.trim() },
    })
    if (error || !data) {
      toast.error(extractApiError(error, '保存商店信息失败'))
      return
    }
    storeName.value = data.source.name
    editStoreModalOpen.value = false
    toast.success('商店信息已更新')
  } finally {
    savingStoreInfo.value = false
  }
}

const reindexing = ref(false)
const pulling = ref(false)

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

const publishModalOpen = ref(false)
const publishing = ref(false)
const publishOutput = ref('')
const publishForm = reactive({
  git_remote: '',
  git_branch: 'main',
  message: 'chore: update store index',
})

async function loadInfo() {
  const { data, error } = await apiClient.GET('/api/v1/appstore/local/{storeId}/info', {
    params: { path: { storeId: storeId.value } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Load store info failed'))
    return
  }
  storeName.value = data.source.name
  storeEnabled.value = data.source.enabled
  localPath.value = data.local_path
  gitRemote.value = data.source.git_remote || data.git.remote_url || ''
  gitBranch.value = data.source.git_branch || data.git.branch || 'main'
  lastIndexedAt.value = data.source.last_indexed_at || ''
  lastPulledAt.value = data.source.last_pulled_at || ''
  lastPushedAt.value = data.source.last_pushed_at || ''
  lastPublishedAt.value = data.source.last_published_at || ''
  gitStatus.value = data.git
}

async function loadApps() {
  const { data, error } = await apiClient.GET('/api/v1/appstore/local/{storeId}/apps', {
    params: { path: { storeId: storeId.value } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Load apps failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
}

async function reindexStore() {
  reindexing.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/reindex', {
      params: { path: { storeId: storeId.value } },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Reindex failed'))
      return
    }
    localApps.value = (data.items ?? []) as LocalAppDetail[]
    await loadInfo()
    toast.success(t('storeSettings.reindexed'))
  } finally {
    reindexing.value = false
  }
}

async function pullFromGit() {
  pulling.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/pull', {
      params: { path: { storeId: storeId.value } },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Pull failed'))
      return
    }
    gitStatus.value = data.git
    await Promise.all([loadApps(), loadInfo()])
    toast.success(t('storeSettings.pulled'))
  } finally {
    pulling.value = false
  }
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
          params: { path: { storeId: storeId.value, slug: editingSlug.value } },
          body: payload,
        })
      : await apiClient.POST('/api/v1/appstore/local/{storeId}/apps', {
          params: { path: { storeId: storeId.value } },
          body: payload,
        })
    if (res.error || !res.data) {
      toast.error(extractApiError(res.error, 'Save failed'))
      return
    }
    localApps.value = (res.data.items ?? []) as LocalAppDetail[]
    appModalOpen.value = false
    await loadInfo()
    toast.success(t('storeSettings.saved'))
  } finally {
    savingApp.value = false
  }
}

async function deleteLocalApp(slug: string) {
  const { data, error } = await apiClient.DELETE('/api/v1/appstore/local/{storeId}/apps/{slug}', {
    params: { path: { storeId: storeId.value, slug } },
  })
  if (error || !data) {
    toast.error(extractApiError(error, 'Delete failed'))
    return
  }
  localApps.value = (data.items ?? []) as LocalAppDetail[]
  await loadInfo()
}

function openPublishModal() {
  publishForm.git_remote = gitRemote.value
  publishForm.git_branch = gitBranch.value || 'main'
  publishForm.message = 'chore: update store index'
  publishOutput.value = ''
  publishModalOpen.value = true
}

async function publishToGit() {
  publishing.value = true
  try {
    const { data, error } = await apiClient.POST('/api/v1/appstore/local/{storeId}/publish', {
      params: { path: { storeId: storeId.value } },
      body: {
        git_remote: publishForm.git_remote.trim(),
        git_branch: publishForm.git_branch.trim() || 'main',
        message: publishForm.message.trim() || 'chore: update store index',
      },
    })
    if (error || !data) {
      toast.error(extractApiError(error, 'Publish failed'))
      return
    }
    publishOutput.value = data.output || ''
    gitStatus.value = data.git
    gitRemote.value = publishForm.git_remote.trim()
    gitBranch.value = publishForm.git_branch.trim() || 'main'
    await loadInfo()
    toast.success(t('storeSettings.published'))
  } finally {
    publishing.value = false
  }
}

onMounted(async () => {
  loading.value = true
  try {
    await Promise.all([loadInfo(), loadApps()])
  } finally {
    loading.value = false
  }
})
</script>
