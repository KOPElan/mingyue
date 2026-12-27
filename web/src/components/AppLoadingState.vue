<script setup lang="ts">
import { useI18n } from '@/i18n'
import { Loader2 } from 'lucide-vue-next'

defineProps<{
  label?: string
  fill?: boolean
}>()

const { t } = useI18n()
</script>

<template>
  <div
    class="app-panel rounded-2xl flex flex-col items-center justify-center gap-2.5"
    :class="fill ? 'flex-1 min-h-[260px]' : 'py-16'"
  >
    <Loader2 class="w-5 h-5 ui-accent-text animate-spin" />
    <span class="text-xs sm:text-sm text-zinc-400">
      {{ label || t('common.loading') }}
    </span>
  </div>
</template>
