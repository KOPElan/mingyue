<template>
  <MyCard
    as="article"
    body-class="gap-[inherit]" class="rounded-2xl p-5 gap-3 border transition-colors"
    :class="
      feature.enabled
        ? 'border-emerald-400/30 shadow-[0_0_28px_rgba(16,185,129,0.07)]'
        : 'border-white/8'
    "
  >
    <template #header>
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <span class="text-[11px] uppercase tracking-wider text-zinc-400">
            {{ localizeFeatureField(feature.id, 'category', feature.category) }}
          </span>
          <h3 class="text-base font-semibold text-white mt-0.5">
            {{ localizeFeatureField(feature.id, 'title', feature.title) }}
          </h3>
        </div>
        <MyBadge :tone="feature.enabled ? 'success' : 'neutral'" class="shrink-0">
          <span class="w-1.5 h-1.5 rounded-full bg-current" />
          {{ feature.enabled ? t('gate.unlocked') : t('gate.locked') }}
        </MyBadge>
      </div>
    </template>

    <p class="text-sm text-zinc-300 leading-relaxed">
      {{ localizeFeatureField(feature.id, 'summary', feature.summary) }}
    </p>

    <FeatureDependencies :feature="feature" />

    <template #footer>
      <div class="min-w-0 w-full space-y-2.5 pt-1">
        <FeatureCommand :command="feature.enabled ? feature.disable_command : feature.enable_command" compact />
        <FeatureDiagnostics :feature="feature" @probed="emit('probed')" />
      </div>
    </template>
  </MyCard>
</template>

<script setup lang="ts">
import { MyBadge, MyCard } from '@mingyue-ui/vue'
import FeatureCommand from './FeatureCommand.vue'
import FeatureDependencies from './FeatureDependencies.vue'
import FeatureDiagnostics from './FeatureDiagnostics.vue'
import type { FeatureStatus } from '@/api/client'
import { localizeFeatureField, useI18n } from '@/i18n'

const { t } = useI18n()

defineProps<{
  feature: FeatureStatus
}>()

const emit = defineEmits<{
  probed: []
}>()
</script>
