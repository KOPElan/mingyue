<template>
  <MyFormField :for-id="id" :label="t('agentSet.fieldModel')">
    <template #extra>
      <div class="flex items-center gap-1">
        <MyButton type="button" size="xs" variant="ghost" @click="manual = !manual">
          {{ manual ? t('agentSet.pickModel') : t('agentSet.manualModel') }}
        </MyButton>
        <MyButton v-if="enabled" type="button" size="icon-sm" variant="ghost" :disabled="loading"
          :aria-label="t('agentSet.refreshModels')" :title="t('agentSet.refreshModels')" @click="load(true)">
          <RefreshCw class="size-icon-sm" :class="{ 'animate-spin': loading }" />
        </MyButton>
      </div>
    </template>
    <template #default="{ control }">
      <MyInput v-if="manual" v-bind="control" class="font-mono w-full" :model-value="model"
        :placeholder="t('agentSet.modelId')" @update:model-value="selectModel" />
      <MySearchSelect v-else v-bind="control" :model-value="model" :options="options"
        :placeholder="t('agentSet.searchModel')" :empty-text="t('agentSet.noModel')" @update:model-value="selectModel" />
      <div class="flex items-baseline flex-wrap gap-x-2 gap-y-1 my-xs my-muted" role="status">
        <MyBadge v-if="catalog && !loading" :tone="catalog.source === 'cli' ? 'success' : 'neutral'">
          {{ source }}
        </MyBadge>
        <span v-if="hint" class="flex-1 min-w-32">{{ hint }}</span>
      </div>
    </template>
  </MyFormField>
  <MyFormField :for-id="id + '-effort'" :label="t('agentSet.fieldEffort')" v-slot="{ control }">
    <MySelect v-bind="control" v-model="effort" class="w-full" :disabled="!choices.length && !effort">
      <option value="">{{ t('agentSet.autoEffort') }}</option>
      <option v-if="effort && !choices.includes(effort)" :value="effort">{{ effort }} · {{ t('agentSet.saved') }}</option>
      <option v-for="level in choices" :key="level" :value="level">{{ effortLabel(level) }}</option>
    </MySelect>
  </MyFormField>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, useId, watch, ref } from 'vue'
import { MyBadge, MyButton, MyFormField, MyInput, MySearchSelect, MySelect } from '@mingyue-ui/vue'
import { RefreshCw } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import type { components } from '@/api/generated/schema'
import { useI18n, type MessageKey } from '@/i18n'

const props = defineProps<{ cli: string; enabled: boolean }>()
const model = defineModel<string>('model', { required: true })
const effort = defineModel<string>('effort', { required: true })
const { t, locale } = useI18n()
const id = useId()
const manual = ref(false)
const loading = ref(false)
const catalog = ref<components['schemas']['ModelCatalog']>()
let request: AbortController | undefined

const source = computed(() => {
  const data = catalog.value
  if (data?.source === 'cli') return t('agentSet.fromCLI')
  if (data?.source === 'cache') {
    const date = data.fetched_at ? new Date(data.fetched_at * 1000).toLocaleString(locale.value) : ''
    return t('agentSet.cachedModels', { date })
  }
  return t('agentSet.referenceModels')
})
const hint = computed(() => {
  if (!props.enabled) return t('agentSet.enableFirst')
  if (loading.value) return t('agentSet.loadingModels')
  switch (catalog.value?.issue) {
    case 'login': return t('agentSet.loginFirst')
    case 'missing': return t('agentSet.installFirst')
    case 'timeout': return t('agentSet.modelTimeout')
    case 'unavailable': return t('agentSet.noCatalog')
  }
  return catalog.value ? '' : t('agentSet.noCatalog')
})
const models = computed(() => catalog.value?.models ?? [])
const options = computed(() => {
  const items = models.value.map(({ id, name }) => ({
    value: id, label: name && name.toLowerCase() !== id.toLowerCase() ? `${name} · ${id}` : name || id, keywords: [id],
  }))
  if (model.value && !items.some(item => item.value === model.value)) {
    items.unshift({ value: model.value, label: model.value, keywords: [] })
  }
  return [{ value: '', label: t('agentSet.autoModel') }, ...items]
})
const choices = computed(() => {
  const selected = models.value.find(item => model.value ? item.id === model.value.trim() : item.default)
  return selected?.efforts ?? []
})

const effortLabels: Record<string, MessageKey> = {
  none: 'agentSet.none', minimal: 'agentSet.minimal', low: 'agentSet.low',
  medium: 'agentSet.medium', high: 'agentSet.high', xhigh: 'agentSet.xhigh',
  extra: 'agentSet.extra', max: 'agentSet.max', ultra: 'agentSet.ultra',
}
function effortLabel(level: string) {
  const key = effortLabels[level]
  return key && locale.value !== 'en-US' ? `${t(key)} (${level})` : level
}

function selectModel(value: string | number | null) {
  const next = String(value ?? '')
  if (model.value.trim() !== next.trim()) effort.value = ''
  model.value = next
}

async function load(refresh: boolean) {
  request?.abort()
  const cli = props.cli
  if (!props.enabled || (cli !== 'codex' && cli !== 'antigravity' && cli !== 'copilot')) {
    loading.value = false
    return
  }
  const controller = new AbortController()
  request = controller
  loading.value = true
  try {
    const { data } = await apiClient.GET('/api/v1/agents/models', {
      params: { query: { cli_type: cli, refresh } }, signal: controller.signal,
    })
    if (!controller.signal.aborted) catalog.value = data
  } catch {
    if (!controller.signal.aborted) catalog.value = undefined
  } finally {
    if (!controller.signal.aborted) loading.value = false
  }
}

watch(() => [props.cli, props.enabled], () => {
  catalog.value = undefined
  manual.value = !props.enabled
  void load(false)
}, { immediate: true })
onBeforeUnmount(() => request?.abort())
</script>
