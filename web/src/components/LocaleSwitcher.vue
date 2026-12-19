<template>
  <div ref="rootRef" class="relative">
    <button
      type="button"
      :title="t('common.language')"
      :aria-label="t('common.language')"
      class="fluent-card rounded-xl px-2.5 py-2 text-xs text-zinc-300 hover:text-white inline-flex items-center gap-1.5 transition-colors"
      @click="open = !open"
    >
      <Languages class="w-4 h-4" />
      <span class="hidden sm:inline font-medium">{{ currentShort }}</span>
    </button>

    <Transition
      enter-active-class="transition duration-120 ease-out"
      enter-from-class="opacity-0 scale-95 -translate-y-1"
      enter-to-class="opacity-100 scale-100 translate-y-0"
      leave-active-class="transition duration-100 ease-in"
      leave-from-class="opacity-100 scale-100"
      leave-to-class="opacity-0 scale-95"
    >
      <div
        v-if="open"
        class="absolute right-0 mt-1.5 z-50 w-32 fluent-acrylic rounded-xl p-1 shadow-2xl space-y-0.5"
      >
        <button
          v-for="opt in options"
          :key="opt.id"
          type="button"
          class="w-full flex items-center justify-between px-2.5 py-1.5 rounded-lg text-xs text-left transition-colors"
          :class="locale === opt.id ? 'ui-accent-active font-medium' : 'text-zinc-300 hover:bg-white/10'"
          @click="pick(opt.id)"
        >
          <span>{{ opt.nativeLabel }}</span>
          <Check v-if="locale === opt.id" class="w-3.5 h-3.5" />
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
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
const rootRef = ref<HTMLElement | null>(null)

const currentShort = computed(() => options.find((o) => o.id === locale.value)?.shortLabel ?? '简')

function pick(next: Locale) {
  open.value = false
  setLocale(next)
  if (props.persist) {
    emit('change', next)
  }
}

function handleOutside(ev: MouseEvent) {
  if (open.value && rootRef.value && !rootRef.value.contains(ev.target as Node)) {
    open.value = false
  }
}

onMounted(() => document.addEventListener('click', handleOutside))
onUnmounted(() => document.removeEventListener('click', handleOutside))
</script>
