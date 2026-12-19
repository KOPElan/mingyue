<template>
  <div ref="rootRef" class="relative w-full">
    <div class="flex items-center gap-2.5">
      <!-- 实时图标预览 -->
      <AppIcon :icon="modelValue" :accent="accent" :size="compact ? 'sm' : 'md'" class="shrink-0" />

      <!-- 可搜索自动补全输入框 -->
      <div class="relative flex-1 min-w-0">
        <Search class="w-3.5 h-3.5 text-zinc-400 absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          v-model="query"
          type="text"
          :placeholder="t('icons.pickerPlaceholder')"
          class="ui-input !pl-8 !pr-8 w-full font-mono text-xs"
          :class="compact ? 'ui-input-sm' : 'ui-input-md'"
          @focus="openDropdown"
          @input="onInput"
          @keydown.escape="dropdownOpen = false"
        />
        <button
          v-if="query"
          type="button"
          class="absolute right-2 top-1/2 -translate-y-1/2 p-1 rounded-md text-zinc-400 hover:text-white transition-colors"
          :title="t('common.cancel')"
          @click="clearQuery"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- 自动补全下拉面板 -->
    <div
      v-if="dropdownOpen"
      class="fluent-popover absolute left-0 right-0 mt-1.5 z-50 rounded-xl border border-white/12 shadow-2xl max-h-72 overflow-y-auto p-2.5 space-y-3"
    >
      <!-- 默认内置图标 -->
      <div v-if="filteredBuiltin.length > 0" class="space-y-1.5">
        <div class="px-1 text-[11px] font-medium text-zinc-400 flex items-center justify-between">
          <span>{{ t('icons.groupBuiltin') }}</span>
          <span class="text-[10px] text-zinc-500">{{ filteredBuiltin.length }}</span>
        </div>
        <div class="grid grid-cols-4 sm:grid-cols-5 gap-1.5">
          <button
            v-for="ic in filteredBuiltin"
            :key="ic.value"
            type="button"
            class="flex flex-col items-center gap-1 p-1.5 rounded-lg border transition-all cursor-pointer"
            :class="
              modelValue === ic.value
                ? 'bg-sky-500/20 border-sky-400/50 text-white'
                : 'bg-white/[0.03] hover:bg-white/10 border-transparent text-zinc-300'
            "
            :title="ic.label"
            @click="selectIcon(ic.value)"
          >
            <AppIcon :icon="ic.value" :accent="accent" size="sm" />
            <span class="text-[10px] truncate w-full text-center">{{ ic.value }}</span>
          </button>
        </div>
      </div>

      <!-- dashboard-icons 图标库 -->
      <div class="space-y-1.5">
        <div class="px-1 text-[11px] font-medium text-zinc-400 flex items-center justify-between">
          <span>{{ t('icons.groupLibrary') }}</span>
          <span v-if="loadingLib" class="text-[10px] text-sky-300">{{ t('common.loading') }}</span>
          <span v-else class="text-[10px] text-zinc-500">{{ libTotal }}</span>
        </div>

        <div v-if="libItems.length > 0" class="grid grid-cols-4 sm:grid-cols-5 gap-1.5">
          <button
            v-for="slug in libItems"
            :key="slug"
            type="button"
            class="flex flex-col items-center gap-1 p-1.5 rounded-lg border transition-all cursor-pointer"
            :class="
              modelValue === `di:${slug}`
                ? 'bg-sky-500/20 border-sky-400/50 text-white'
                : 'bg-white/[0.03] hover:bg-white/10 border-transparent text-zinc-300'
            "
            :title="slug"
            @click="selectIcon(`di:${slug}`)"
          >
            <div class="w-9 h-9 rounded-xl bg-white/8 flex items-center justify-center p-1.5">
              <img
                :src="libraryIconURL(slug)"
                :alt="slug"
                class="w-6 h-6 object-contain"
                loading="lazy"
              />
            </div>
            <span class="text-[10px] truncate w-full text-center font-mono">{{ slug }}</span>
          </button>
        </div>

        <div v-else-if="!loadingLib" class="px-2 py-3 text-center text-[11px] text-zinc-500">
          {{ libInstalled ? t('icons.noMatchLibrary') : t('icons.libraryNotSynced') }}
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Search, X } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { useI18n } from '@/i18n'
import { BUILTIN_ICONS, isLibraryIcon, libraryIconSlug, libraryIconURL } from '@/utils/icons'

const props = withDefaults(
  defineProps<{
    modelValue: string
    accent?: string
    compact?: boolean
  }>(),
  {
    accent: 'sky',
    compact: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  select: [value: string]
}>()

const { t } = useI18n()
const rootRef = ref<HTMLElement | null>(null)
const dropdownOpen = ref(false)
const query = ref(displayValue(props.modelValue))
const libItems = ref<string[]>([])
const libTotal = ref(0)
const libInstalled = ref(true)
const loadingLib = ref(false)

let debounceTimer: ReturnType<typeof setTimeout> | null = null

function displayValue(val: string): string {
  if (!val) return ''
  return isLibraryIcon(val) ? libraryIconSlug(val) : val
}

watch(
  () => props.modelValue,
  (val) => {
    if (!dropdownOpen.value) {
      query.value = displayValue(val)
    }
  },
)

const filteredBuiltin = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return BUILTIN_ICONS
  return BUILTIN_ICONS.filter(
    (ic) =>
      ic.value.toLowerCase().includes(q) ||
      ic.label.toLowerCase().includes(q) ||
      ic.keywords.toLowerCase().includes(q),
  )
})

async function fetchLibraryIcons(searchText: string) {
  loadingLib.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/icons/list', {
      params: { query: { q: searchText.trim(), limit: 40 } },
    })
    if (data) {
      libItems.value = data.items ?? []
      libTotal.value = data.total ?? 0
      if (!searchText.trim()) {
        libInstalled.value = (data.total ?? 0) > 0
      }
    }
  } finally {
    loadingLib.value = false
  }
}

function openDropdown() {
  dropdownOpen.value = true
  void fetchLibraryIcons(query.value === displayValue(props.modelValue) ? '' : query.value)
}

function onInput() {
  dropdownOpen.value = true
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    void fetchLibraryIcons(query.value)
  }, 160)
}

function clearQuery() {
  query.value = ''
  dropdownOpen.value = true
  void fetchLibraryIcons('')
}

function selectIcon(val: string) {
  emit('update:modelValue', val)
  emit('select', val)
  query.value = displayValue(val)
  dropdownOpen.value = false
}

function onClickOutside(ev: MouseEvent) {
  if (!dropdownOpen.value) return
  if (rootRef.value && !rootRef.value.contains(ev.target as Node)) {
    dropdownOpen.value = false
    query.value = displayValue(props.modelValue)
  }
}

onMounted(() => {
  document.addEventListener('mousedown', onClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onClickOutside)
  if (debounceTimer) clearTimeout(debounceTimer)
})
</script>
