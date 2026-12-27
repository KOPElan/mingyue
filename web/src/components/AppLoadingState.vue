<script setup lang="ts">
import { useI18n } from '@/i18n'

defineProps<{
  label?: string
  fill?: boolean
}>()

const { t } = useI18n()
</script>

<template>
  <div
    role="status"
    class="my-panel rounded-2xl flex flex-col items-center justify-center gap-2.5"
    :class="fill ? 'flex-1 min-h-[260px]' : 'py-16'"
  >
    <span class="my-spinner" aria-hidden="true" />
    <span class="text-xs sm:text-sm text-zinc-400">
      {{ label || t('common.loading') }}
    </span>
  </div>
</template>
