<template>
  <MyPathInput
    v-input-options="{ required, inputClass, size }"
    :model-value="modelValue"
    :placeholder="placeholder"
    :disabled="disabled"
    :fetch-suggestions="fetchSuggestions"
    @update:model-value="emit('update:modelValue', $event)"
  />
</template>

<script setup lang="ts">
import type { Directive } from 'vue'
import { MyPathInput, type MyPathSuggestion } from '@mingyue-ui/vue'
import { apiClient } from '@/api/client'

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    required?: boolean
    disabled?: boolean
    size?: 'sm' | 'md'
    inputClass?: string
    mode?: 'dir' | 'all'
  }>(),
  {
    placeholder: '/path/to/dir',
    required: false,
    disabled: false,
    size: 'md',
    inputClass: '',
    mode: 'dir',
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

// @mingyue-ui/vue 0.2.0 forwards attributes to the wrapper, not the native input.
// Apply validation and sizing to the field until MyPathInput supports them directly.
const vInputOptions: Directive<HTMLElement, Pick<typeof props, 'required' | 'inputClass' | 'size'>> =
  (el, { value, oldValue }) => {
    const input = el.querySelector('input')
    if (!input) return
    input.required = value.required
    input.dataset.size = value.size
    input.classList.remove(...(oldValue?.inputClass ?? '').split(/\s+/).filter(Boolean))
    input.classList.add(...value.inputClass.split(/\s+/).filter(Boolean))
  }

let cachedRoots: MyPathSuggestion[] | null = null

async function loadQuickRoots(): Promise<MyPathSuggestion[]> {
  if (cachedRoots) return cachedRoots
  try {
    const { data } = await apiClient.GET('/api/v1/files/roots')
    const roots: MyPathSuggestion[] = []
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

async function fetchSuggestions(raw: string): Promise<MyPathSuggestion[]> {
  const trimmed = raw.trim()
  const items: MyPathSuggestion[] = []

  if (!trimmed || trimmed === '/') {
    const roots = await loadQuickRoots()
    items.push(...roots)
  }

  const { parent, prefix } = splitPath(trimmed)
  if (parent) {
    try {
      const { data } = await apiClient.GET('/api/v1/files/list', {
        params: { query: { path: parent } },
      })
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

  return items
}
</script>
