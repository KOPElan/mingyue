<template>
  <MySearchInput
    ref="innerRef"
    :model-value="modelValue"
    :placeholder="placeholder"
    :variant="variant"
    :size="size"
    :shortcut="shortcut"
    :clearable="clearable"
    :clear-label="clearLabel || t('common.clear')"
    :autofocus="autofocus"
    @update:model-value="emit('update:modelValue', $event)"
    @clear="emit('clear')"
    @input="emit('input', $event)"
    @focus="emit('focus', $event)"
    @blur="emit('blur', $event)"
    @keydown="emit('keydown', $event)"
  >
    <template v-if="$slots.suffix" #suffix>
      <slot name="suffix" />
    </template>
  </MySearchInput>
</template>

<script setup lang="ts">
import { computed, ref, watchEffect } from 'vue'
import { MySearchInput } from '@mingyue-ui/vue'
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
const innerRef = ref<InstanceType<typeof MySearchInput> | null>(null)
const inputEl = computed<HTMLInputElement | null>(() => innerRef.value?.inputEl ?? null)

// 0.2.0 exposes the input but does not yet forward inputClass.
watchEffect((onCleanup) => {
  const input = inputEl.value
  const classes = props.inputClass.split(/\s+/).filter(Boolean)
  if (!input || !classes.length) return
  input.classList.add(...classes)
  onCleanup(() => input.classList.remove(...classes))
})

defineExpose({
  focus: () => innerRef.value?.focus(),
  blur: () => innerRef.value?.blur(),
  inputEl,
})
</script>
