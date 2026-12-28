<template>
  <MyImagePreview
    :open="true"
    :src="src"
    :title="title || t('preview.image')"
    :index="index"
    :count="count"
    :show-original="showOriginal"
    :close-label="t('common.close')"
    :prev-label="t('preview.prev')"
    :next-label="t('preview.next')"
    :original-label="t('preview.original')"
    :z-index="80"
    @update:open="emit('close')"
    @step="emit('step', $event)"
  />
</template>

<script setup lang="ts">
import { MyImagePreview } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

defineProps<{
  src: string
  title?: string
  showOriginal?: boolean
  index?: number
  count?: number
}>()

const emit = defineEmits<{ close: []; step: [delta: number] }>()
const { t } = useI18n()
</script>
