<template>
  <MyTooltip :content="t('agents.delegate')" :subtitle="reason">
    <MyButton type="button" :variant="variant" :size="size" aria-haspopup="dialog"
      :aria-label="fileName ? t('agents.delegate') + ' · ' + fileName : t('agents.delegate')"
      :aria-description="reason" :disabled="disabled" @click="emit('click')">
      <Bot aria-hidden="true" class="my-accent-text"
        :class="size === 'icon-xs' ? 'size-3.5' : size === 'icon' ? 'size-[18px]' : 'size-4'" />
    </MyButton>
  </MyTooltip>
</template>

<script setup lang="ts">
import { Bot } from 'lucide-vue-next'
import { MyButton, MyTooltip } from '@mingyue-ui/vue'
import { useI18n } from '@/i18n'

withDefaults(defineProps<{
  size?: 'icon' | 'icon-sm' | 'icon-xs'
  variant?: 'ghost' | 'secondary'
  disabled?: boolean
  reason?: string
  fileName?: string
}>(), { size: 'icon-sm', variant: 'ghost' })
const emit = defineEmits<{ click: [] }>()
const { t } = useI18n()
</script>
