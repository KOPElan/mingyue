<template>
  <div class="app-gate flex flex-col" :class="inline ? '' : 'app-gate-full flex-1 min-h-0 overflow-y-auto'">
    <MyPanel as="section" class="w-full max-w-2xl mx-auto my-auto shrink-0 rounded-2xl p-5 sm:p-8 text-center space-y-4 border"
      :class="violet ? 'border-violet-400/25' : 'border-sky-400/25'">
      <div class="size-14 rounded-2xl mx-auto flex items-center justify-center ring-1"
        :class="violet ? 'bg-violet-500/15 text-violet-400 ring-violet-400/30' : 'bg-sky-500/15 my-accent-text ring-sky-400/30'">
        <component :is="icon" class="size-7" aria-hidden="true" />
      </div>
      <div class="space-y-1.5">
        <h2 class="text-lg font-semibold text-fg">{{ title || t('gate.lockedTitle', { name }) }}</h2>
        <p class="text-sm text-zinc-300 leading-relaxed">{{ description || t('gate.instructions') }}</p>
      </div>
      <FeatureCommand v-if="enableCommand" :command="enableCommand" />
      <details v-if="feature || $slots.default" class="text-left text-xs text-muted space-y-3">
        <summary class="cursor-pointer text-center">{{ detailsLabel || t('gate.details') }}</summary>
        <slot />
        <template v-if="feature">
          <p>{{ localizeFeatureField(feature.id, 'summary', feature.summary) }}</p>
          <FeatureDependencies :feature="feature" />
          <FeatureDiagnostics :feature="feature" @probed="refreshStatus" />
        </template>
      </details>
      <div class="pt-1 flex flex-wrap justify-center gap-2">
        <MyButton variant="secondary" size="sm" :disabled="refreshing" @click="refreshStatus">
          <RefreshCw class="size-3.5" :class="{ 'animate-spin': refreshing }" />
          <span>{{ t('common.refresh') }}</span>
        </MyButton>
        <MyButton variant="secondary" size="sm" @click="router.push(agentSettings ? '/system/agents' : '/system/features')">
          <Settings2 class="size-3.5" />
          <span>{{ t(agentSettings ? 'layout.navAgents' : 'layout.navFeatures') }}</span>
        </MyButton>
      </div>
    </MyPanel>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, type Component } from 'vue'
import { useRouter } from 'vue-router'
import { MyButton, MyPanel } from '@mingyue-ui/vue'
import { RefreshCw, Settings2 } from 'lucide-vue-next'
import type { FeatureStatus } from '@/api/client'
import { localizeFeatureField, useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import FeatureCommand from './FeatureCommand.vue'
import FeatureDependencies from './FeatureDependencies.vue'
import FeatureDiagnostics from './FeatureDiagnostics.vue'

const props = defineProps<{
  icon: Component
  feature?: FeatureStatus | null
  title?: string
  description?: string
  command?: string
  refresh: () => Promise<void | boolean>
  inline?: boolean
  agentSettings?: boolean
  detailsLabel?: string
}>()

const { t } = useI18n()
const router = useRouter()
const toast = useToastStore()
const refreshing = ref(false)
const violet = computed(() => props.agentSettings || props.feature?.id === 'nfs')
const name = computed(() => props.feature ? localizeFeatureField(props.feature.id, 'title', props.feature.title) : '')
const enableCommand = computed(() => props.command || props.feature?.enable_command)

async function refreshStatus() {
  if (refreshing.value) return
  refreshing.value = true
  try {
    await props.refresh()
  } catch {
    toast.error(t('gate.probeFailed'))
  } finally {
    refreshing.value = false
  }
}
</script>

<style>
/* Scrollable apps have a block root. Workspace apps already provide a bounded flex column. */
.my-window-shell div:has(> .app-gate-full) {
  display: flex;
  flex-direction: column;
  min-height: 100%;
}
.my-app-shell-main:not([data-flex="true"]) .app-gate-full {
  min-height: calc(100dvh - 80px - var(--my-header-extra, 0px) - 3.5rem);
}
</style>
