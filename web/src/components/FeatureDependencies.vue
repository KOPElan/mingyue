<template>
  <!-- 依赖二进制检查状态 -->
  <MyPanel sub class="rounded-xl p-3 text-xs space-y-1.5">
    <div class="flex flex-wrap items-center justify-between gap-1">
      <span class="text-zinc-400">{{ t('gate.depsLabel') }}</span>
      <span v-if="feature.deps_satisfied" class="text-emerald-400 font-medium">
        {{ t('gate.depsReady') }}
      </span>
      <span v-else class="text-amber-300 font-medium">
        {{ t('gate.depsMissing', { bins: (feature.missing_bins ?? []).join(', ') }) }}
      </span>
    </div>
    <div
      v-if="!feature.deps_satisfied && (feature.install_pkgs ?? []).length > 0"
      class="text-zinc-400"
    >
      {{ t('gate.autoInstall') }}
      <code class="text-sky-300">{{ (feature.install_pkgs ?? []).join(' ') }}</code>
    </div>
    <p class="text-zinc-400 leading-snug pt-0.5">
      {{ localizeFeatureField(feature.id, 'notes', feature.config_notes) }}
    </p>
  </MyPanel>
</template>

<script setup lang="ts">
import { MyPanel } from '@mingyue-ui/vue'
import type { FeatureStatus } from '@/api/client'
import { localizeFeatureField, useI18n } from '@/i18n'

defineProps<{ feature: FeatureStatus }>()
const { t } = useI18n()
</script>
