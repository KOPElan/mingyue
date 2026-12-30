<template>
  <FileReferenceCard
    v-if="message.is_reference"
    :name="message.file_name"
    :size="message.file_size"
    :url="downloadUrl"
  />
  <div v-else class="flex min-w-0 items-center justify-between gap-3" :class="{ 'pt-2.5 px-1.5': media && !compact }">
    <div class="flex min-w-0 items-center" :class="small ? 'gap-2.5' : 'gap-3'">
      <div class="flex shrink-0 items-center justify-center"
        :class="[small ? 'size-8 rounded-lg' : 'size-10 rounded-xl',
          message.kind === 'video' ? 'bg-violet-500/12 text-violet-400' : 'bg-sky-500/12 text-sky-400']">
        <component :is="icon" :class="small ? 'size-4' : 'size-5'" />
      </div>
      <div class="min-w-0">
        <div class="truncate text-[13px] font-medium text-fg" :title="message.file_name" dir="auto">{{ message.file_name }}</div>
        <div class="font-mono text-[11px] text-muted">{{ formatBytes(message.file_size) }}</div>
      </div>
    </div>
    <a :href="downloadUrl" class="my-btn shrink-0" :data-variant="small ? 'ghost' : 'secondary'" data-size="icon-sm"
      :title="t('common.download')" :aria-label="t('common.download') + ' · ' + message.file_name">
      <Download class="size-4" />
    </a>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Download, FileText, Film, Image } from 'lucide-vue-next'
import type { AnydropMessage } from '@/api/client'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'

const props = defineProps<{ message: AnydropMessage; compact?: boolean }>()
const { t } = useI18n()
const media = computed(() => props.message.kind === 'image' || props.message.kind === 'video')
const small = computed(() => props.compact || media.value)
const icon = computed(() => props.message.kind === 'image' ? Image : props.message.kind === 'video' ? Film : FileText)
// Both views download by message ID. The server resolves current permissions for live references.
const downloadUrl = computed(() => `/api/v1/anydrop/messages/${props.message.id}/raw?download=1`)
</script>
