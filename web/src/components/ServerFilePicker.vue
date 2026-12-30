<template>
  <MyModal :open="true" :title="t('files.pickServerFiles')" :close-label="t('common.close')"
    width="38rem" :z-index="80" @update:open="emit('close')">
    <div class="min-w-0 space-y-2 text-sm">
      <div class="flex items-center gap-2">
        <MyButton type="button" variant="secondary" size="icon-sm" :aria-label="t('files.parentDir')"
          :disabled="!parent || parent === current || loading" @click="browse(parent)">
          <ArrowUp class="size-4" />
        </MyButton>
        <code class="min-w-0 flex-1 overflow-x-auto whitespace-nowrap text-xs" dir="auto" :title="current">{{ current }}</code>
        <MyButton type="button" variant="ghost" size="icon-sm" :aria-label="t('common.refresh')"
          :disabled="loading" @click="browse(current)">
          <RefreshCw class="size-3.5" />
        </MyButton>
      </div>
      <nav v-if="home || roots.length" class="flex flex-wrap gap-1.5 max-h-20 overflow-y-auto" :aria-label="t('files.quickRoots')">
        <MyButton v-if="home" type="button" variant="secondary" size="xs" :title="home" @click="browse(home)">
          <House class="size-3.5" />{{ t('files.homeDir') }}
        </MyButton>
        <MyButton v-for="root in roots" :key="root.path" type="button" variant="secondary" size="xs"
          class="max-w-full" :title="root.path" @click="browse(root.path)">
          <span class="truncate">{{ root.name }}</span>
        </MyButton>
      </nav>
      <MyInput v-model="filter" type="search" class="w-full" :placeholder="t('files.filterPlaceholder')"
        :aria-label="t('files.filterPlaceholder')" :disabled="loading" />
      <div :key="current + ':' + page" class="my-panel h-[clamp(9rem,36dvh,22rem)] overflow-y-auto rounded-xl p-1">
        <p v-if="loading" class="p-4 text-muted text-center" role="status">{{ t('files.readingDir') }}</p>
        <div v-else-if="error" class="p-4 space-y-3 text-center">
          <p class="text-warning break-words" role="alert">{{ error }}</p>
          <MyButton v-if="previous && previous !== current" type="button" variant="secondary" size="sm"
            :title="previous" @click="browse(previous)">{{ t('common.back') }}</MyButton>
        </div>
        <p v-else-if="!filtered.length" class="p-4 text-muted text-center" role="status">{{ t('files.noEntries') }}</p>
        <template v-for="entry in visible" v-else :key="entry.path">
          <button v-if="entry.is_dir && !entry.is_symlink" type="button" :title="entry.name" @click="browse(entry.path)"
            class="flex items-center w-full gap-2 px-3 py-2.5 rounded-lg text-left hover:bg-[var(--my-canvas-row-hover)]">
            <Folder class="size-4 shrink-0 text-amber-400" />
            <span class="flex-1 truncate">{{ entry.name }}</span>
            <ChevronRight class="size-3.5 text-muted" />
          </button>
          <label v-else class="flex items-center gap-2 px-3 py-2.5 rounded-lg"
            :class="disabled(entry) ? 'opacity-50' : 'cursor-pointer hover:bg-[var(--my-canvas-row-hover)]'"
            :title="isRegularServerFile(entry) ? entry.name : t('files.agentRegularOnly')">
            <input type="checkbox" class="my-checkbox shrink-0" :checked="selected.has(entry.path) || excluded.includes(entry.path)"
              :disabled="disabled(entry)" :aria-label="t('files.selectFile', { name: entry.name })" @change="toggle(entry)" />
            <span class="flex-1 truncate">{{ entry.name }}</span>
            <span class="text-xs text-muted">{{ entry.is_symlink ? t('files.symlink') : formatBytes(entry.size) }}</span>
          </label>
        </template>
      </div>
      <MyPagination v-if="filtered.length > pageSize" v-model:page="page" :page-size="pageSize" :total="filtered.length"
        :sibling-count="0" :show-total="false" :aria-label="t('files.pagination')" />
      <p v-if="hint" class="text-xs text-muted leading-relaxed">{{ hint }}</p>
      <div class="flex items-center gap-2 text-xs text-muted">
        <span role="status">{{ t('files.selectedCount', { count: selected.size }) }} / {{ limit }}</span>
        <MyButton v-if="selected.size" type="button" size="xs" variant="ghost" @click="selected.clear()">
          {{ t('files.clearSelect') }}
        </MyButton>
      </div>
    </div>
    <template #footer>
      <MyButton type="button" variant="secondary" size="sm" @click="emit('close')">{{ t('common.cancel') }}</MyButton>
      <MyButton type="button" variant="primary" size="sm" :disabled="!canAdd" @click="add">
        {{ confirmLabel || t('files.addSelection', { count: selected.size }) }}
      </MyButton>
    </template>
  </MyModal>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { MyButton, MyInput, MyModal, MyPagination } from '@mingyue-ui/vue'
import { ArrowUp, ChevronRight, Folder, House, RefreshCw } from 'lucide-vue-next'
import { actionError, apiClient, type FileEntry, type QuickRoot } from '@/api/client'
import { useI18n } from '@/i18n'
import { isRegularServerFile } from '@/utils/serverFiles'
import { formatBytes } from '@/utils/format'

const props = defineProps<{ initialDir?: string; excluded: string[]; limit: number; hint?: string; confirmLabel?: string }>()
const emit = defineEmits<{ select: [files: FileEntry[]]; close: [] }>()
const { t } = useI18n()
const home = ref('')
const roots = shallowRef<QuickRoot[]>([])
const current = ref(props.initialDir ?? '')
const previous = ref('')
const parent = ref('')
const entries = shallowRef<FileEntry[]>([])
const selected = reactive(new Map<string, FileEntry>())
const filter = ref('')
const page = ref(1)
const pageSize = 100
const filtered = computed(() => {
  const term = filter.value.trim().toLowerCase()
  return term ? entries.value.filter(e => e.name.toLowerCase().includes(term)) : entries.value
})
const visible = computed(() => filtered.value.slice((page.value - 1) * pageSize, page.value * pageSize))
watch(filter, () => { page.value = 1 })

const loading = ref(false)
const error = ref('')
let request: AbortController | undefined

async function browse(path: string) {
  request?.abort()
  request = new AbortController()
  const { signal } = request
  loading.value = true
  error.value = ''
  entries.value = []
  current.value = path
  parent.value = ''
  filter.value = ''
  page.value = 1
  try {
    if (!home.value) {
      const result = await apiClient.GET('/api/v1/files/roots', { signal })
      if (signal.aborted) return
      if (!result.data) throw result.error
      home.value = result.data.default_home
      roots.value = (result.data.quick_roots ?? []).filter(root => root.path && root.path !== home.value)
      current.value ||= home.value
    }
    const result = await apiClient.GET('/api/v1/files/list', {
      params: { query: { path: current.value } }, signal,
    })
    if (signal.aborted) return
    if (!result.data) throw result.error
    previous.value = result.data.path
    current.value = result.data.path
    parent.value = result.data.parent
    entries.value = result.data.entries ?? []
  } catch (reason) {
    if (!signal.aborted) error.value = actionError(reason, t('files.readFailed'))
  } finally {
    if (!signal.aborted) loading.value = false
  }
}

function disabled(file: FileEntry) {
  return !isRegularServerFile(file) || props.excluded.includes(file.path) ||
    (!selected.has(file.path) && selected.size >= props.limit)
}

function toggle(file: FileEntry) {
  if (disabled(file)) return
  if (!selected.delete(file.path)) selected.set(file.path, file)
}

const canAdd = computed(() => selected.size > 0 && selected.size <= props.limit &&
  !props.excluded.some(path => selected.has(path)))

function add() {
  if (canAdd.value) emit('select', [...selected.values()])
}

onMounted(() => browse(current.value))
onBeforeUnmount(() => request?.abort())
</script>
