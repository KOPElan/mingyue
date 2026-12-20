import { describe, expect, it } from 'vitest'
import {
  applyLocaleToDOM,
  localizeAppTitle,
  localizeCategory,
  normalizeLocale,
  t,
} from './index'

describe('i18n engine', () => {
  it('normalizes browser and saved locale tags cleanly', () => {
    expect(normalizeLocale('zh-CN')).toBe('zh-CN')
    expect(normalizeLocale('zh-Hans')).toBe('zh-CN')
    expect(normalizeLocale('zh-TW')).toBe('zh-TW')
    expect(normalizeLocale('zh-HK')).toBe('zh-TW')
    expect(normalizeLocale('en-GB')).toBe('en-US')
    expect(normalizeLocale('en')).toBe('en-US')
    expect(normalizeLocale('unknown')).toBe('zh-CN')
  })

  it('switches locales, updates document lang, and interpolates placeholders', () => {
    applyLocaleToDOM('en-US')
    expect(document.documentElement.lang).toBe('en-US')
    expect(t('home.allApps')).toBe('All')
    expect(t('store.appCount', { count: 8 })).toBe('8 apps')
    expect(localizeAppTitle({ url: '/apps/files', title: '文件管理' })).toBe('Files')
    expect(localizeAppTitle({ url: '/apps/files', title: 'My Custom Files' })).toBe('My Custom Files')
    expect(localizeCategory('核心应用')).toBe('Core Apps')

    applyLocaleToDOM('zh-TW')
    expect(document.documentElement.lang).toBe('zh-TW')
    expect(t('portalSet.title')).toBe('入口設定')
    expect(localizeAppTitle({ url: '/apps/disks', title: '磁盘管理' })).toBe('磁碟管理')

    applyLocaleToDOM('zh-CN')
    expect(document.documentElement.lang).toBe('zh-CN')
    expect(t('portalSet.title')).toBe('门户设置')
  })
})
