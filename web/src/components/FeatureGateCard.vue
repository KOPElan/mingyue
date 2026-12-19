<template>
  <div
    class="fluent-card rounded-2xl p-5 flex flex-col justify-between gap-4 border transition-colors"
    :class="
      feature.enabled
        ? 'border-emerald-400/30 shadow-[0_0_28px_rgba(16,185,129,0.07)]'
        : 'border-white/8'
    "
  >
    <div class="space-y-3">
      <div class="flex items-start justify-between gap-3">
        <div>
          <span class="text-[11px] uppercase tracking-wider text-zinc-400">
            {{ localizeFeatureField(feature.id, 'category', feature.category) }}
          </span>
          <h3 class="text-base font-semibold text-white mt-0.5">
            {{ localizeFeatureField(feature.id, 'title', feature.title) }}
          </h3>
        </div>
        <span
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium shrink-0"
          :class="
            feature.enabled
              ? 'bg-emerald-500/15 text-emerald-300 ring-1 ring-emerald-400/30'
              : 'bg-zinc-800/80 text-zinc-300 ring-1 ring-white/10'
          "
        >
          <span
            class="w-1.5 h-1.5 rounded-full"
            :class="feature.enabled ? 'bg-emerald-400' : 'bg-zinc-500'"
          />
          {{ feature.enabled ? t('gate.unlocked') : t('gate.locked') }}
        </span>
      </div>

      <p class="text-sm text-zinc-300 leading-relaxed">
        {{ localizeFeatureField(feature.id, 'summary', feature.summary) }}
      </p>

      <!-- 依赖二进制检查状态 -->
      <div class="rounded-xl bg-black/30 border border-white/6 p-3 text-xs space-y-1.5">
        <div class="flex items-center justify-between">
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
        <p class="text-zinc-400/90 leading-snug pt-0.5">
          {{ localizeFeatureField(feature.id, 'notes', feature.config_notes) }}
        </p>
      </div>
    </div>

    <!-- CLI 显式赋权命令与 Helper 实测 -->
    <div class="space-y-2.5 pt-1">
      <div
        class="flex items-center justify-between gap-2 rounded-xl bg-[#0b0d14] border border-white/10 px-3 py-2"
      >
        <code class="text-xs font-mono text-sky-300 truncate">
          {{ feature.enabled ? feature.disable_command : feature.enable_command }}
        </code>
        <button
          type="button"
          class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-xs text-zinc-200 shrink-0 transition-colors"
          @click="copyCommand"
        >
          <Check v-if="copied" class="w-3.5 h-3.5 text-emerald-400" />
          <Copy v-else class="w-3.5 h-3.5" />
          <span>{{ copied ? t('common.copied') : t('gate.copyCmd') }}</span>
        </button>
      </div>

      <div class="flex items-center justify-between gap-2">
        <span class="text-[11px] text-zinc-500">
          {{ feature.updated_at ? t('gate.lastUpdated', { time: feature.updated_at }) : t('gate.neverUpdated') }}
        </span>
        <button
          type="button"
          :disabled="probing"
          class="btn-secondary btn-sm"
          @click="runProbe"
        >
          {{ probing ? t('gate.probing') : t('gate.probe') }}
        </button>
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
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Check, Copy } from 'lucide-vue-next'
import { apiClient, type FeatureStatus } from '@/api/client'
import { localizeFeatureField, useI18n } from '@/i18n'
import { useToastStore } from '@/stores/toast'
import { copyToClipboard } from '@/utils/clipboard'

const { t } = useI18n()

const props = defineProps<{
  feature: FeatureStatus
}>()

const emit = defineEmits<{
  probed: []
}>()

const toast = useToastStore()
const copied = ref(false)
const probing = ref(false)
const probeMessage = ref('')
const probeOk = ref(false)

async function copyCommand() {
  const cmd = props.feature.enabled ? props.feature.disable_command : props.feature.enable_command
  const ok = await copyToClipboard(cmd)
  if (ok) {
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 1800)
    toast.success(t('common.copiedText', { text: cmd }))
  } else {
    toast.info(t('common.copyFailedManual', { text: cmd }))
  }
}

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
  } finally {
    probing.value = false
  }
}
</script>
