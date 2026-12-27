<template>
  <MyIconPicker
    :model-value="modelValue"
    :options="builtinOptions"
    :fetch-options="fetchLibraryIcons"
    :placeholder="t('icons.pickerPlaceholder')"
    :empty-text="t('icons.noMatchLibrary')"
    :compact="compact"
    @update:model-value="emit('update:modelValue', $event)"
    @select="onSelect"
  >
    <template #preview="{ value }">
      <AppIcon :icon="value" :accent="accent" :size="compact ? 'sm' : 'md'" />
    </template>
    <template #option-icon="{ item }">
      <div
        v-if="item.src"
        class="w-9 h-9 rounded-xl bg-white/8 flex items-center justify-center p-1.5"
      >
        <img
          :src="item.src"
          :alt="item.label"
          class="w-6 h-6 object-contain"
          loading="lazy"
        />
      </div>
      <AppIcon v-else :icon="item.value" :accent="accent" size="sm" />
    </template>
  </MyIconPicker>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { MyIconPicker, type MyIconPickerItem } from '@mingyue-ui/vue'
import { apiClient } from '@/api/client'
import AppIcon from '@/components/AppIcon.vue'
import { useI18n } from '@/i18n'
import { BUILTIN_ICONS, libraryIconURL } from '@/utils/icons'

withDefaults(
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

const builtinOptions = computed<MyIconPickerItem[]>(() =>
  BUILTIN_ICONS.map((ic) => ({
    value: ic.value,
    label: ic.label,
    group: t('icons.groupBuiltin'),
    keywords: ic.keywords.split(/\s+/).filter(Boolean),
  })),
)

async function fetchLibraryIcons(searchText: string): Promise<MyIconPickerItem[]> {
  try {
    const { data } = await apiClient.GET('/api/v1/icons/list', {
      params: { query: { q: searchText.trim(), limit: 40 } },
    })
    const items = data?.items ?? []
    return items.map((slug) => ({
      value: `di:${slug}`,
      label: slug,
      group: t('icons.groupLibrary'),
      src: libraryIconURL(slug),
      keywords: [slug],
    }))
  } catch {
    return []
  }
}

function onSelect(item: MyIconPickerItem) {
  emit('select', item.value)
}
</script>
