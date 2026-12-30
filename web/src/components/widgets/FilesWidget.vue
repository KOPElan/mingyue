<template>
  <WidgetFrame :widget="widget" @open="openFolder()">
    <div class="flex min-w-0 shrink-0 items-center gap-1 border-b border-[var(--my-canvas-border)] px-2 py-1">
      <MyButton size="icon-sm" variant="ghost" :title="t('files.parentDir')" :aria-label="t('files.parentDir')"
        :disabled="!parentPath" @click="parentPath && browse(parentPath)">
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
            :title="item.name" :disabled="!item.is_dir && !isRegularServerFile(item)"
            @click="item.is_dir ? browse(item.path) : openFile(item)">
            <FileEntryIcon :item="item" :size="16" />
            <span class="min-w-0 truncate" dir="auto">{{ item.name }}</span>
            <span v-if="item.is_symlink" class="shrink-0 text-muted">{{ t('files.symlink') }}</span>
          </button>
          <MyButton v-if="item.is_dir" size="icon-sm" variant="ghost"
            :aria-label="t('widget.filesOpen', { name: item.name })" :title="t('widget.filesOpen', { name: item.name })"
            @click="openFolder(item.path)">
            <ExternalLink class="size-3.5 text-muted" />
          </MyButton>
          <template v-else-if="isRegularServerFile(item)">
            <MyButton size="icon-sm" variant="ghost" :title="t('agents.delegate')" aria-haspopup="dialog"
              :aria-label="t('agents.delegate') + ' · ' + item.name" @click="openFileTask([item], current)">
              <Bot class="size-4" />
            </MyButton>
            <a class="my-btn" data-size="icon-sm" data-variant="ghost"
              :href="rawUrl(item.path, true)"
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
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { MyButton, MyPagination } from '@mingyue-ui/vue'
import { ArrowUp, Bot, Download, ExternalLink, House, RefreshCw } from 'lucide-vue-next'
import type { FileEntry } from '@/api/client'
import FileEntryIcon from '@/components/FileEntryIcon.vue'
import { rawUrl, useFileDirectory } from '@/composables/useFileDirectory'
import { useI18n } from '@/i18n'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import type { WidgetInstance } from '@/stores/widgets'
import { useWidget } from '@/widgets/useWidget'
import { isRegularServerFile } from '@/utils/serverFiles'
import WidgetFrame from './WidgetFrame.vue'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const router = useRouter()
const portal = usePortalStore()
const { setTarget } = useWidget('files')
const { openFileTask } = useAgentTask()

const current = ref(props.widget.target)
const listing = useFileDirectory()
const { currentPath, parentPath, entries, errorMsg: error, loading } = listing
const page = ref(1)
const pageSize = 20
const visible = computed(() => entries.value.slice((page.value - 1) * pageSize, page.value * pageSize))

function openFolder(dir = props.widget.target || '~') {
  portal.openFilesAt({ dir }, router)
}

function openFile(file: FileEntry) {
  portal.openFilesAt({ dir: current.value, filePath: file.path }, router)
}

async function browse(path: string) {
  current.value = path
  page.value = 1
  const result = await listing.load(path)
  if (!result || result.signal.aborted) return
  current.value = result.path
  // Persist only a successfully opened directory, never an inaccessible child.
  if (props.widget.target !== result.path) setTarget(result.path)
}

watch([() => props.widget.target, () => props.widget.collapsed, () => props.widget], ([target, collapsed]) => {
  if (collapsed) listing.cancel()
  else if (!currentPath.value || currentPath.value !== target) void browse(target)
}, { immediate: true, flush: 'sync' })
</script>
