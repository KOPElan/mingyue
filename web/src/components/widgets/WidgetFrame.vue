<template>
  <Teleport to="body">
    <div ref="bounds" v-show="visible" class="widget-bounds" :data-layer="widget.above ? 'pinned' : 'desktop'"
      :style="{ zIndex }" :inert="(!widget.above && !!portal.activeModalAppPath) || undefined">
      <aside ref="card" class="floating-widget my-glass my-glass-popover" :class="{ folded: widget.collapsed }"
        :data-widget="widget.kind" :aria-label="name" v-bind="$attrs"
        :style="{ left: point.x + 'px', top: point.y + 'px', visibility: ready ? 'visible' : 'hidden' }"
        @pointerdown.capture="widgets.raise(widget.kind)" @focusin="widgets.raise(widget.kind)" @keydown.esc.stop>
        <header class="flex items-center px-2 gap-0.5">
          <div class="drag-handle flex items-center gap-1.5 min-w-0 flex-1" tabindex="0"
            role="group" :title="t('widget.move')" :aria-label="t('widget.move')"
            @pointerdown="start" @pointermove="move" @pointerup="finish" @pointercancel="finish"
            @lostpointercapture="finish" @keydown="nudge">
            <GripVertical class="size-4 shrink-0 text-muted" />
            <component :is="icon" class="widget-icon size-4 shrink-0" />
            <h2 class="truncate text-sm font-semibold" :title="title">{{ title }}</h2>
          </div>
          <slot v-if="!widget.collapsed" name="actions" />
          <MyButton variant="ghost" size="icon-sm" :title="layerLabel" :aria-label="layerLabel"
            :aria-pressed="widget.above" @click="changeLayer">
            <Pin class="size-4" :class="{ 'fill-current my-accent-text': widget.above }" />
          </MyButton>
          <MyButton variant="ghost" size="icon-sm" :title="launchLabel" :aria-label="launchLabel" @click="emit('open')">
            <ArrowUpRight class="size-4" />
          </MyButton>
          <MyButton variant="ghost" size="icon-sm" :title="foldLabel" :aria-label="foldLabel"
            :aria-expanded="!widget.collapsed" @click="widgets.fold(widget.kind)">
            <component :is="widget.collapsed ? ChevronDown : Minus" class="size-4" />
          </MyButton>
          <MyButton variant="ghost" size="icon-sm" :title="t('widget.close')" :aria-label="t('widget.close')"
            @click="dismiss"><X class="size-4" /></MyButton>
        </header>
        <!-- Folding must not unmount live terminal sessions. -->
        <div v-show="!widget.collapsed" class="flex flex-col flex-1 min-h-0"><slot /></div>
      </aside>
    </div>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, ref, type Component } from 'vue'
import { useRoute } from 'vue-router'
import { MyButton } from '@mingyue-ui/vue'
import { ArrowUpRight, ChevronDown, GripVertical, Minus, Pin, X } from 'lucide-vue-next'
import { useI18n } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { useWidgetStore, widgetNames, type WidgetInstance } from '@/stores/widgets'
import { portalLayers } from '@/utils/portalLayers'
import { useFloatingPosition } from '@/composables/useFloatingPosition'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  widget: WidgetInstance
  title: string
  icon: Component
  openLabel?: string
  onDismiss?: () => void
}>()
const emit = defineEmits<{ open: [] }>()

const { t } = useI18n()
const route = useRoute()
const portal = usePortalStore()
const toast = useToastStore()
const widgets = useWidgetStore()
const name = computed(() => t(widgetNames[props.widget.kind]))
const visible = computed(() => props.widget.above || route.name === 'portal-home')
const zIndex = computed(() => {
  const base = props.widget.above ? portalLayers.pinnedWidget : portalLayers.widget
  return base + Math.max(0, widgets.stack.indexOf(props.widget.kind))
})
const layerLabel = computed(() => t(props.widget.above ? 'widget.unpin' : 'widget.pin'))
const foldLabel = computed(() => t(props.widget.collapsed ? 'widget.expand' : 'widget.fold'))
const launchLabel = computed(() => props.openLabel || t('widget.open', { name: name.value }))
const card = ref<HTMLElement>()
const bounds = ref<HTMLElement>()
const { point, ready, start, move, finish, nudge } = useFloatingPosition(
  bounds, card, () => props.widget.position, point => widgets.move(props.widget.kind, point),
  ({ x, y }, width) => {
    // On small screens cascade in mount order. Raising a card must not move
    // it or make another card's handle jump out from under the pointer.
    if (width < 960 && widgets.items.length > 1) {
      const index = widgets.items.findIndex(item => item.kind === props.widget.kind)
      return { x: Math.round(x / 2), y: (width < 640 ? 100 : 72) + Math.max(0, index) * 52 }
    }
    switch (props.widget.kind) {
      case 'approvals': return { x: x - 12, y: 72 }
      case 'files': return { x: 12, y: 72 }
      case 'terminal': return { x: 12, y: y - 86 }
      case 'note': return { x: x - 12, y: y - 86 }
    }
  },
)

function changeLayer() {
  widgets.toggleLayer(props.widget.kind)
  if (!props.widget.above && (!visible.value || portal.activeModalAppPath)) toast.info(t('widget.onDesktop'))
}

function dismiss() {
  if (props.onDismiss) props.onDismiss()
  else widgets.close(props.widget.kind)
}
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
.floating-widget[data-widget=files] { width: min(22rem, 100%); }
.floating-widget[data-widget=terminal] {
  width: min(36rem, 100%);
  height: 23rem;
  max-height: min(72dvh, 100%);
  --widget-accent: var(--my-success-text);
}
.floating-widget[data-widget=approvals], .floating-widget[data-widget=note] {
  --widget-accent: var(--my-warning-text);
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
</style>
