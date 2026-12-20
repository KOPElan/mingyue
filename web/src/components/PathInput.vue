<template>
  <div ref="rootRef" class="relative w-full">
    <input
      :value="modelValue"
      type="text"
      autocomplete="off"
      spellcheck="false"
      :placeholder="placeholder"
      :required="required"
      :disabled="disabled"
      :class="['ui-input font-mono w-full', inputClass]"
      @input="onInput"
      @focus="onFocus"
      @blur="onBlur"
      @keydown="onKeydown"
    />

    <div
      v-if="open && suggestions.length > 0"
      class="fluent-popover absolute left-0 right-0 mt-1.5 max-h-56 overflow-y-auto rounded-xl py-1 z-50 border border-white/12 shadow-xl"
    >
      <button
        v-for="(item, idx) in suggestions"
        :key="item.path"
        type="button"
        class="w-full px-3 py-1.5 flex items-center justify-between gap-2 text-left text-xs transition-colors cursor-pointer"
        :class="idx === activeIndex ? 'bg-white/15 text-white' : 'text-zinc-300 hover:bg-white/10 hover:text-white'"
        @mousedown.prevent="selectSuggestion(item)"
      >
        <span class="flex items-center gap-2 min-w-0">
          <Folder v-if="item.isDir" class="w-3.5 h-3.5 text-amber-300 shrink-0" />
          <FileText v-else class="w-3.5 h-3.5 text-zinc-400 shrink-0" />
          <span class="font-mono truncate">{{ item.label }}</span>
        </span>
        <span v-if="item.hint" class="text-[10px] text-zinc-400 shrink-0 truncate max-w-[110px]">
          {{ item.hint }}
        </span>
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { FileText, Folder } from 'lucide-vue-next'
import { apiClient } from '@/api/client'

interface SuggestionItem {
  label: string
  path: string
  isDir: boolean
  hint?: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    required?: boolean
    disabled?: boolean
    inputClass?: string
    mode?: 'dir' | 'all'
  }>(),
  {
    placeholder: '/path/to/dir',
    required: false,
    disabled: false,
    inputClass: '',
    mode: 'dir',
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const rootRef = ref<HTMLElement | null>(null)
const open = ref(false)
const activeIndex = ref(-1)
const suggestions = ref<SuggestionItem[]>([])

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let requestSeq = 0
let cachedRoots: SuggestionItem[] | null = null

async function loadQuickRoots(): Promise<SuggestionItem[]> {
  if (cachedRoots) return cachedRoots
  try {
    const { data } = await apiClient.GET('/api/v1/files/roots')
    const roots: SuggestionItem[] = []
    if (data?.default_home) {
      roots.push({
        label: data.default_home,
        path: data.default_home,
        isDir: true,
        hint: 'Home',
      })
    }
    for (const r of data?.quick_roots ?? []) {
      if (!r.path || roots.some((x) => x.path === r.path)) continue
      roots.push({
        label: r.path,
        path: r.path,
        isDir: true,
        hint: r.name,
      })
    }
    cachedRoots = roots
    return roots
  } catch {
    return []
  }
}

function splitPath(raw: string): { parent: string; prefix: string } {
  const val = raw.trim()
  if (!val) return { parent: '', prefix: '' }
  if (val.endsWith('/')) {
    return { parent: val === '/' ? '/' : val.replace(/\/+$/, ''), prefix: '' }
  }
  const idx = val.lastIndexOf('/')
  if (idx < 0) {
    return { parent: '/', prefix: val }
  }
  if (idx === 0) {
    return { parent: '/', prefix: val.slice(1) }
  }
  return { parent: val.slice(0, idx), prefix: val.slice(idx + 1) }
}

async function fetchSuggestions(raw: string) {
  const seq = ++requestSeq
  const trimmed = raw.trim()
  const items: SuggestionItem[] = []

  if (!trimmed || trimmed === '/') {
    const roots = await loadQuickRoots()
    if (seq !== requestSeq) return
    items.push(...roots)
  }

  const { parent, prefix } = splitPath(trimmed)
  if (parent) {
    try {
      const { data } = await apiClient.GET('/api/v1/files/list', {
        params: { query: { path: parent } },
      })
      if (seq !== requestSeq) return
      const lowerPrefix = prefix.toLowerCase()
      for (const entry of data?.entries ?? []) {
        if (props.mode === 'dir' && !entry.is_dir) continue
        if (lowerPrefix && !entry.name.toLowerCase().startsWith(lowerPrefix)) continue
        if (items.some((x) => x.path === entry.path)) continue
        items.push({
          label: entry.path,
          path: entry.path,
          isDir: entry.is_dir,
        })
        if (items.length >= 24) break
      }
    } catch {
      // 无权限或目录不存在时静默回退，允许用户自由输入
    }
  }

  if (seq !== requestSeq) return
  suggestions.value = items
  activeIndex.value = items.length > 0 ? 0 : -1
}

function scheduleFetch(val: string) {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    void fetchSuggestions(val)
  }, 150)
}

function onInput(e: Event) {
  const val = (e.target as HTMLInputElement).value
  emit('update:modelValue', val)
  open.value = true
  scheduleFetch(val)
}

function onFocus() {
  if (props.disabled) return
  open.value = true
  void fetchSuggestions(props.modelValue)
}

function onBlur() {
  setTimeout(() => {
    open.value = false
  }, 120)
}

function selectSuggestion(item: SuggestionItem) {
  const next = item.isDir && item.path !== '/' && !item.path.endsWith('/') ? `${item.path}/` : item.path
  emit('update:modelValue', next)
  if (item.isDir) {
    open.value = true
    void fetchSuggestions(next)
  } else {
    open.value = false
  }
}

function onKeydown(e: KeyboardEvent) {
  if (!open.value || suggestions.value.length === 0) return
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    activeIndex.value = (activeIndex.value + 1) % suggestions.value.length
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    activeIndex.value = (activeIndex.value - 1 + suggestions.value.length) % suggestions.value.length
  } else if (e.key === 'Tab' || e.key === 'Enter') {
    const chosen = suggestions.value[activeIndex.value]
    if (chosen) {
      e.preventDefault()
      selectSuggestion(chosen)
    }
  } else if (e.key === 'Escape') {
    e.preventDefault()
    open.value = false
  }
}

onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
