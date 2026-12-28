<template>
  <AppActionMenu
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
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-1.5">
          <Bot class="w-3.5 h-3.5 text-violet-300 shrink-0" />
          <span class="text-xs font-semibold truncate">{{ prof.name }}</span>
          <span class="text-[10px] font-mono text-zinc-400">@{{ prof.slug }}</span>
        </div>
        <div class="text-[10px] text-zinc-400 truncate pl-5 mt-0.5">
          {{ prof.cli_type }} · {{ prof.model || '默认模型' }} · {{ prof.reasoning_effort || '默认强度' }}
        </div>
      </div>
    </button>
  </AppActionMenu>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
import { Bot, ChevronDown } from 'lucide-vue-next'
import type { components } from '@/api/generated/schema'
import { useI18n } from '@/i18n'
import AppActionMenu from './AppActionMenu.vue'

defineProps<{
  profiles: components['schemas']['AgentProfile'][]
  busy: boolean
  compact?: boolean
}>()
const open = defineModel<boolean>('open', { required: true })
const emit = defineEmits<{ assign: [slug: string] }>()
const { t } = useI18n()
</script>
