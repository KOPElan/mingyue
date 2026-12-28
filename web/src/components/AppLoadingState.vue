<script setup lang="ts">
import { MyLoading, MyPanel } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

defineProps<{
  label?: string
  fill?: boolean
}>()

const { t } = useI18n()
</script>

<template>
  <MyPanel
    class="rounded-2xl flex flex-col items-center justify-center gap-2.5"
    :class="fill ? 'flex-1 min-h-[260px]' : 'py-16'"
  >
    <MyLoading :label="label || t('common.loading')" />
  </MyPanel>
</template>
