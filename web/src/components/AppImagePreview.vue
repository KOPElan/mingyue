<template>
  <MyModal
    :open="true"
    :title="title || t('preview.image')"
    :close-label="t('common.close')"
    width="min(95vw, 90rem)"
    :z-index="80"
    @update:open="emit('close')"
  >
    <template #header>
      <span class="min-w-0 truncate text-sm font-medium">{{ title || t('preview.image') }}</span>
      <div v-if="count > 1" class="ml-auto flex items-center gap-2">
        <MyButton variant="ghost" size="icon-sm" :aria-label="t('preview.prev')" @click="emit('step', -1)">
          <ChevronLeft class="w-4 h-4" />
        </MyButton>
        <span class="whitespace-nowrap text-xs tabular-nums">{{ index + 1 }} / {{ count }}</span>
        <MyButton variant="ghost" size="icon-sm" :aria-label="t('preview.next')" @click="emit('step', 1)">
          <ChevronRight class="w-4 h-4" />
        </MyButton>
      </div>
      <a v-if="showOriginal" :href="src" target="_blank" rel="noopener" class="shrink-0 text-xs my-accent-text">
        {{ t('preview.original') }}
      </a>
    </template>
    <img
      ref="image"
      :src="src"
      :alt="title || t('preview.image')"
      class="mx-auto max-w-full max-h-[calc(100dvh-9rem)] object-contain rounded-xl cursor-zoom-out"
      @click="emit('close')"
    />
  </MyModal>
</template>

<script setup lang="ts">
import { MyButton, MyModal } from '@mingyue-ui/vue'
import { ChevronLeft, ChevronRight } from 'lucide-vue-next'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from '@/i18n'

const props = withDefaults(defineProps<{
  src: string
  title?: string
  showOriginal?: boolean
  index?: number
  count?: number
}>(), { index: 0, count: 1 })

const emit = defineEmits<{ close: []; step: [delta: number] }>()
const { t } = useI18n()
const image = ref<HTMLImageElement | null>(null)

// MyModal scopes keyboard events to its panel. Handle arrows only inside this preview.
function navigate(event: KeyboardEvent) {
  if (props.count < 2 || event.isComposing || event.defaultPrevented) return
  if (!(event.target instanceof Node) || !image.value?.closest('[role="dialog"]')?.contains(event.target)) return
  if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return
  event.preventDefault()
  emit('step', event.key === 'ArrowLeft' ? -1 : 1)
}

onMounted(() => document.addEventListener('keydown', navigate, true))
onBeforeUnmount(() => document.removeEventListener('keydown', navigate, true))
</script>
