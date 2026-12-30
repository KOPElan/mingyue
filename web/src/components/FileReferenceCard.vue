<template>
  <div class="my-panel flex min-w-0 max-w-full items-center gap-2 rounded-xl px-2.5 py-1.5 text-xs">
    <FolderOpen class="size-4 shrink-0 my-accent-text" />
    <div class="min-w-0 flex-1">
      <button v-if="url" type="button" class="block max-w-full truncate hover:underline"
        :title="name" :disabled="busy" @click="download">{{ name }}</button>
      <span v-else class="block truncate" :title="name">{{ name }}</span>
      <div class="flex items-center gap-1.5 text-[11px] text-muted">
        <span class="shrink-0 my-accent-text" :title="t('files.sizeAtSelection') + ' · ' + formatBytes(size)">
          {{ t('files.reference') }}
        </span>
        <span v-if="path" class="truncate" :title="path" dir="auto">{{ path }}</span>
      </div>
      <p v-if="unavailable" class="text-warning" role="alert">{{ t('files.referenceUnavailable') }}</p>
    </div>
    <MyButton v-if="url" variant="ghost" size="icon-sm" type="button" :disabled="busy"
      :title="t('common.download')" :aria-label="t('common.download') + ' ' + name" @click="download">
      <Loader2 v-if="busy" class="size-3.5 animate-spin" />
      <Download v-else class="size-3.5" />
    </MyButton>
    <MyButton v-if="removable" variant="ghost" size="icon-sm" type="button" :disabled="disabled"
      :title="t('files.removeReference')" :aria-label="t('files.removeReference') + ' ' + name" @click="emit('remove')">
      <X class="size-3.5" />
    </MyButton>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import { MyButton } from '@mingyue-ui/vue'
import { Download, FolderOpen, Loader2, X } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { formatBytes } from '@/utils/format'

const props = defineProps<{
  name: string; size: number; url?: string; path?: string; removable?: boolean; disabled?: boolean
}>()
const emit = defineEmits<{ remove: [] }>()
const { t } = useI18n()
const busy = ref(false)
const unavailable = ref(false)
let pending: AbortController | undefined
watch(() => props.url, () => {
  pending?.abort()
  unavailable.value = false
})
onBeforeUnmount(() => pending?.abort())

async function download() {
  const { url, name } = props
  if (!url || busy.value) return
  pending = new AbortController()
  const { signal } = pending
  busy.value = true
  unavailable.value = false
  try {
    // Check availability before handing large files off to the browser.
    // Never buffer the contents, cache a copy or download a JSON error.
    const response = await fetch(url, { signal, method: 'HEAD', cache: 'no-store', mode: 'same-origin', redirect: 'error' })
    if (signal.aborted || url !== props.url) return
    if (!response.ok) {
      unavailable.value = true
      return
    }
    const link = document.createElement('a')
    link.href = url
    link.download = name
    link.click()
  } catch {
    unavailable.value = !signal.aborted && url === props.url
  } finally {
    pending = undefined
    busy.value = false
  }
}
</script>
