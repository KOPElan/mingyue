<template>
  <MyPopover v-model:open="open" :placement="placement" :offset="offset">
    <template #trigger>
      <span ref="anchor" class="inline-flex" @keydown="onTriggerKey">
        <slot name="trigger" :open="open" />
      </span>
    </template>
    <div
      ref="panel"
      :role="info ? 'group' : 'menu'"
      :aria-label="label"
      class="max-w-[calc(100vw-1rem)] overflow-y-auto"
      :class="[info ? '' : 'my-menu', panelClass]"
      @keydown="onPanelKey"
      @click.capture="beforeSelect"
      @click="onSelect"
    >
      <slot />
    </div>
  </MyPopover>
</template>

<script setup lang="ts">
import { MyPopover, type MyPopoverPlacement } from '@mingyue-ui/vue'
import { nextTick, ref, watch } from 'vue'

withDefaults(defineProps<{
  label: string
  placement?: MyPopoverPlacement
  offset?: number
  panelClass?: string
  info?: boolean
}>(), { placement: 'bottom-end', offset: 8 })

const open = defineModel<boolean>('open', { default: false })
const anchor = ref<HTMLElement | null>(null)
const panel = ref<HTMLElement | null>(null)
let startAtEnd = false

function items() {
  return Array.from(panel.value?.querySelectorAll<HTMLElement>('button:not(:disabled), a[href]') ?? [])
}

function focusTrigger() {
  anchor.value?.querySelector<HTMLElement>('button, a[href]')?.focus({ preventScroll: true })
}

function onTriggerKey(event: KeyboardEvent) {
  if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  event.preventDefault()
  startAtEnd = event.key === 'ArrowUp'
  open.value = true
}

function isAction(event: MouseEvent) {
  return event.target instanceof Element && event.target.closest('[role="menuitem"]:not(:disabled)')
}

function beforeSelect(event: MouseEvent) {
  // A dialog may mount during the target's click handler and record the current focus.
  if (isAction(event) && panel.value?.contains(document.activeElement)) focusTrigger()
}

function onSelect(event: MouseEvent) {
  // Keep the item mounted through its own click handler.
  if (isAction(event)) open.value = false
}

function onPanelKey(event: KeyboardEvent) {
  if (event.isComposing || event.defaultPrevented) return
  if (event.key === 'Tab') {
    focusTrigger()
    open.value = false
    return
  }
  const buttons = items()
  if (!buttons.length) return
  const index = buttons.indexOf(document.activeElement as HTMLElement)
  const destinations: Record<string, number> = {
    Home: 0,
    End: buttons.length - 1,
    ArrowDown: (index + 1) % buttons.length,
    ArrowUp: (index + buttons.length - 1) % buttons.length,
  }
  const next = destinations[event.key]
  if (next === undefined) return
  event.preventDefault()
  buttons[next]?.focus()
}

// Escape must not propagate to the application window behind the teleported panel.
function onEscape(event: KeyboardEvent) {
  if (event.key !== 'Escape' || event.defaultPrevented) return
  event.stopPropagation()
  if (event.isComposing) return
  event.preventDefault()
  open.value = false
  if (panel.value?.contains(document.activeElement)) focusTrigger()
}

watch(panel, (element, _, cleanup) => {
  if (!element) return
  window.addEventListener('keydown', onEscape, true)
  cleanup(() => window.removeEventListener('keydown', onEscape, true))
  void nextTick(() => {
    if (open.value && element === panel.value && anchor.value?.contains(document.activeElement)) {
      items().at(startAtEnd ? -1 : 0)?.focus({ preventScroll: true })
    }
    startAtEnd = false
  })
})
</script>
