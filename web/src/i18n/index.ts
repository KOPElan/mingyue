import { ref } from 'vue'
import type { PortalApp } from '@/api/client'
import zhCN, { type MessageKey } from './locales/zh-CN'
import zhTW from './locales/zh-TW'
import enUS from './locales/en-US'

export type Locale = 'zh-CN' | 'zh-TW' | 'en-US'
export type { MessageKey }

const LOCALE_STORAGE_KEY = 'mingyue_locale'

export interface LocaleOption {
  id: Locale
  label: string
  nativeLabel: string
  shortLabel: string
}

export const LOCALE_OPTIONS: LocaleOption[] = [
  { id: 'zh-CN', label: '简体中文', nativeLabel: '简体中文', shortLabel: '简' },
  { id: 'zh-TW', label: '繁體中文', nativeLabel: '繁體中文', shortLabel: '繁' },
  { id: 'en-US', label: 'English', nativeLabel: 'English', shortLabel: 'EN' },
]

const MESSAGES: Record<Locale, Record<MessageKey, string>> = {
  'zh-CN': zhCN,
  'zh-TW': zhTW,
  'en-US': enUS,
}

export function normalizeLocale(raw: string | undefined | null): Locale {
  if (!raw) return 'zh-CN'
  const lower = raw.trim().toLowerCase()
  if (lower === 'zh-tw' || lower === 'zh-hk' || lower === 'zh-mo' || lower.startsWith('zh-hant')) {
    return 'zh-TW'
  }
  if (lower === 'en' || lower.startsWith('en-')) {
    return 'en-US'
  }
  if (lower === 'zh' || lower === 'zh-cn' || lower.startsWith('zh-hans')) {
    return 'zh-CN'
  }
  return 'zh-CN'
}

export function detectBrowserLocale(): Locale {
  if (typeof navigator !== 'undefined' && navigator.language) {
    return normalizeLocale(navigator.language)
  }
  return 'zh-CN'
}

function readCachedLocale(): Locale {
  try {
    const saved = localStorage.getItem(LOCALE_STORAGE_KEY)
    if (saved) return normalizeLocale(saved)
  } catch {
    // Ignore storage restriction errors.
  }
  return detectBrowserLocale()
}

export const currentLocale = ref<Locale>(readCachedLocale())

export function applyLocaleToDOM(loc: Locale) {
  const normalized = normalizeLocale(loc)
  currentLocale.value = normalized
  if (typeof document !== 'undefined') {
    document.documentElement.lang = normalized
    document.title =
      normalized === 'en-US'
        ? 'MingYue — Personal Linux Server Manager & Cloud Portal'
        : normalized === 'zh-TW'
          ? '明月 MingYue — 私人伺服器管家與雲入口'
          : '明月 MingYue — 私人服务器管家与云门户'
  }
  try {
    localStorage.setItem(LOCALE_STORAGE_KEY, normalized)
  } catch {
    // Ignore storage errors.
  }
}

export function initCachedLocale(): Locale {
  const loc = readCachedLocale()
  applyLocaleToDOM(loc)
  return loc
}

export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const dict = MESSAGES[currentLocale.value] ?? zhCN
  let msg = dict[key] ?? zhCN[key] ?? key
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      msg = msg.replace(new RegExp(`\\{${k}\\}`, 'g'), () => String(v))
    }
  }
  return msg
}

export function useI18n() {
  return {
    locale: currentLocale,
    t,
    setLocale: applyLocaleToDOM,
    options: LOCALE_OPTIONS,
  }
}

// Built-in seeded portal card localization (only translates unmodified default Chinese seeds)
const BUILTIN_APP_MAP: Record<
  string,
  { defaultTitles: string[]; titleKey: MessageKey; subtitleKey: MessageKey }
> = {
  '/apps/files': {
    defaultTitles: ['文件管理', '文件管理器'],
    titleKey: 'app.files.title',
    subtitleKey: 'app.files.subtitle',
  },
  '/apps/anydrop': {
    defaultTitles: ['Anydrop', 'Anydrop 快传'],
    titleKey: 'app.anydrop.title',
    subtitleKey: 'app.anydrop.subtitle',
  },
  '/apps/notes': {
    defaultTitles: ['备忘录'],
    titleKey: 'app.notes.title',
    subtitleKey: 'app.notes.subtitle',
  },
  '/apps/docker': {
    defaultTitles: ['Docker', 'Docker 容器'],
    titleKey: 'app.docker.title',
    subtitleKey: 'app.docker.subtitle',
  },
  '/apps/disks': {
    defaultTitles: ['磁盘管理'],
    titleKey: 'app.disks.title',
    subtitleKey: 'app.disks.subtitle',
  },
  '/apps/shares': {
    defaultTitles: ['共享管理'],
    titleKey: 'app.shares.title',
    subtitleKey: 'app.shares.subtitle',
  },
  '/apps/terminal': {
    defaultTitles: ['终端'],
    titleKey: 'app.terminal.title',
    subtitleKey: 'app.terminal.subtitle',
  },
  '/apps/ops': {
    defaultTitles: ['运维中心'],
    titleKey: 'app.ops.title',
    subtitleKey: 'app.ops.subtitle',
  },
  '/apps/cron': {
    defaultTitles: ['计划任务'],
    titleKey: 'app.cron.title',
    subtitleKey: 'app.cron.subtitle',
  },
  '/apps/agents': {
    defaultTitles: ['Agent Hub', 'AI Agents', '智能体中心'],
    titleKey: 'app.agents.title',
    subtitleKey: 'app.agents.subtitle',
  },
  '/apps/store': {
    defaultTitles: ['应用商店', '應用商店', 'App Store'],
    titleKey: 'app.store.title',
    subtitleKey: 'app.store.subtitle',
  },
  '/system/features': {
    defaultTitles: ['设置', '特权与系统中心'],
    titleKey: 'app.settings.title',
    subtitleKey: 'app.settings.subtitle',
  },
}

export function localizeAppTitle(app: Pick<PortalApp, 'url' | 'title'>): string {
  const entry = BUILTIN_APP_MAP[app.url]
  if (entry && entry.defaultTitles.includes(app.title)) {
    return t(entry.titleKey)
  }
  return app.title
}

export function localizeAppSubtitle(app: Pick<PortalApp, 'url' | 'title' | 'subtitle' | 'category'>): string {
  const entry = BUILTIN_APP_MAP[app.url]
  if (entry && entry.defaultTitles.includes(app.title)) {
    return t(entry.subtitleKey)
  }
  return app.subtitle || localizeCategory(app.category)
}

const BUILTIN_CATEGORY_MAP: Record<string, MessageKey> = {
  核心应用: 'cat.core',
  系统管理: 'cat.system',
  常用服务: 'cat.common',
  'Docker 应用': 'cat.docker',
}

const STORE_CATEGORY_KEY_MAP: Record<string, MessageKey> = {
  media: 'cat.media',
  'media server': 'cat.media',
  video: 'cat.media',
  music: 'cat.media',
  audio: 'cat.media',
  entertainment: 'cat.media',
  photos: 'cat.photos',
  photo: 'cat.photos',
  gallery: 'cat.photos',
  image: 'cat.photos',
  cloud: 'cat.cloud',
  'cloud storage': 'cat.cloud',
  'file sync': 'cat.cloud',
  'file sharing': 'cat.cloud',
  'file management': 'cat.cloud',
  downloader: 'cat.downloader',
  download: 'cat.downloader',
  downloads: 'cat.downloader',
  torrent: 'cat.downloader',
  'home-automation': 'cat.homeAutomation',
  'home automation': 'cat.homeAutomation',
  home: 'cat.homeAutomation',
  'smart home': 'cat.homeAutomation',
  iot: 'cat.homeAutomation',
  developer: 'cat.developer',
  dev: 'cat.developer',
  development: 'cat.developer',
  database: 'cat.developer',
  databases: 'cat.developer',
  git: 'cat.developer',
  coding: 'cat.developer',
  network: 'cat.network',
  networking: 'cat.network',
  proxy: 'cat.network',
  vpn: 'cat.network',
  dns: 'cat.network',
  security: 'cat.security',
  backup: 'cat.security',
  privacy: 'cat.security',
  password: 'cat.security',
  authentication: 'cat.security',
  monitoring: 'cat.monitoring',
  monitor: 'cat.monitoring',
  analytics: 'cat.monitoring',
  observability: 'cat.monitoring',
  status: 'cat.monitoring',
  productivity: 'cat.productivity',
  office: 'cat.productivity',
  notes: 'cat.productivity',
  wiki: 'cat.productivity',
  document: 'cat.productivity',
  documents: 'cat.productivity',
  knowledge: 'cat.productivity',
  ai: 'cat.ai',
  'artificial intelligence': 'cat.ai',
  llm: 'cat.ai',
  'machine learning': 'cat.ai',
  utilities: 'cat.utilities',
  tools: 'cat.utilities',
  tool: 'cat.utilities',
  utility: 'cat.utilities',
  system: 'cat.utilities',
  other: 'cat.other',
  misc: 'cat.other',
  miscellaneous: 'cat.other',
}

export function localizeCategory(cat: string): string {
  const key = BUILTIN_CATEGORY_MAP[cat] ?? STORE_CATEGORY_KEY_MAP[cat.trim().toLowerCase()]
  return key ? t(key) : cat
}

export function localizeTopicName(name?: string | null): string {
  if (!name) return t('anydrop.defaultTopicName')
  if (name === '默认空间') return t('anydrop.defaultTopicName')
  return name
}

export function localizeTopicDesc(desc?: string | null): string {
  if (!desc) return ''
  if (desc === '跨设备快传默认主题') return t('anydrop.defaultTopicDesc')
  return desc
}

const KNOWN_FEATURE_IDS = new Set(['docker', 'disk', 'samba', 'nfs', 'network', 'ops', 'terminal', 'agents'])

export function localizeFeatureField(
  id: string,
  field: 'category' | 'title' | 'summary' | 'notes',
  fallback: string,
): string {
  if (!KNOWN_FEATURE_IDS.has(id)) return fallback
  const key = `feat.${id}.${field}` as MessageKey
  return t(key)
}
