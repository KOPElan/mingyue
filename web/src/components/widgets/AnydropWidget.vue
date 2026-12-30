<template>
  <WidgetFrame :widget="widget" :title="title" @open="open()">
    <template #actions>
      <MyButton type="button" size="icon-sm" variant="ghost" :title="t('common.refresh')"
        :aria-label="t('common.refresh')" :disabled="busy" @click="refresh()">
        <RefreshCw class="size-3.5" :class="{ 'animate-spin': busy }" />
      </MyButton>
    </template>
    <div :key="data?.through" class="min-h-0 flex-1 overflow-y-auto overscroll-contain p-2 text-xs" :aria-busy="busy">
      <p v-if="failed" role="alert" class="p-3 text-warning">{{ t('widget.recordUnavailable') }}</p>
      <p v-else-if="!data" role="status" class="p-3 text-muted">{{ t('anydrop.loadingMsgs') }}</p>
      <p v-else-if="!data.topic" role="alert" class="p-3 text-warning">{{ t('anydrop.topicMissing') }}</p>
      <p v-else-if="!data.messages.length" role="status" class="p-3 text-center text-muted">{{ t('anydrop.noMessages') }}</p>
      <ol v-else class="space-y-1.5">
        <MyPanel v-for="msg in data.messages" :key="msg.id" as="li" sub class="space-y-1 rounded-xl px-2.5 py-2">
          <button type="button" class="group block w-full min-w-0 space-y-1 text-left"
            :title="t('widget.anydropOpenMessage', { id: msg.id })"
            :aria-label="t('widget.anydropOpenMessage', { id: msg.id })" :aria-description="msg.content || msg.file_name"
            @click="open(msg.id)">
            <span class="flex items-center gap-1.5 text-[11px] text-muted">
              <Pin v-if="msg.pinned" class="size-3 shrink-0 my-accent-text" :aria-label="t('anydrop.pinned')" />
              <time class="shrink-0" :datetime="msg.created_at">{{ formatAnydropTime(msg.created_at) }}</time>
              <span class="min-w-0 flex-1 truncate" dir="auto">{{ msg.device_label }}</span>
              <ArrowUpRight class="size-3.5 shrink-0 group-hover:my-accent-text" />
            </span>
            <span v-if="msg.link_title" class="block truncate font-medium">{{ msg.link_title }}</span>
            <span v-if="msg.content" class="block whitespace-pre-wrap text-[13px] [overflow-wrap:anywhere]"
              :class="{ 'my-accent-text': msg.kind === 'link' }" dir="auto">{{ msg.content }}</span>
          </button>
          <AnydropAttachment v-if="isAnydropAttachment(msg)" :message="msg" compact />
        </MyPanel>
      </ol>
    </div>
    <div v-if="data?.topic && (data.older || history.length)"
      class="flex shrink-0 items-center justify-center gap-1 border-t border-[var(--my-canvas-border)] px-5 py-1">
      <MyButton size="icon-sm" variant="ghost" :title="t('widget.anydropNewer')" :aria-label="t('widget.anydropNewer')"
        :disabled="busy || !history.length" @click="page('newer')"><ChevronLeft class="size-4" /></MyButton>
      <MyButton v-if="history.length" size="xs" variant="ghost" :disabled="busy" @click="page('latest')">
        {{ t('anydrop.returnLatest') }}
      </MyButton>
      <span v-else class="px-2 text-xs text-muted">{{ t('anydrop.msgCount', { count: data.topic.message_count }) }}</span>
      <MyButton size="icon-sm" variant="ghost" :title="t('widget.anydropOlder')" :aria-label="t('widget.anydropOlder')"
        :disabled="busy || !data.older" @click="page('older')"><ChevronRight class="size-4" /></MyButton>
    </div>
  </WidgetFrame>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { MyButton, MyPanel } from '@mingyue-ui/vue'
import { ArrowUpRight, ChevronLeft, ChevronRight, Pin, RefreshCw } from 'lucide-vue-next'
import { apiClient } from '@/api/client'
import AnydropAttachment from '@/components/AnydropAttachment.vue'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { localizeTopicName, useI18n } from '@/i18n'
import { useTelemetryStore } from '@/stores/telemetry'
import { useToastStore } from '@/stores/toast'
import type { WidgetInstance } from '@/stores/widgets'
import { formatAnydropTime, isAnydropAttachment } from '@/utils/anydrop'
import { useWidgetRecord } from '@/widgets/useWidgetRecord'
import WidgetFrame from './WidgetFrame.vue'

const props = defineProps<{ widget: WidgetInstance }>()
const { t } = useI18n()
const { openAppTarget } = useAppNavigation()
const telemetry = useTelemetryStore()
const toast = useToastStore()
const pageSize = 20
const history = ref<number[]>([])

const { data, busy, failed, active, refresh } = useWidgetRecord({
  widget: () => props.widget,
  tick: telemetry.recordTick('anydrop', () => props.widget.target),
  reset: () => { history.value = [] },
  async load(id, signal) {
    const through = history.value.at(-1)
    const [topics, result] = await Promise.all([
      apiClient.GET('/api/v1/anydrop/topics', { signal, cache: 'no-store' }),
      apiClient.GET('/api/v1/anydrop/messages', {
        params: { query: { topic_id: id, through_id: through, limit: pageSize + 1 } }, signal, cache: 'no-store',
      }),
    ])
    if (!topics.data || !result.data) throw new Error('Anydrop unavailable')
    const topic = topics.data.topics?.find(item => item.id === id)
    const rows = topic ? result.data.messages ?? [] : []
    if (rows.some(row => row.topic_id !== id)) throw new Error('Unexpected Anydrop topic')
    // through_id is inclusive. The extra row provides a stable boundary even
    // when other topics interleave IDs or new messages arrive via SSE.
    const older = rows.length > pageSize ? rows[0]?.id : undefined
    return { topic, through, older, messages: rows.slice(-pageSize).reverse() }
  },
})
const title = computed(() => data.value?.topic
  ? localizeTopicName(data.value.topic.name)
  : t('widget.anydropTitle') + ' #' + props.widget.target)

function page(direction: 'older' | 'newer' | 'latest') {
  if (busy.value) return
  if (direction === 'older' && data.value?.older) history.value.push(data.value.older)
  else if (direction === 'newer') history.value.pop()
  else if (direction === 'latest') history.value = []
  void refresh()
}

function open(message?: number) {
  if (!active.value && !props.widget.collapsed) return
  // Opening a deleted topic in the full app would silently fall back to its
  // default topic. Keep the user in this widget until they choose another one.
  if (data.value && !data.value.topic) {
    toast.info(t('anydrop.topicMissing'))
    return
  }
  if (message && !data.value?.messages.some(item => item.id === message)) return
  const link = `/apps/anydrop?topic=${props.widget.target}`
  openAppTarget(message ? `${link}&message=${message}` : link)
}
</script>
