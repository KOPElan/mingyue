<template>
  <component v-for="widget in widgets.items" :is="registry[widget.kind]"
    :key="widget.kind" :widget="widget" />
</template>

<script setup lang="ts">
import { defineAsyncComponent, type Component } from 'vue'
import { useWidgetStore, type WidgetKind } from '@/stores/widgets'

const widgets = useWidgetStore()
// Only mount requested widgets. In particular, the portal does not eagerly load xterm.
const registry = {
  note: defineAsyncComponent(() => import('@/components/notes/FloatingNote.vue')),
  approvals: defineAsyncComponent(() => import('./ApprovalsWidget.vue')),
  files: defineAsyncComponent(() => import('./FilesWidget.vue')),
  terminal: defineAsyncComponent(() => import('./TerminalWidget.vue')),
} satisfies Record<WidgetKind, Component>
</script>
