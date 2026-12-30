import { defineAsyncComponent } from 'vue'
import { Bot, FolderOpen, Send, ShieldAlert, StickyNote, Terminal } from 'lucide-vue-next'
import { defineWidget } from './defineWidget'

function recordID(id: string) {
  return /^[1-9]\d*$/.test(id) && Number.isSafeInteger(Number(id))
}

export const appWidgets = [
  defineWidget({
    id: 'note', instances: 'per-target', title: 'notes.sticky', icon: StickyNote, corner: 'bottom-right',
    component: defineAsyncComponent(() => import('@/components/notes/FloatingNote.vue')),
    customFrame: true, accent: 'var(--my-warning-text)',
    validateTarget: id => /^[a-f0-9]{32}$/.test(id),
    storagePrefix: 'mingyue.sticky.', silent: true,
  }),
  defineWidget({
    id: 'approvals', title: 'widget.approvalsTitle', icon: ShieldAlert, corner: 'top-right',
    component: defineAsyncComponent(() => import('@/components/widgets/ApprovalsWidget.vue')),
    customFrame: true, accent: 'var(--my-warning-text)',
  }),
  defineWidget({
    id: 'anydrop', instances: 'per-target', title: 'widget.anydropTitle', icon: Send, corner: 'top-left',
    component: defineAsyncComponent(() => import('@/components/widgets/AnydropWidget.vue')),
    customFrame: true, validateTarget: recordID,
    defaultSize: { width: 352, height: 392 }, minSize: { width: 280, height: 184 },
  }),
  defineWidget({
    id: 'agent_task', instances: 'per-target', title: 'widget.agentTaskTitle', icon: Bot, corner: 'top-right',
    component: defineAsyncComponent(() => import('@/components/widgets/AgentTaskWidget.vue')),
    customFrame: true, validateTarget: recordID,
    defaultSize: { width: 360, height: 320 }, minSize: { width: 280, height: 176 },
  }),
  defineWidget({
    id: 'files', title: 'app.files.title', icon: FolderOpen, corner: 'top-left',
    component: defineAsyncComponent(() => import('@/components/widgets/FilesWidget.vue')),
    customFrame: true, defaultSize: { width: 352 }, minSize: { width: 280, height: 176 },
    validateTarget: path => !path || (path.startsWith('/') && path.length <= 4096 && !path.includes('\0')),
  }),
  defineWidget({
    id: 'terminal', instances: 'per-target', transientTarget: true,
    title: 'app.terminal.title', icon: Terminal, corner: 'bottom-left',
    component: defineAsyncComponent(() => import('@/components/widgets/TerminalWidget.vue')),
    customFrame: true, accent: 'var(--my-success-text)', darkSurface: true,
    // Legacy widgets have no ID and start disconnected, like a restored tab.
    validateTarget: id => /^(?:term-[0-9a-f]{32})?$/.test(id),
    defaultSize: { width: 576, height: 368 }, minSize: { width: 280, height: 176 },
  }),
] as const
