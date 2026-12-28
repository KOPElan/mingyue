<template>
  <MyMenu
    placement="bottom-end"
    v-model:open="open"
    :label="t('agents.assignAgentTitle')"
    panel-class="w-72 max-h-[min(16rem,65dvh)]"
  >
    <template #trigger>
      <MyButton
        :variant="compact ? 'ghost' : 'soft'"
        size="xs"
        :disabled="busy"
        aria-haspopup="menu"
        :aria-expanded="open"
      >
        <Bot v-if="!compact" class="w-3 h-3" />
        {{ t('agents.assignAgent') }}
        <ChevronDown class="w-3 h-3 opacity-80" />
      </MyButton>
    </template>
    <div class="my-menu-label">
      {{ t('agents.assignAgentTitle') }}
    </div>
    <button
      v-for="prof in profiles"
      :key="prof.slug"
      type="button"
      role="menuitem"
      class="my-menu-item text-left"
      :disabled="busy"
      @click="emit('assign', prof.slug)"
    >
      <AgentMenuProfile :profile="prof" />
    </button>
  </MyMenu>
</template>

<script setup lang="ts">
import { MyButton, MyMenu } from '@mingyue-ui/vue'
import { Bot, ChevronDown } from 'lucide-vue-next'
import type { components } from '@/api/generated/schema'
import AgentMenuProfile from './AgentMenuProfile.vue'
import { useI18n } from '@/i18n'

defineProps<{
  profiles: components['schemas']['AgentProfile'][]
  busy: boolean
  compact?: boolean
}>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ assign: [slug: string] }>()
const { t } = useI18n()
</script>
