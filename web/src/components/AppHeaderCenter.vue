<template>
  <MyHeaderPortal position="center">
    <div ref="content" class="flex min-w-0 w-full justify-center">
      <slot />
    </div>
  </MyHeaderPortal>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { MyHeaderPortal } from '@mingyue-ui/vue'

const content = ref<HTMLElement | null>(null)

// Page and modal portals sit between two independently sized button groups.
// Reserve the larger side on both ends, without moving either group or the mobile second row.
watch(content, (el, _, onCleanup) => {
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
</script>
