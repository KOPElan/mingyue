import { defineAsyncComponent, type Component } from 'vue'
import type { MessageKey } from '@/i18n'

export interface CoreAppDefinition {
  path: string
  titleKey: MessageKey
  subtitleKey: MessageKey
  icon: string
  accent: string
  component: Component
}

export const CORE_APPS: Record<string, CoreAppDefinition> = {
  '/apps/files': {
    path: '/apps/files',
    titleKey: 'app.files.title',
    subtitleKey: 'app.files.subtitle',
    icon: 'folder-open',
    accent: 'amber',
    component: defineAsyncComponent(() => import('@/pages/FilesPage.vue')),
  },
  '/apps/anydrop': {
    path: '/apps/anydrop',
    titleKey: 'app.anydrop.title',
    subtitleKey: 'app.anydrop.subtitle',
    icon: 'send',
    accent: 'violet',
    component: defineAsyncComponent(() => import('@/pages/AnydropPage.vue')),
  },
  '/apps/notes': {
    path: '/apps/notes',
    titleKey: 'app.notes.title',
    subtitleKey: 'app.notes.subtitle',
    icon: 'notebook-pen',
    accent: 'amber',
    component: defineAsyncComponent(() => import('@/pages/NotesPage.vue')),
  },
  '/apps/docker': {
    path: '/apps/docker',
    titleKey: 'app.docker.title',
    subtitleKey: 'app.docker.subtitle',
    icon: 'box',
    accent: 'cyan',
    component: defineAsyncComponent(() => import('@/pages/DockerPage.vue')),
  },
  '/apps/disks': {
    path: '/apps/disks',
    titleKey: 'app.disks.title',
    subtitleKey: 'app.disks.subtitle',
    icon: 'hard-drive',
    accent: 'emerald',
    component: defineAsyncComponent(() => import('@/pages/DisksPage.vue')),
  },
  '/apps/shares': {
    path: '/apps/shares',
    titleKey: 'app.shares.title',
    subtitleKey: 'app.shares.subtitle',
    icon: 'share-2',
    accent: 'indigo',
    component: defineAsyncComponent(() => import('@/pages/SharesPage.vue')),
  },
  '/apps/terminal': {
    path: '/apps/terminal',
    titleKey: 'app.terminal.title',
    subtitleKey: 'app.terminal.subtitle',
    icon: 'terminal',
    accent: 'obsidian',
    component: defineAsyncComponent(() => import('@/pages/TerminalPage.vue')),
  },
  '/apps/ops': {
    path: '/apps/ops',
    titleKey: 'app.ops.title',
    subtitleKey: 'app.ops.subtitle',
    icon: 'activity',
    accent: 'rose',
    component: defineAsyncComponent(() => import('@/pages/OpsPage.vue')),
  },
  '/apps/cron': {
    path: '/apps/cron',
    titleKey: 'app.cron.title',
    subtitleKey: 'app.cron.subtitle',
    icon: 'clock',
    accent: 'teal',
    component: defineAsyncComponent(() => import('@/pages/CronPage.vue')),
  },
  '/apps/agents': {
    path: '/apps/agents',
    titleKey: 'app.agents.title',
    subtitleKey: 'app.agents.subtitle',
    icon: 'bot',
    accent: 'violet',
    component: defineAsyncComponent(() => import('@/pages/AgentsPage.vue')),
  },
  '/apps/all': {
    path: '/apps/all',
    titleKey: 'app.all.title',
    subtitleKey: 'app.all.subtitle',
    icon: 'layout-grid',
    accent: 'indigo',
    component: defineAsyncComponent(() => import('@/pages/AllAppsPage.vue')),
  },
  '/apps/store': {
    path: '/apps/store',
    titleKey: 'app.store.title',
    subtitleKey: 'app.store.subtitle',
    icon: 'shopping-bag',
    accent: 'sky',
    component: defineAsyncComponent(() => import('@/pages/AppStorePage.vue')),
  },
}

export function normalizeCoreAppPath(rawUrl: string): string | null {
  const path = rawUrl.trim()
  if (path === '/apps/storage' || path === '/workspace/storage') {
    return '/apps/disks'
  }
  if (path.startsWith('/workspace/')) {
    const mapped = '/apps/' + path.slice('/workspace/'.length)
    if (mapped in CORE_APPS) return mapped
  }
  if (path in CORE_APPS) {
    return path
  }
  return null
}

export function getCoreApp(rawUrl: string | null | undefined): CoreAppDefinition | null {
  if (!rawUrl) return null
  const normalized = normalizeCoreAppPath(rawUrl)
  if (!normalized) return null
  return CORE_APPS[normalized] ?? null
}
