<template>
  <MyHeaderPortal v-if="mobile">
    <MyButton
      ref="trigger"
      variant="ghost" size="icon-sm" class="app-search-trigger relative"
      :aria-label="placeholder" :title="placeholder" :aria-expanded="expanded"
      :aria-controls="expanded ? fieldId : undefined"
      @click="expanded ? close() : focus()"
    >
      <Search class="w-4 h-4" :class="{ 'my-accent-text': expanded || modelValue }" />
      <span v-if="modelValue && !expanded" aria-hidden="true" class="absolute top-1 right-1 size-1.5 rounded-full bg-[var(--my-accent-top)]" />
    </MyButton>
  </MyHeaderPortal>

  <MyHeaderPortal v-if="!mobile || expanded" position="center">
    <div :id="fieldId" ref="field" class="w-full max-w-md min-w-0" @keydown.esc.capture="onEscape">
      <SearchInput
        ref="search" v-model="modelValue" variant="glass" :placeholder="placeholder"
        v-bind="$attrs"
      >
        <template v-if="$slots.suffix" #suffix><slot name="suffix" /></template>
      </SearchInput>
    </div>
  </MyHeaderPortal>
</template>

<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { Search } from 'lucide-vue-next'
import { MyButton, MyHeaderPortal, useBreakpoint } from '@mingyue-ui/vue'
import SearchInput from './SearchInput.vue'

defineOptions({ inheritAttrs: false })
defineProps<{ placeholder: string }>()
const modelValue = defineModel<string>({ required: true })
const mobile = useBreakpoint('md')
const expanded = ref(false)
const trigger = ref<InstanceType<typeof MyButton> | null>(null)
const field = ref<HTMLElement | null>(null)
const fieldId = useId()
const search = ref<InstanceType<typeof SearchInput> | null>(null)
const inputEl = computed(() => search.value?.inputEl ?? null)

async function focus() {
  if (mobile.value) expanded.value = true
  await nextTick()
  search.value?.focus()
}

function close() {
  expanded.value = false
  trigger.value?.$el.focus()
}

function onEscape(event: KeyboardEvent) {
  if (expanded.value && !event.isComposing) close()
}

// Page and modal portals sit between two independently sized button groups.
// Reserve the larger side on both ends, without moving either group or the mobile second row.
watch(field, (el, _, onCleanup) => {
  const center = el?.parentElement
  const left = center?.previousElementSibling
  const right = center?.nextElementSibling
  if (!el || !center || !(left instanceof HTMLElement) || !(right instanceof HTMLElement)) return
  const balance = () => {
    const a = left.getBoundingClientRect()
    const b = right.getBoundingClientRect()
    const sameRow = center.getBoundingClientRect().top < Math.min(a.bottom, b.bottom)
    // Layout widths exclude the scale animation while an app window opens.
    const diff = sameRow ? right.offsetWidth - left.offsetWidth : 0
    el.style.marginLeft = Math.max(0, diff) + 'px'
    el.style.marginRight = Math.max(0, -diff) + 'px'
  }
  balance()
  if (typeof ResizeObserver === 'undefined') return
  const observer = new ResizeObserver(balance)
  for (const part of [left, center, right]) observer.observe(part)
  onCleanup(() => observer.disconnect())
}, { flush: 'post' })

watch(mobile, () => { expanded.value = false })
watch(expanded, (open, _, onCleanup) => {
  if (!open) return
  // Wait for the click so collapsing the second row cannot move the intended tap target.
  function dismiss(event: MouseEvent) {
    const path = event.composedPath()
    if (field.value && path.includes(field.value)) return
    if (!path.includes(trigger.value?.$el)) expanded.value = false
  }
  document.addEventListener('click', dismiss, true)
  onCleanup(() => document.removeEventListener('click', dismiss, true))
})

defineExpose({ focus, inputEl })
</script>
