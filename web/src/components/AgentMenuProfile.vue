<template>
  <span class="block min-w-0 flex-1 text-left">
    <span class="flex items-center gap-1.5">
      <Bot class="w-3.5 h-3.5 text-violet-300 shrink-0" />
      <span class="text-xs font-semibold truncate">{{ profile.name }}</span>
      <span class="text-[10px] font-mono text-zinc-400 truncate">@{{ profile.slug }}</span>
    </span>
    <span class="block text-[10px] text-zinc-400 truncate pl-5 mt-0.5">
      {{ profile.cli_type }} · {{ profile.model || t('agents.defaultModel') }} · {{ profile.reasoning_effort || t('agents.defaultEffort') }}
    </span>
  </span>
</template>

<script setup lang="ts">
import { Bot } from 'lucide-vue-next'
import type { components } from '@/api/generated/schema'
import { useI18n } from '@/i18n'

defineProps<{ profile: components['schemas']['AgentProfile'] }>()
const { t } = useI18n()
</script>
