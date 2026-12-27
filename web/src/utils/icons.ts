export interface BuiltinIconOption {
  value: string
  label: string
  keywords: string
}

export const BUILTIN_ICONS: BuiltinIconOption[] = [
  { value: 'globe', label: '网页服务 (Globe)', keywords: 'web browser url link site' },
  { value: 'tv', label: '影音媒体 (TV)', keywords: 'media video stream plex jellyfin emby' },
  { value: 'server', label: '服务器 (Server)', keywords: 'host machine node linux' },
  { value: 'box', label: '容器服务 (Box)', keywords: 'docker container pod package' },
  { value: 'folder-open', label: '文件目录 (Folder)', keywords: 'files storage dir explorer' },
  { value: 'hard-drive', label: '磁盘管理 (Drive)', keywords: 'disk hdd ssd mount storage' },
  { value: 'share-2', label: '共享管理 (Share)', keywords: 'samba nfs smb share network' },
  { value: 'send', label: '快传通信 (Send)', keywords: 'anydrop transfer chat send' },
  { value: 'shield-check', label: '安全守护 (Shield)', keywords: 'security auth guard privilege' },
  { value: 'terminal', label: '终端工具 (Terminal)', keywords: 'shell ssh cli console bash' },
  { value: 'activity', label: '运维监控 (Activity)', keywords: 'ops monitor pulse metrics' },
  { value: 'clock', label: '计划任务 (Clock)', keywords: 'cron schedule timer job' },
  { value: 'database', label: '数据库 (Database)', keywords: 'db sql postgres mysql redis' },
  { value: 'cloud', label: '私有云 (Cloud)', keywords: 'nextcloud owncloud drive sync' },
  { value: 'code', label: '开发工具 (Code)', keywords: 'git gitea vscode dev' },
  { value: 'film', label: '电影库 (Film)', keywords: 'movie cinema video' },
  { value: 'music', label: '音乐库 (Music)', keywords: 'audio navidrome spotify' },
  { value: 'cpu', label: '计算节点 (CPU)', keywords: 'compute processor ai gpu' },
  { value: 'settings', label: '系统设置 (Settings)', keywords: 'config preferences gear' },
  { value: 'layout-grid', label: '应用矩阵 (Grid)', keywords: 'apps launchpad dashboard' },
  { value: 'shopping-bag', label: '应用商店 (Store)', keywords: 'app store market shop install' },
]

export const DASHBOARD_ICON_PREFIX = 'di:'

export function isLibraryIcon(icon?: string | null): boolean {
  return Boolean(icon && icon.startsWith(DASHBOARD_ICON_PREFIX) && icon.length > DASHBOARD_ICON_PREFIX.length)
}

export function isImageURLIcon(icon?: string | null): boolean {
  if (!icon) return false
  const trimmed = icon.trim()
  return (
    trimmed.startsWith('/api/v1/') ||
    trimmed.startsWith('https://') ||
    trimmed.startsWith('http://')
  )
}

export function isImageIcon(icon?: string | null): boolean {
  return isLibraryIcon(icon) || isImageURLIcon(icon)
}

export function resolveIconImageURL(icon?: string | null): string {
  if (!icon) return ''
  const trimmed = icon.trim()
  if (isImageURLIcon(trimmed)) return trimmed
  if (isLibraryIcon(trimmed)) return libraryIconURL(trimmed)
  return ''
}

export function libraryIconSlug(icon: string): string {
  return icon.startsWith(DASHBOARD_ICON_PREFIX)
    ? icon.slice(DASHBOARD_ICON_PREFIX.length).trim().toLowerCase()
    : icon.trim().toLowerCase()
}

export function libraryIconURL(iconOrSlug: string): string {
  const slug = libraryIconSlug(iconOrSlug)
  return `/api/v1/icons/dashboard/${encodeURIComponent(slug)}.svg`
}

export function formatIconLabel(icon?: string | null): string {
  if (!icon) return 'globe'
  if (isLibraryIcon(icon)) {
    return libraryIconSlug(icon)
  }
  const found = BUILTIN_ICONS.find((i) => i.value === icon)
  return found ? found.label : icon
}

export interface AccentOption {
  value: string
  label: string
}

export const BUILTIN_ACCENT_OPTIONS: AccentOption[] = [
  { value: 'sky', label: 'Sky' },
  { value: 'indigo', label: 'Indigo' },
  { value: 'cyan', label: 'Cyan' },
  { value: 'teal', label: 'Teal' },
  { value: 'violet', label: 'Violet' },
  { value: 'emerald', label: 'Emerald' },
  { value: 'amber', label: 'Amber' },
  { value: 'rose', label: 'Rose' },
  { value: 'obsidian', label: 'Obsidian' },
  { value: 'slate', label: 'Slate' },
]

export const LIBRARY_ACCENT_OPTIONS: AccentOption[] = [
  { value: 'white', label: '纯白 (White)' },
  { value: 'silver', label: '灰白 (Silver)' },
  { value: 'glass', label: '磨砂透黑 (Glass)' },
  { value: 'mist-blue', label: '清蓝 (Soft Blue)' },
  { value: 'navy', label: '深海蓝 (Navy)' },
  { value: 'mist-cyan', label: '青碧 (Teal)' },
  { value: 'mist-emerald', label: '柔绿 (Sage)' },
  { value: 'mist-amber', label: '暖橙 (Amber)' },
  { value: 'mist-violet', label: '柔紫 (Lavender)' },
  { value: 'mist-rose', label: '绯粉 (Rose)' },
  { value: 'slate', label: '石墨灰 (Graphite)' },
  { value: 'obsidian', label: '纯黑 (Black)' },
]

const BRIGHT_TO_MUTED: Record<string, string> = {
  sky: 'white',
  indigo: 'navy',
  cyan: 'mist-cyan',
  teal: 'mist-emerald',
  violet: 'mist-violet',
  emerald: 'mist-emerald',
  amber: 'mist-amber',
  rose: 'mist-rose',
  obsidian: 'obsidian',
  slate: 'silver',
}

const MUTED_TO_BRIGHT: Record<string, string> = {
  white: 'sky',
  silver: 'slate',
  glass: 'slate',
  navy: 'indigo',
  'mist-blue': 'sky',
  'mist-cyan': 'cyan',
  'mist-violet': 'violet',
  'mist-emerald': 'emerald',
  'mist-amber': 'amber',
  'mist-rose': 'rose',
  obsidian: 'obsidian',
  slate: 'slate',
}

export function normalizeAccentForIcon(icon: string, accent: string): string {
  if (isImageIcon(icon)) {
    if (LIBRARY_ACCENT_OPTIONS.some((o) => o.value === accent)) return accent
    return BRIGHT_TO_MUTED[accent] ?? 'white'
  }
  if (BUILTIN_ACCENT_OPTIONS.some((o) => o.value === accent)) return accent
  return MUTED_TO_BRIGHT[accent] ?? 'sky'
}
