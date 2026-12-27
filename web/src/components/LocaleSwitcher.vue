<template>
  <MyPopover v-model:open="open" placement="bottom-end">
    <template #trigger>
      <MyButton
        :title="t('common.language')"
        :aria-label="t('common.language')"
        variant="secondary" size="sm" class="inline-flex items-center gap-1.5"
        :aria-expanded="open"
      >
        <Languages class="w-4 h-4" />
        <span class="hidden sm:inline font-medium">{{ currentShort }}</span>
      </MyButton>
    </template>
    <div class="w-32 rounded-xl p-1 space-y-0.5">
      <button
        v-for="opt in options"
        :key="opt.id"
        type="button"
        class="w-full flex items-center justify-between px-2.5 py-1.5 rounded-lg text-xs text-left transition-colors"
        :class="locale === opt.id ? 'my-accent-active font-medium' : 'text-zinc-300 hover:bg-white/10'"
        @click="pick(opt.id)"
      >
        <span>{{ opt.nativeLabel }}</span>
        <Check v-if="locale === opt.id" class="w-3.5 h-3.5" />
      </button>
    </div>
  </MyPopover>
</template>

<script setup lang="ts">
import { MyButton, MyPopover } from '@mingyue-ui/vue'
import { computed, ref } from 'vue'
import { Check, Languages } from 'lucide-vue-next'
import { useI18n, type Locale } from '@/i18n'

const props = defineProps<{
  persist?: boolean
}>()

const emit = defineEmits<{
  change: [locale: Locale]
}>()

const { locale, options, setLocale, t } = useI18n()
const open = ref(false)

const currentShort = computed(() => options.find((o) => o.id === locale.value)?.shortLabel ?? '简')

function pick(next: Locale) {
  open.value = false
  setLocale(next)
  if (props.persist) {
    emit('change', next)
  }
}
</script>
