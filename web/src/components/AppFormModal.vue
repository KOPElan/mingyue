<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="ui-modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-4"
      @click.self="$emit('close')"
    >
      <form
        class="fluent-popover w-full max-w-lg max-h-[90dvh] overflow-y-auto rounded-2xl p-5 sm:p-6 space-y-4"
        @submit.prevent="handleSubmit"
      >
        <div class="flex items-center justify-between">
          <h3 class="text-lg font-semibold text-white">
            {{ editingApp ? t('appForm.editTitle') : t('appForm.createTitle') }}
          </h3>
          <button type="button" class="btn-ghost btn-icon-sm" :aria-label="t('common.close')" @click="$emit('close')">
            <X class="w-4 h-4" />
          </button>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.name') }}</label>
            <input
              v-model="form.title"
              required
              :placeholder="t('appForm.namePlaceholder')"
              class="ui-input ui-input-md"
            />
          </div>
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.category') }}</label>
            <input
              v-model="form.category"
              list="mingyue-app-categories"
              :placeholder="t('appForm.categoryPlaceholder')"
              class="ui-input ui-input-md"
            />
            <datalist id="mingyue-app-categories">
              <option v-for="cat in existingCategories" :key="cat" :value="cat" />
            </datalist>
          </div>
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.url') }}</label>
          <input
            v-model="form.url"
            required
            placeholder="http://192.168.100.200:8096 or /apps/files"
            class="ui-input ui-input-md font-mono"
          />
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.subtitle') }}</label>
          <input
            v-model="form.subtitle"
            :placeholder="t('appForm.subtitlePlaceholder')"
            class="ui-input ui-input-md"
          />
        </div>

        <div>
          <label class="block text-xs text-zinc-400 mb-1.5">{{ t('appForm.icon') }}</label>
          <IconPicker v-model="form.icon" :accent="form.accent" />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.accent') }}</label>
            <select v-model="form.accent" class="ui-select">
              <option v-for="opt in accentOptions" :key="opt.value" :value="opt.value">
                {{ opt.label }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.openMode') }}</label>
            <select v-model="form.open_mode" class="ui-select">
              <option value="new_tab">{{ t('appForm.openNewTab') }}</option>
              <option value="same_tab">{{ t('appForm.openSameTab') }}</option>
              <option value="workspace">{{ t('appForm.openWorkspace') }}</option>
            </select>
          </div>
        </div>

        <div class="flex items-center justify-between pt-1">
          <label class="inline-flex items-center gap-2 text-sm text-zinc-300 cursor-pointer">
            <input v-model="form.is_dock" type="checkbox" class="ui-checkbox" />
            <span>{{ t('appForm.pinDock') }}</span>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2.5 pt-3 border-t border-[var(--canvas-border)]">
          <button type="button" class="btn-ghost" @click="$emit('close')">
            {{ t('common.cancel') }}
          </button>
          <button type="submit" :disabled="submitting" class="btn-primary px-5">
            {{ submitting ? t('common.saving') : t('appForm.saveBtn') }}
          </button>
        </div>
      </form>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { X } from 'lucide-vue-next'
import type { PortalApp, PortalAppInput } from '@/api/client'
import IconPicker from '@/components/IconPicker.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import {
  BUILTIN_ACCENT_OPTIONS,
  LIBRARY_ACCENT_OPTIONS,
  isLibraryIcon,
  normalizeAccentForIcon,
} from '@/utils/icons'

const { t } = useI18n()
const portal = usePortalStore()

const existingCategories = computed(() => {
  const seen = new Set<string>()
  const list: string[] = []
  for (const a of portal.apps) {
    const c = (a.category || '').trim()
    if (c && !seen.has(c)) {
      seen.add(c)
      list.push(c)
    }
  }
  return list
})

const props = defineProps<{
  open: boolean
  editingApp: PortalApp | null
}>()

const emit = defineEmits<{
  close: []
  save: [payload: PortalAppInput]
}>()

const submitting = ref(false)

const form = reactive<PortalAppInput>({
  title: '',
  subtitle: '',
  url: '',
  icon: 'globe',
  accent: 'sky',
  category: '常用服务',
  open_mode: 'new_tab',
  is_dock: false,
  sort_order: 100,
})

const accentOptions = computed(() =>
  isLibraryIcon(form.icon) ? LIBRARY_ACCENT_OPTIONS : BUILTIN_ACCENT_OPTIONS,
)

watch(
  () => form.icon,
  (icon) => {
    form.accent = normalizeAccentForIcon(icon, form.accent)
  },
)

watch(
  () => [props.open, props.editingApp] as const,
  ([isOpen, app]) => {
    if (!isOpen) return
    if (app) {
      form.title = app.title
      form.subtitle = app.subtitle
      form.url = app.url
      form.icon = app.icon
      form.accent = app.accent
      form.category = app.category
      form.open_mode = app.open_mode
      form.is_dock = app.is_dock
      form.sort_order = app.sort_order
    } else {
      form.title = ''
      form.subtitle = ''
      form.url = 'http://'
      form.icon = 'globe'
      form.accent = 'sky'
      form.category = '常用服务'
      form.open_mode = 'new_tab'
      form.is_dock = false
      form.sort_order = 100
    }
  },
  { immediate: true },
)

function handleSubmit() {
  emit('save', { ...form })
}
</script>
