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
]

export const DASHBOARD_ICON_PREFIX = 'di:'

export function isLibraryIcon(icon?: string | null): boolean {
  return Boolean(icon && icon.startsWith(DASHBOARD_ICON_PREFIX) && icon.length > DASHBOARD_ICON_PREFIX.length)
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
