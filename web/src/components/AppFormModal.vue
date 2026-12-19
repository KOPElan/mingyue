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
          <button type="button" class="btn-ghost btn-icon-sm" @click="$emit('close')">
            ✕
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
              :placeholder="t('appForm.categoryPlaceholder')"
              class="ui-input ui-input-md"
            />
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

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3.5">
          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.icon') }}</label>
            <select v-model="form.icon" class="ui-select">
              <option v-for="ic in iconOptions" :key="ic.value" :value="ic.value">
                {{ ic.label }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-xs text-zinc-400 mb-1">{{ t('appForm.accent') }}</label>
            <select v-model="form.accent" class="ui-select">
              <option value="sky">Sky</option>
              <option value="indigo">Indigo</option>
              <option value="cyan">Cyan</option>
              <option value="teal">Teal</option>
              <option value="violet">Violet</option>
              <option value="emerald">Emerald</option>
              <option value="amber">Amber</option>
              <option value="rose">Rose</option>
              <option value="obsidian">Obsidian</option>
              <option value="slate">Slate</option>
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
            <input v-model="form.is_dock" type="checkbox" class="rounded accent-blue-500 w-4 h-4" />
            <span>{{ t('appForm.pinDock') }}</span>
          </label>

          <div class="flex items-center gap-2">
            <span class="text-xs text-zinc-500">{{ t('appForm.sortOrder') }}</span>
            <input
              v-model.number="form.sort_order"
              type="number"
              class="ui-input !w-20"
            />
          </div>
        </div>

        <div class="flex items-center justify-end gap-2.5 pt-3 border-t border-white/10">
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
import { reactive, ref, watch } from 'vue'
import type { PortalApp, PortalAppInput } from '@/api/client'
import { useI18n } from '@/i18n'

const { t } = useI18n()

const props = defineProps<{
  open: boolean
  editingApp: PortalApp | null
}>()

const emit = defineEmits<{
  close: []
  save: [payload: PortalAppInput]
}>()

const submitting = ref(false)

const iconOptions = [
  { value: 'globe', label: '网页服务 (Globe)' },
  { value: 'tv', label: '影音媒体 (TV)' },
  { value: 'server', label: '服务器 (Server)' },
  { value: 'box', label: '容器服务 (Box)' },
  { value: 'folder-open', label: '文件目录 (Folder)' },
  { value: 'hard-drive', label: '磁盘管理 (Drive)' },
  { value: 'share-2', label: '共享管理 (Share)' },
  { value: 'send', label: '快传通信 (Send)' },
  { value: 'shield-check', label: '安全守护 (Shield)' },
  { value: 'terminal', label: '终端工具 (Terminal)' },
  { value: 'activity', label: '运维监控 (Activity)' },
  { value: 'clock', label: '计划任务 (Clock)' },
  { value: 'database', label: '数据库 (Database)' },
  { value: 'cloud', label: '私有云 (Cloud)' },
  { value: 'code', label: '开发工具 (Code)' },
  { value: 'film', label: '电影库 (Film)' },
  { value: 'music', label: '音乐库 (Music)' },
  { value: 'settings', label: '系统设置 (Settings)' },
]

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
