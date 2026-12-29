<template>
  <Teleport to="body">
    <div ref="bounds" class="widget-bounds" :data-layer="above ? 'pinned' : 'desktop'"
      :style="{ zIndex: above ? portalLayers.pinnedWidget : portalLayers.widget }"
      :inert="(!above && !!portal.activeModalAppPath) || undefined">
      <aside ref="card" class="floating-widget my-glass my-glass-popover" :class="{ folded: collapsed }"
        :aria-label="label" v-bind="$attrs"
        :style="{ left: point.x + 'px', top: point.y + 'px', visibility: ready ? 'visible' : 'hidden' }"
        @keydown.esc.stop>
        <header class="flex items-center px-2 gap-0.5">
          <div class="drag-handle flex items-center gap-1.5 min-w-0 flex-1" tabindex="0"
            role="group" :title="moveLabel" :aria-label="moveLabel"
            @pointerdown="start" @pointermove="move" @pointerup="finish"
            @lostpointercapture="finish" @keydown="nudge">
            <GripVertical class="size-4 shrink-0 text-muted" />
            <slot v-if="!collapsed" name="icon" />
            <h2 class="truncate text-sm font-semibold" :title="title">{{ title }}</h2>
          </div>
          <MyButton variant="ghost" size="icon-sm" :title="layerLabel" :aria-label="layerLabel"
            :aria-pressed="above" @click="emit('layer')">
            <Pin class="size-4" :class="{ 'fill-current my-accent-text': above }" />
          </MyButton>
          <slot name="actions" />
          <MyButton variant="ghost" size="icon-sm" :title="foldLabel" :aria-label="foldLabel"
            :aria-expanded="!collapsed" @click="emit('fold')">
            <component :is="collapsed ? ChevronDown : Minus" class="size-4" />
          </MyButton>
          <MyButton variant="ghost" size="icon-sm" :title="closeLabel" :aria-label="closeLabel"
            @click="emit('close')"><X class="size-4" /></MyButton>
        </header>
        <slot v-if="!collapsed" />
      </aside>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { MyButton } from '@mingyue-ui/vue'
import { ChevronDown, GripVertical, Minus, Pin, X } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { portalLayers } from '@/utils/portalLayers'
import { useFloatingPosition } from '@/composables/useFloatingPosition'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  label: string
  title: string
  moveLabel: string
  foldLabel: string
  closeLabel: string
  above: boolean
  collapsed: boolean
  position: { x: number; y: number } | null
}>()
const emit = defineEmits<{
  move: [position: { x: number; y: number }]
  layer: []
  fold: []
  close: []
}>()

const { t } = useI18n()
const portal = usePortalStore()
const layerLabel = computed(() => t(props.above ? 'widget.unpin' : 'widget.pin'))
const card = ref<HTMLElement>()
const bounds = ref<HTMLElement>()
const { point, ready, start, move, finish, nudge } = useFloatingPosition(
  bounds, card, () => props.position, point => emit('move', point),
)
</script>

<style scoped>
.widget-bounds {
  position: fixed;
  inset: calc(var(--my-safe-top) + .5rem) calc(var(--my-safe-right) + .5rem)
    calc(var(--my-safe-bottom) + .5rem) calc(var(--my-safe-left) + .5rem);
  pointer-events: none;
}
html[data-keyboard] .widget-bounds {
  top: calc(var(--keyboard-top) + .5rem);
  bottom: auto;
  height: calc(var(--keyboard-height) - 1rem);
}
.floating-widget {
  position: absolute;
  pointer-events: auto;
  display: flex;
  flex-direction: column;
  width: min(19.5rem, 100%);
  max-height: min(24rem, 58dvh, 100%);
  border-radius: 1.125rem;
  overflow: hidden;
  color: var(--my-fg);
  --my-lg-popover-alpha: .96;
}
.floating-widget.folded { width: min(17.25rem, 100%); }
header {
  background: color-mix(in srgb, var(--widget-accent, var(--my-accent-top)) 9%, transparent);
  user-select: none;
  flex: none;
}
.drag-handle {
  min-height: 2.875rem;
  cursor: grab;
  touch-action: none;
  border-radius: .75rem;
}
.drag-handle:active { cursor: grabbing; }
.drag-handle:focus-visible { outline: 2px solid var(--my-accent-top); outline-offset: -2px; }
</style>
