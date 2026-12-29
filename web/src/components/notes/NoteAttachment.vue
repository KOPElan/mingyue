<template>
  <figure class="attachment">
    <button v-if="image" type="button" class="block w-full cursor-zoom-in" @click="preview = true">
      <img class="rounded-lg max-h-64 object-contain" :src="image" :alt="file.name" loading="lazy" draggable="false" />
    </button>
    <figcaption class="flex items-center gap-2 min-w-0">
      <FileText v-if="!image" class="size-5 shrink-0 my-accent-text" />
      <a :href="url" :download="file.name" :title="file.name" class="min-w-0 truncate hover:underline text-sm">{{ file.name }}</a>
      <span class="text-xs text-muted shrink-0">{{ formatBytes(file.size) }}</span>
      <a :href="url" :download="file.name" class="my-btn ml-auto" data-variant="ghost" data-size="icon-sm"
        :title="t('common.download')" :aria-label="t('common.download')"><Download class="size-4" /></a>
      <MyButton variant="ghost" size="icon-sm" :title="t('notes.removeFile')" :aria-label="t('notes.removeFile')" @click="emit('remove')">
        <X class="size-4" />
      </MyButton>
    </figcaption>
    <AppImagePreview v-if="preview" :src="image" :title="file.name" @close="preview = false" />
  </figure>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Download, FileText, X } from 'lucide-vue-next'
import { MyButton } from '@mingyue-ui/vue'
import AppImagePreview from '@/components/AppImagePreview.vue'
import { formatBytes } from '@/utils/format'
import { useI18n } from '@/i18n'
import type { NoteFile } from './editor'

const props = defineProps<{ file: NoteFile }>()
const emit = defineEmits<{ remove: [] }>()
const { t } = useI18n()
const preview = ref(false)
const url = '/api/v1/notes/files/' + props.file.id
const image = /^image\/(png|gif|webp|jpeg)$/.test(props.file.media_type) ? url + '?preview=1' : ''
</script>

<style scoped>
.attachment {
  width: fit-content;
  min-width: min(18rem, 100%);
  max-width: 100%;
  border-radius: .875rem;
  border: 1px solid var(--my-canvas-border);
  background: var(--my-canvas-sub);
  padding: .375rem .625rem;
  margin: .625rem 0;
  user-select: none;
}
.attachment img { margin: .25rem auto .5rem; }
</style>
