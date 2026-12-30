<template>
  <!-- Scope the per-widget order to its layer, regardless of how many cards are open.
       Both layers sit outside the portal's glass and scrolling containers. -->
  <Teleport to="body">
    <div id="desktop-widgets" class="widget-layer" :style="{ zIndex: portalLayers.widget }" />
    <div id="pinned-widgets" class="widget-layer" :style="{ zIndex: portalLayers.pinnedWidget }" />
  </Teleport>
  <Teleport v-for="{ widget, definition } in entries" :key="widgetKey(widget)"
    :to="widget.above ? '#pinned-widgets' : '#desktop-widgets'">
    <component v-if="definition.customFrame" :is="definition.component" :widget="widget" />
    <WidgetFrame v-else :widget="widget" @open="launch(definition, widget.target)">
      <div class="widget-content flex-1 min-h-0 overflow-auto overscroll-contain p-4">
        <component :is="definition.component"
          v-bind="typeof definition.props === 'function' ? definition.props(widget.target) : definition.props" />
      </div>
    </WidgetFrame>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppNavigation } from '@/composables/useAppNavigation'
import { useWidgetStore, widgetKey } from '@/stores/widgets'
import { portalLayers } from '@/utils/portalLayers'
import { widgetRegistry } from '@/widgets/registry'
import type { WidgetDefinition } from '@/widgets/defineWidget'
import WidgetFrame from './WidgetFrame.vue'

const widgets = useWidgetStore()
const { openAppTarget } = useAppNavigation()
const entries = computed(() => widgets.items.map(widget => ({ widget, definition: widgetRegistry[widget.kind] })))

function launch(definition: WidgetDefinition, target: string) {
  if (definition.customFrame || !definition.openApp) return
  const path = definition.openApp
  openAppTarget(typeof path === 'function' ? path(target) : path)
}
</script>

<style scoped>
.widget-layer {
  position: fixed;
  inset: 0;
  pointer-events: none;
}
.widget-content { overflow-x: hidden; }
</style>
