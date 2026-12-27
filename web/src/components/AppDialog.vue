<template>
  <MyConfirmDialog>
    <div ref="content" class="app-dialog-content">
      <form v-if="input !== null" @submit.prevent="resolve(true)">
        <input
          ref="field"
          v-model="input"
          class="my-input"
          :aria-label="state.title"
          autocomplete="off"
        />
      </form>
      <p v-else class="whitespace-pre-wrap wrap-anywhere text-sm leading-relaxed text-zinc-300">
        {{ state.message }}
      </p>
    </div>
  </MyConfirmDialog>
</template>

<script setup lang="ts">
import { MyConfirmDialog } from '@mingyue-ui/vue'
import { onBeforeUnmount, ref, watch } from 'vue'
import { useAppDialog } from '@/composables/useAppDialog'

const { state, input, resolve } = useAppDialog()
const field = ref<HTMLInputElement>()
const content = ref<HTMLElement>()

// Keep shortcuts (especially Escape in a floating app) scoped to the top dialog.
watch([content, () => state.title], ([element], _, onCleanup) => {
  const dialog = element?.closest<HTMLElement>('[role="dialog"]')
  if (!dialog) return

  const previous = document.activeElement
  const controls = dialog.querySelectorAll<HTMLElement>('button, input')
  const first = controls[0]
  const last = controls[controls.length - 1]
  dialog.setAttribute('aria-label', state.title)
  const initial = field.value ?? dialog.querySelector<HTMLButtonElement>('button[data-size="sm"]')
  initial?.focus()
  field.value?.select()

  function onKeydown(event: KeyboardEvent) {
    // A click on the message can move focus back to body.
    if (event.key === 'Escape') {
      event.stopPropagation()
      if (!event.isComposing) {
        event.preventDefault()
        resolve(false)
      }
    } else if (!dialog?.contains(event.target as Node)) {
      event.stopPropagation()
      initial?.focus()
    } else if (event.key === 'Tab') {
      if (event.shiftKey && event.target === first) {
        event.preventDefault()
        last?.focus()
      } else if (!event.shiftKey && event.target === last) {
        event.preventDefault()
        first?.focus()
      }
    }
  }

  function stopShortcut(event: KeyboardEvent) {
    event.stopPropagation()
  }

  window.addEventListener('keydown', onKeydown, true)
  dialog.addEventListener('keydown', stopShortcut)
  onCleanup(() => {
    window.removeEventListener('keydown', onKeydown, true)
    dialog.removeEventListener('keydown', stopShortcut)
    if (previous instanceof HTMLElement && previous.isConnected) previous.focus({ preventScroll: true })
  })
}, { flush: 'post' })

onBeforeUnmount(() => resolve(false))
</script>

<style>
.my-modal-backdrop:has(.app-dialog-content) {
  z-index: 180;
}

.app-dialog-content {
  max-height: 55dvh;
  overflow-y: auto;
}
</style>
