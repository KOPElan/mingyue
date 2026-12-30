import { Bot, FilePlus2, FolderGit2, FolderOpen, House, ListTodo, NotebookPen, Terminal, type LucideIcon } from 'lucide-vue-next'
import type { PortalApp, Schemas } from '@/api/client'
import { localizeAppSubtitle, localizeAppTitle, localizeCategory, t, type MessageKey } from '@/i18n'
import { normalizeCoreAppPath } from '@/utils/coreApps'
import { systemNavigation } from '@/utils/systemNavigation'
import { parseAppTarget } from '@/composables/useAppNavigation'

export interface SearchEntry {
  id: string
  title: string
  subtitle?: string
  badge?: string
  icon?: LucideIcon
  app?: PortalApp
  keywords?: string[]
  open: () => void
}

export interface SearchGroup {
  label: MessageKey
  items: SearchEntry[]
}

interface Actions {
  visit: (path: string) => void
  openTarget: (target: string) => void
  launch: (app: PortalApp) => void
  newTask: () => void
}

// The palette renders groups only. Each source decides what to show and how to
// open it. No URL, function or command name is taken from a server result.
type Result = Schemas['SearchItem']
interface RecordSource {
  label: MessageKey
  icon: LucideIcon
  link: (encodedID: string) => string
  context?: (item: Result) => string
}

const recordSources: Record<Result['kind'], RecordSource> = {
  note: { label: 'app.notes.title', icon: NotebookPen, link: id => '/apps/notes?note=' + id },
  agent_project: { label: 'palette.projects', icon: FolderGit2, link: id => '/apps/agents?project=' + id },
  agent_task: {
    label: 'palette.tasks', icon: ListTodo, link: id => '/apps/agents?task=' + id,
    context: item => item.project,
  },
}

export function recordGroups(results: Result[], openTarget: Actions['openTarget']): SearchGroup[] {
  return Object.entries(recordSources).map(([kind, source]) => {
    const items: SearchEntry[] = []
    for (const item of results) {
      if (item.kind !== kind) continue
      const link = source.link(encodeURIComponent(item.id))
      if (!parseAppTarget(link)) continue
      const title = item.title.trim() || item.snippet || t('notes.untitled')
      const subtitle = [source.context?.(item), item.snippet !== title && item.snippet].filter(Boolean).join(' · ')
      items.push({
        id: kind + '-' + item.id, title, subtitle, icon: source.icon,
        badge: item.archived ? t('notes.archived') : undefined,
        open: () => openTarget(link),
      })
    }
    return { label: source.label, items }
  })
}

export function localGroups(apps: PortalApp[], actions: Actions): SearchGroup[] {
  const shortcuts: SearchEntry[] = [
    { id: 'new-note', title: t('notes.new'), icon: FilePlus2, keywords: ['note', 'memo'],
      open: () => actions.openTarget('/apps/notes?new=1') },
    { id: 'new-task', title: t('palette.newTask'), icon: Bot, keywords: [t('agents.newTask'), 'task'],
      open: actions.newTask },
  ]
  // File and terminal shortcuts also match custom names and app descriptions.
  // Preserve the configured launch behavior without showing duplicate rows.
  const quickApps = [
    { path: '/apps/terminal', title: t('palette.openTerminal'), icon: Terminal },
    { path: '/apps/files', title: t('palette.openFiles'), icon: FolderOpen },
  ]
  const entries: SearchEntry[] = []
  for (const { path, title, icon } of quickApps) {
    const app = apps.find(a => normalizeCoreAppPath(a.url) === path)
    shortcuts.push({
      id: path, title, icon,
      keywords: app ? [path, app.title, localizeAppSubtitle(app), app.category] : [path],
      open: () => app ? actions.launch(app) : actions.openTarget(path),
    })
  }
  for (const app of apps) {
    if (quickApps.some(({ path }) => path === normalizeCoreAppPath(app.url))) continue
    entries.push({
      id: 'app-' + app.id, app, title: localizeAppTitle(app), subtitle: localizeAppSubtitle(app),
      badge: localizeCategory(app.category), keywords: [app.title, app.category],
      open: () => actions.launch(app),
    })
  }
  entries.push({
    id: 'home', title: t('palette.homeTitle'), subtitle: t('palette.homeSub'),
    badge: t('palette.portalBadge'), icon: House, open: () => actions.visit('/'),
  })
  return [
    { label: 'palette.actions', items: shortcuts },
    { label: 'palette.apps', items: entries },
    {
      label: 'palette.settingsBadge',
      items: systemNavigation.map(section => ({
        id: section.to, title: t(section.labelKey), icon: section.icon,
        subtitle: section.description && t(section.description),
        open: () => actions.visit(section.to),
      })),
    },
  ]
}
