<template>
  <div
    v-if="variant === 'glass'"
    v-liquid-glass
    class="liquid-glass liquid-pill h-[44px] px-3.5 flex items-center gap-2 min-w-0 w-full transition-shadow focus-within:ring-2 focus-within:ring-[var(--accent-ring)]"
  >
    <Search class="w-4 h-4 text-zinc-300 shrink-0 pointer-events-none" />
    <input
      ref="inputEl"
      :value="modelValue"
      type="text"
      :placeholder="placeholder"
      :autofocus="autofocus"
      class="w-full min-w-0 bg-transparent text-xs sm:text-[13px] text-white placeholder-zinc-400 focus:outline-none"
      :class="inputClass"
      @input="onInput"
      @focus="emit('focus', $event)"
      @blur="emit('blur', $event)"
      @keydown="emit('keydown', $event)"
    />
    <slot name="suffix" />
    <button
      v-if="clearable && modelValue"
      type="button"
      class="btn-ghost btn-icon-xs shrink-0 !w-6 !h-6 text-zinc-400 hover:text-white"
      :title="clearLabel || t('common.clear')"
      :aria-label="clearLabel || t('common.clear')"
      @click="handleClear"
    >
      <X class="w-3.5 h-3.5" />
    </button>
    <kbd
      v-else-if="shortcut"
      class="hidden md:inline-flex items-center justify-center min-w-[20px] h-5 px-1.5 rounded-full text-[10px] font-mono text-zinc-300 bg-white/10 border border-white/12 shrink-0 pointer-events-none"
    >
      {{ shortcut }}
    </kbd>
  </div>

  <div
    v-else
    class="ui-search-surface rounded-full flex items-center gap-2 min-w-0 w-full"
    :class="surfaceSizeClass"
  >
    <Search
      :class="size === 'lg' ? 'w-4 h-4' : 'w-3.5 h-3.5'"
      class="text-zinc-400 shrink-0 pointer-events-none"
    />
    <input
      ref="inputEl"
      :value="modelValue"
      type="text"
      :placeholder="placeholder"
      :autofocus="autofocus"
      class="w-full min-w-0 bg-transparent text-white placeholder-zinc-500 focus:outline-none"
      :class="[size === 'lg' ? 'text-sm' : 'text-xs', inputClass]"
      @input="onInput"
      @focus="emit('focus', $event)"
      @blur="emit('blur', $event)"
      @keydown="emit('keydown', $event)"
    />
    <button
      v-if="clearable && modelValue"
      type="button"
      class="btn-ghost btn-icon-xs shrink-0 !w-5 !h-5 text-zinc-400 hover:text-white"
      :title="clearLabel || t('common.clear')"
      :aria-label="clearLabel || t('common.clear')"
      @click="handleClear"
    >
      <X class="w-3 h-3" />
    </button>
    <kbd
      v-else-if="shortcut"
      class="hidden md:inline-flex items-center justify-center min-w-[18px] h-4 px-1.5 rounded-full text-[10px] font-mono text-zinc-400 bg-white/8 border border-white/10 shrink-0 pointer-events-none"
    >
      {{ shortcut }}
    </kbd>
    <slot name="suffix" />
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Search, X } from 'lucide-vue-next'
import { useI18n } from '@/i18n'

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    variant?: 'surface' | 'glass'
    size?: 'sm' | 'md' | 'lg'
    shortcut?: string
    clearable?: boolean
    clearLabel?: string
    inputClass?: string
    autofocus?: boolean
  }>(),
  {
    placeholder: '',
    variant: 'surface',
    size: 'md',
    shortcut: '',
    clearable: true,
    clearLabel: '',
    inputClass: '',
    autofocus: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  clear: []
  input: [event: Event]
  focus: [event: FocusEvent]
  blur: [event: FocusEvent]
  keydown: [event: KeyboardEvent]
}>()

const { t } = useI18n()
const inputEl = ref<HTMLInputElement | null>(null)

const surfaceSizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'h-8 px-3'
    case 'lg':
      return 'h-10 px-4'
    default:
      return 'h-9 px-3.5'
  }
})

function onInput(event: Event) {
  const val = (event.target as HTMLInputElement).value
  emit('update:modelValue', val)
  emit('input', event)
}

function handleClear() {
  emit('update:modelValue', '')
  emit('clear')
  inputEl.value?.focus()
}

function focus() {
  inputEl.value?.focus()
}

function blur() {
  inputEl.value?.blur()
}

defineExpose({
  focus,
  blur,
  inputEl,
})
</script>
