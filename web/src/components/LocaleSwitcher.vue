<template>
  <AppActionMenu v-model:open="open" panel-class="!min-w-32 max-h-[70dvh]" :label="t('common.language')">
    <template #trigger>
      <MyButton
        :title="t('common.language')"
        :aria-label="t('common.language')"
        variant="secondary" size="sm" class="inline-flex items-center gap-1.5"
        aria-haspopup="menu"
        :aria-expanded="open"
      >
        <Languages class="w-4 h-4" />
        <span class="hidden sm:inline font-medium">{{ currentShort }}</span>
      </MyButton>
    </template>
    <button
      v-for="opt in options"
      :key="opt.id"
      type="button"
      role="menuitem"
      class="my-menu-item"
      :class="locale === opt.id ? 'my-accent-active font-medium' : ''"
      @click="pick(opt.id)"
    >
      <span>{{ opt.nativeLabel }}</span>
      <Check v-if="locale === opt.id" class="w-3.5 h-3.5" />
    </button>
  </AppActionMenu>
</template>

<script setup lang="ts">
import { MyButton } from '@mingyue-ui/vue'
import AppActionMenu from './AppActionMenu.vue'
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
