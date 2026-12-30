<template>
  <div ref="bounds" v-show="visible" class="widget-bounds" :class="{ docked: reserveDock }" :data-layer="widget.above ? 'pinned' : 'desktop'"
    :style="{ zIndex }" :inert="(!widget.above && !!portal.activeModalAppPath) || undefined">
    <aside ref="card" class="floating-widget my-glass my-glass-popover" :class="{ folded: widget.collapsed, 'dark-surface': definition.darkSurface }"
      :data-widget="widget.kind" :aria-label="title || name" v-bind="$attrs"
      :style="{
        left: point.x + 'px', top: point.y + 'px', '--widget-width': (definition.defaultSize?.width ?? 312) / 16 + 'rem',
        '--widget-height': definition.defaultSize?.height ? definition.defaultSize.height / 16 + 'rem' : undefined,
        '--widget-accent': definition.accent,
        visibility: ready ? 'visible' : 'hidden',
        width: size ? size.width + 'px' : undefined, height: size ? size.height + 'px' : undefined,
        maxHeight: size ? '100%' : definition.defaultSize?.height ? 'min(72dvh, 100%)' : undefined,
      }"
      @pointerdown.capture="widgets.raise(widget.kind, widget.target)" @focusin="widgets.raise(widget.kind, widget.target)" @keydown.esc.stop>
      <header class="flex items-center px-2 gap-0.5">
        <div class="drag-handle flex items-center gap-1.5 min-w-0 flex-1" tabindex="0"
          role="group" :title="t('widget.move')" :aria-label="t('widget.move')"
          @pointerdown="start" @pointermove="move" @pointerup="finish" @pointercancel="finish"
          @lostpointercapture="finish" @keydown="nudge">
          <GripVertical class="size-4 shrink-0 text-muted" />
          <component :is="definition.icon" class="widget-icon size-4 shrink-0" />
          <h2 class="truncate text-sm font-semibold" :title="title || name">{{ title || name }}</h2>
        </div>
        <slot v-if="!widget.collapsed" name="actions" />
        <MyButton variant="ghost" size="icon-sm" :title="layerLabel" :aria-label="layerLabel"
          :aria-pressed="widget.above" @click="changeLayer">
          <Pin class="size-4" :class="{ 'fill-current my-accent-text': widget.above }" />
        </MyButton>
        <MyButton v-if="definition.customFrame || definition.openApp" variant="ghost" size="icon-sm"
          :title="launchLabel" :aria-label="launchLabel" @click="emit('open')">
          <ArrowUpRight class="size-4" />
        </MyButton>
        <MyButton variant="ghost" size="icon-sm" :title="foldLabel" :aria-label="foldLabel"
          :aria-expanded="!widget.collapsed" @click="widgets.fold(widget.kind, widget.target)">
          <component :is="widget.collapsed ? ChevronDown : Minus" class="size-4" />
        </MyButton>
        <MyButton variant="ghost" size="icon-sm" :title="t('widget.close')" :aria-label="t('widget.close')"
          @click="dismiss"><X class="size-4" /></MyButton>
      </header>
      <!-- Folding must not unmount live terminal sessions. -->
      <div v-show="!widget.collapsed" class="flex flex-col flex-1 min-h-0"><slot /></div>
      <div v-if="!widget.collapsed" class="resize-handle" role="group" tabindex="0"
        :title="t('widget.resize')" :aria-label="t('widget.resize')"
        @pointerdown="start($event, 'resize')" @pointermove="move" @pointerup="finish"
        @pointercancel="finish" @lostpointercapture="finish" @keydown="nudge($event, 'resize')"
        @dblclick="resetSize" @keydown.enter.stop.prevent="resetSize">
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor"
          stroke-width="1.7" stroke-linecap="round" aria-hidden="true">
          <path d="M2 14 14 2M8 14l6-6" />
        </svg>
      </div>
    </aside>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import { MyButton } from '@mingyue-ui/vue'
import { ArrowUpRight, ChevronDown, GripVertical, Minus, Pin, X } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { useWidgetStore, widgetKey, type WidgetInstance } from '@/stores/widgets'
import { useWidget } from '@/widgets/useWidget'
import { useFloatingPosition } from '@/composables/useFloatingPosition'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  widget: WidgetInstance
  title?: string
  openLabel?: string
  onDismiss?: () => void
}>()
const emit = defineEmits<{ open: [] }>()

const { t } = useI18n()
const route = useRoute()
const portal = usePortalStore()
const toast = useToastStore()
const widgets = useWidgetStore()
const { definition, close } = useWidget(() => props.widget.kind, () => props.widget.target)
const name = computed(() => t(definition.value.title))
const visible = computed(() => props.widget.above || route.name === 'portal-home')
const reserveDock = computed(() => portal.customizeMode || (!portal.effectiveDockAutoHide &&
  !route.path.startsWith('/apps/') && !(portal.activeModalAppPath && portal.modalMaximized)))
const zIndex = computed(() => widgets.stack.indexOf(widgetKey(props.widget)) + 1)
const layerLabel = computed(() => t(props.widget.above ? 'widget.unpin' : 'widget.pin'))
const foldLabel = computed(() => t(props.widget.collapsed ? 'widget.expand' : 'widget.fold'))
const launchLabel = computed(() => props.openLabel || t('widget.open', { name: name.value }))
const card = ref<HTMLElement>()
const bounds = ref<HTMLElement>()
const { point, size, ready, start, move, finish, nudge } = useFloatingPosition(bounds, card, {
  widget: () => props.widget,
  minimum: definition.value.minSize ?? { width: 280, height: 112 },
  move: position => widgets.move(props.widget.kind, position, props.widget.target),
  resize: (size, anchor) => widgets.resize(props.widget.kind, size, anchor, props.widget.target),
  initial: ({ x, y }, width) => {
    // On small screens cascade in mount order. Raising a card must not move
    // it or make another card's handle jump out from under the pointer.
    const top = width < 640 ? 100 : 72
    const start = portal.customizeMode ? top + (width < 960 ? 140 : 88) : top
    if (width < 640 || (width < 960 && widgets.items.length > 1)) {
      const index = widgets.items.findIndex(item => widgetKey(item) === widgetKey(props.widget))
      return { x: Math.round(x / 2), y: start + Math.max(0, index) * 52 }
    }
    const { corner, offset } = widgets.placement(props.widget.kind, props.widget.target)
    const bottom = y - (reserveDock.value ? 6 : 86)
    return {
      x: corner.endsWith('right') ? x - 12 - offset : 12 + offset,
      y: corner.startsWith('bottom') ? bottom - offset : start + offset,
    }
  },
})

function resetSize() {
  widgets.resize(props.widget.kind, null, undefined, props.widget.target)
}

function changeLayer() {
  widgets.toggleLayer(props.widget.kind, props.widget.target)
  if (!props.widget.above && (!visible.value || portal.activeModalAppPath)) toast.info(t('widget.onDesktop'))
}

function dismiss() {
  if (props.onDismiss) props.onDismiss()
  else close()
}
</script>

<style scoped>
.widget-bounds {
  position: fixed;
  inset: calc(var(--my-safe-top) + .5rem) calc(var(--my-safe-right) + .5rem)
    calc(var(--my-safe-bottom) + .5rem) calc(var(--my-safe-left) + .5rem);
  pointer-events: none;
}
.widget-bounds.docked { bottom: calc(var(--my-safe-bottom) + 5.5rem); }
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
  width: min(var(--widget-width), 100%);
  height: var(--widget-height, auto);
  max-height: min(24rem, 58dvh, 100%);
  border-radius: 1.125rem;
  overflow: hidden;
  color: var(--my-fg);
  --my-lg-popover-alpha: .96;
}
.floating-widget.folded { width: min(18rem, 100%); height: auto; }
.widget-icon { color: var(--widget-accent, var(--my-accent-top)); }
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
.resize-handle {
  position: absolute;
  bottom: 0;
  right: 0;
  width: 1.75rem;
  height: 1.75rem;
  display: grid;
  place-items: center;
  clip-path: polygon(75% 0, 100% 0, 100% 100%, 0 100%, 0 75%);
  cursor: nwse-resize;
  touch-action: none;
  user-select: none;
  color: var(--my-fg-muted);
}
:where(.floating-widget.dark-surface) .resize-handle { color: var(--color-zinc-400); }
.resize-handle:is(:hover, :focus-visible, :active) {
  background: color-mix(in srgb, var(--my-accent-top) 18%, transparent);
  color: var(--my-accent-top);
}
@media (pointer: coarse) {
  .resize-handle { width: 2.25rem; height: 2.25rem; }
}
</style>
