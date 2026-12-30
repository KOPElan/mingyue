<template>
  <MyCollapse v-if="latest" :items="[{ key: kind, title }]">
    <template #title="{ open }">
      <span class="flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
        <History class="size-icon-sm my-muted" aria-hidden="true" />
        {{ title }}
        <template v-if="!open">
          <span class="inline-flex items-center gap-1.5 font-normal" :class="tone(latest)" role="status">
            <LoaderCircle v-if="latest.status === 'running'" class="size-icon-sm animate-spin" />
            {{ description(latest) }}
          </span>
          <time :datetime="latest.updated_at" class="my-muted font-normal tabular-nums">{{ formatTime(latest.updated_at) }}</time>
        </template>
        <MyBadge v-else>{{ jobs.length }}</MyBadge>
      </span>
    </template>
    <template #default="{ open }">
      <ol v-if="open" class="max-h-56 overflow-y-auto text-xs" :aria-label="title" aria-live="polite">
        <li v-for="job in jobs" :key="job.id" class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 py-1.5">
          <span :class="tone(job)" class="inline-flex items-center gap-1.5">
            <LoaderCircle v-if="job.status === 'running'" class="size-icon-sm animate-spin" />
            {{ description(job) }}
          </span>
          <time :datetime="job.updated_at" class="my-muted tabular-nums">{{ formatTime(job.updated_at, true) }}</time>
        </li>
      </ol>
    </template>
  </MyCollapse>
  <div v-if="unavailable" class="flex items-center gap-2 my-xs my-muted" role="status">
    {{ t('jobs.unavailable') }}
    <MyButton size="xs" variant="ghost" @click="retry">{{ t('window.retry') }}</MyButton>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { MyBadge, MyButton, MyCollapse } from '@mingyue-ui/vue'
import { History, LoaderCircle } from 'lucide-vue-next'
import { useJobHistory, type Job, type JobKind } from '@/composables/useJobHistory'
import { useI18n } from '@/i18n'

const props = defineProps<{ kind: JobKind }>()
const { t, locale } = useI18n()
const { jobs, unavailable, retry } = useJobHistory(props.kind)
const latest = computed(() => jobs.value[0])
const title = computed(() => t(props.kind === 'store.sync' ? 'jobs.refreshHistory' : 'jobs.installHistory'))

function formatTime(value: string, full = false) {
  const time = new Date(value)
  if (!Number.isFinite(time.getTime())) return ''
  return time.toLocaleString(locale.value, {
    dateStyle: full ? 'medium' : 'short', timeStyle: full ? 'medium' : 'short',
  })
}

function tone(job: Job) {
  if (job.failed || job.status === 'interrupted') return 'text-warning'
  return job.status === 'success' ? 'text-success' : 'text-fg'
}

const cliNames: Record<string, string> = { codex: 'Codex', copilot: 'GitHub Copilot', antigravity: 'Antigravity' }
function description(job: Job) {
  const parts: string[] = []
  if (job.kind === 'store.sync') {
    parts.push(t('jobs.progress', { done: job.completed, total: job.total }))
    if (job.failed) parts.push(t('jobs.failedSources', { count: job.failed }))
  } else {
    parts.push(cliNames[job.target] ?? 'CLI')
    const running = job.status === 'running'
    if (job.status !== 'success') {
      switch (job.stage) {
        case 'downloading': parts.push(t(running ? 'agentSet.downloading' : 'jobs.download')); break
        case 'installing': parts.push(t(running ? 'agentSet.installing' : 'jobs.install')); break
        case 'verifying': parts.push(t(running ? 'agentSet.verifying' : 'jobs.verify')); break
      }
    }
  }
  if (job.status === 'success') parts.push(t('jobs.success'))
  if (job.status === 'failed' && job.kind === 'cli.install') parts.push(t('jobs.failed'))
  if (job.status === 'interrupted') parts.push(t('jobs.interrupted'))
  return parts.join(' · ')
}
</script>
