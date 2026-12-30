<template>
  <WidgetFrame :widget="widget" :title="t('app.files.title')" :icon="FolderOpen" @open="openFolder()">
    <div class="flex min-w-0 shrink-0 items-center gap-1 border-b border-[var(--my-canvas-border)] px-2 py-1">
      <MyButton size="icon-sm" variant="ghost" :title="t('files.parentDir')" :aria-label="t('files.parentDir')"
        :disabled="!listing?.parent" @click="listing?.parent && browse(listing.parent)">
        <ArrowUp class="size-4" />
      </MyButton>
      <code class="min-w-0 flex-1 truncate text-left text-xs" dir="rtl" :title="current">
        <bdi dir="auto">{{ current || t('files.homeDir') }}</bdi>
      </code>
      <MyButton size="icon-sm" variant="ghost" :title="t('common.refresh')" :aria-label="t('common.refresh')"
        :disabled="loading" @click="browse(current)">
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': loading }" />
      </MyButton>
    </div>
    <div :key="current + ':' + page" class="min-h-0 min-w-0 overflow-y-auto overscroll-contain p-1.5 text-xs">
      <p v-if="loading" role="status" class="p-4 text-center text-muted">{{ t('files.readingDir') }}</p>
      <div v-else-if="error" class="space-y-2 p-3 text-center">
        <p class="break-words text-warning" role="alert">{{ error }}</p>
        <MyButton v-if="current !== widget.target" size="xs" :title="widget.target" @click="browse(widget.target)">
          {{ t('common.back') }}
        </MyButton>
        <MyButton v-else-if="current" size="xs" @click="browse('')">
          <House class="size-3.5" />{{ t('files.homeDir') }}
        </MyButton>
      </div>
      <p v-else-if="!entries.length" role="status" class="p-4 text-center text-muted">{{ t('widget.filesEmpty') }}</p>
      <ul v-else>
        <li v-for="item in visible" :key="item.path"
          class="flex min-w-0 items-center rounded-lg px-1 hover:bg-[var(--my-canvas-row-hover)]">
          <button type="button" class="flex min-w-0 flex-1 items-center gap-2 rounded-lg px-1.5 py-2 text-left disabled:text-muted"
            :title="item.name" :disabled="!item.is_dir && !isAgentSourceFile(item)"
            @click="item.is_dir ? browse(item.path) : openFile(item)">
            <Folder v-if="item.is_dir" class="size-4 shrink-0 fill-amber-400/25 text-amber-400" />
            <FileText v-else class="size-4 shrink-0 text-muted" />
            <span class="min-w-0 truncate" dir="auto">{{ item.name }}</span>
            <span v-if="item.is_symlink" class="shrink-0 text-muted">{{ t('files.symlink') }}</span>
          </button>
          <MyButton v-if="item.is_dir" size="icon-sm" variant="ghost"
            :aria-label="t('widget.filesOpen', { name: item.name })" :title="t('widget.filesOpen', { name: item.name })"
            @click="openFolder(item.path)">
            <ExternalLink class="size-3.5 text-muted" />
          </MyButton>
          <template v-else-if="isAgentSourceFile(item)">
            <MyButton size="icon-sm" variant="ghost" :title="t('agents.delegate')" aria-haspopup="dialog"
              :aria-label="t('agents.delegate') + ' · ' + item.name" @click="openFileTask([item], current)">
              <Bot class="size-4" />
            </MyButton>
            <a class="my-btn" data-size="icon-sm" data-variant="ghost"
              :href="'/api/v1/files/raw?download=1&path=' + encodeURIComponent(item.path)"
              :title="t('files.downloadOriginal')" :aria-label="t('common.download') + ' · ' + item.name">
              <Download class="size-3.5" />
            </a>
          </template>
        </li>
      </ul>
    </div>
    <MyPagination v-if="entries.length > pageSize" v-model:page="page" :page-size="pageSize" :total="entries.length"
      :sibling-count="0" :show-total="false" :aria-label="t('files.pagination')" class="mt-auto shrink-0 justify-center pb-1.5" />
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { useRouter } from 'vue-router'
import { MyButton, MyPagination } from '@mingyue-ui/vue'
import { ArrowUp, Bot, Download, ExternalLink, FileText, Folder, FolderOpen, House, RefreshCw } from 'lucide-vue-next'
import { actionError, apiClient, type FileEntry, type Schemas } from '@/api/client'
import { useI18n } from '@/i18n'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useWidgetStore, type WidgetInstance } from '@/stores/widgets'
import { isAgentSourceFile } from '@/utils/agentTasks'
import WidgetFrame from './WidgetFrame.vue'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const widgets = useWidgetStore()
const { openFileTask } = useAgentTask()

const current = ref(props.widget.target)
const listing = shallowRef<Schemas['FileListOutputBody']>()
const error = ref('')
const loading = computed(() => !listing.value && !error.value)
const entries = computed(() => listing.value?.entries ?? [])
const page = ref(1)
const pageSize = 20
const visible = computed(() => entries.value.slice((page.value - 1) * pageSize, page.value * pageSize))
let request: AbortController | undefined

function openFolder(dir = props.widget.target || '~') {
  portal.openFilesAt({ dir }, router)
}

function openFile(file: FileEntry) {
  portal.openFilesAt({ dir: current.value, filePath: file.path }, router)
}

async function browse(path: string) {
  request?.abort()
  request = new AbortController()
  const { signal } = request
  const owner = widgets.account
  current.value = path
  listing.value = undefined
  error.value = ''
  page.value = 1
  try {
    const result = await apiClient.GET('/api/v1/files/list', { params: { query: { path } }, signal, cache: 'no-store' })
    if (signal.aborted || widgets.account !== owner) return
    if (!result.data) throw result.error
    listing.value = result.data
    current.value = result.data.path
    // Persist only a successfully opened directory, never an inaccessible child.
    if (props.widget.target !== current.value) widgets.setTarget('files', current.value)
  } catch (reason) {
    if (!signal.aborted && widgets.account === owner) error.value = actionError(reason, t('files.readFailed'))
  }
}

watch([() => props.widget.target, () => props.widget.collapsed], ([target, collapsed]) => {
  if (collapsed) request?.abort()
  else if (listing.value?.path !== target) void browse(target)
}, { immediate: true, flush: 'sync' })
onBeforeUnmount(() => request?.abort())
</script>
