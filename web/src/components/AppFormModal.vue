<template>
  <MyModal
    :open="open"
    :title="editingApp ? t('appForm.editTitle') : t('appForm.createTitle')"
    :close-label="t('common.close')"
    width="32rem"
    @update:open="!$event && emit('close')"
  >
    <form :id="formId" class="space-y-4" @submit.prevent="handleSubmit">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <MyFormField :for-id="`${formId}-name`" :label="t('appForm.name')" required>
          <MyInput
            :id="`${formId}-name`"
            v-model="form.title"
            data-my-autofocus
            required
            :placeholder="t('appForm.namePlaceholder')"
          />
        </MyFormField>
        <MyFormField :for-id="`${formId}-category`" :label="t('appForm.category')">
          <MyInput
            :id="`${formId}-category`"
            v-model="form.category"
            :list="`${formId}-categories`"
            :placeholder="t('appForm.categoryPlaceholder')"
          />
          <datalist :id="`${formId}-categories`">
            <option v-for="cat in existingCategories" :key="cat" :value="cat" />
          </datalist>
        </MyFormField>
      </div>

      <MyFormField :for-id="`${formId}-url`" :label="t('appForm.url')" required>
        <MyInput
          :id="`${formId}-url`"
          v-model="form.url"
          required
          placeholder="http://192.168.100.200:8096 or /apps/files"
          class="font-mono"
        />
      </MyFormField>

      <MyFormField :for-id="`${formId}-subtitle`" :label="t('appForm.subtitle')">
        <MyInput
          :id="`${formId}-subtitle`"
          v-model="form.subtitle"
          :placeholder="t('appForm.subtitlePlaceholder')"
        />
      </MyFormField>

      <div>
        <label class="block text-xs text-zinc-400 mb-1.5">{{ t('appForm.icon') }}</label>
        <IconPicker v-model="form.icon" :accent="form.accent" />
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        <MyFormField :for-id="`${formId}-accent`" :label="t('appForm.accent')">
          <MySelect :id="`${formId}-accent`" v-model="form.accent">
            <option v-for="opt in accentOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </MySelect>
        </MyFormField>

        <MyFormField :for-id="`${formId}-openMode`" :label="t('appForm.openMode')">
          <MySelect :id="`${formId}-openMode`" v-model="form.open_mode">
            <option value="new_tab">{{ t('appForm.openNewTab') }}</option>
            <option value="same_tab">{{ t('appForm.openSameTab') }}</option>
            <option value="workspace">{{ t('appForm.openWorkspace') }}</option>
          </MySelect>
        </MyFormField>
      </div>

      <div class="flex items-center justify-between pt-1">
        <MyCheckbox v-model="form.is_dock" class="text-sm text-zinc-300">{{ t('appForm.pinDock') }}</MyCheckbox>
      </div>
    </form>

    <template #footer>
      <MyButton variant="ghost" @click="emit('close')">{{ t('common.cancel') }}</MyButton>
      <MyButton type="submit" :form="formId" variant="primary" class="px-5">
        {{ t('appForm.saveBtn') }}
      </MyButton>
    </template>
  </MyModal>
</template>

<script setup lang="ts">
import { MyButton, MyCheckbox, MyFormField, MyInput, MyModal, MySelect } from '@mingyue-ui/vue'
import { computed, reactive, useId, watch } from 'vue'
import type { PortalApp, PortalAppInput } from '@/api/client'
import IconPicker from '@/components/IconPicker.vue'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import {
  BUILTIN_ACCENT_OPTIONS,
  LIBRARY_ACCENT_OPTIONS,
  isImageIcon,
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

const formId = useId()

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
  isImageIcon(form.icon) ? LIBRARY_ACCENT_OPTIONS : BUILTIN_ACCENT_OPTIONS,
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
