<template>
  <div class="space-y-2.5 text-left">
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

    <slot />

    <div class="flex items-center justify-between gap-2">
      <span class="text-[11px] text-zinc-500">
        {{ feature.updated_at ? t('gate.lastUpdated', { time: feature.updated_at }) : t('gate.neverUpdated') }}
      </span>
      <MyButton
        :disabled="probing"
        variant="secondary" size="sm"
        @click="runProbe"
      >
        {{ probing ? t('gate.probing') : t('gate.probe') }}
      </MyButton>
    </div>

    <div
      v-if="probeMessage"
      class="rounded-xl px-3 py-2 text-xs"
      :class="
        probeOk
          ? 'bg-emerald-500/15 text-emerald-200 border border-emerald-400/25'
          : 'bg-amber-500/15 text-amber-200 border border-amber-400/25'
      "
    >
      {{ probeMessage }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { MyButton, MyPanel } from '@mingyue-ui/vue'
import { ref } from 'vue'
import { apiClient, type FeatureStatus } from '@/api/client'
import { localizeFeatureField, useI18n } from '@/i18n'

const { t } = useI18n()

const props = defineProps<{
  feature: FeatureStatus
}>()

const emit = defineEmits<{
  probed: []
}>()

const probing = ref(false)
const probeMessage = ref('')
const probeOk = ref(false)

async function runProbe() {
  probing.value = true
  probeMessage.value = ''
  try {
    const { data, error } = await apiClient.POST('/api/v1/system/features/{id}/probe', {
      params: { path: { id: props.feature.id } },
    })
    if (error || !data) {
      probeOk.value = false
      probeMessage.value = t('gate.probeFailed')
      return
    }
    probeOk.value = data.ok
    probeMessage.value = data.message
    emit('probed')
  } catch {
    probeOk.value = false
    probeMessage.value = t('gate.probeFailed')
  } finally {
    probing.value = false
  }
}
</script>
