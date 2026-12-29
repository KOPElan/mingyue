import zhCN, { type MessageKey } from './locales/zh-CN'
import zhTW from './locales/zh-TW'
import enUS from './locales/en-US'
import { describe, expect, it } from 'vitest'
import {
  applyLocaleToDOM,
  localizeAppTitle,
  localizeCategory,
  localizeFeatureField,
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
    expect(localizeAppTitle({ url: '/apps/notes', title: '备忘录' })).toBe('Notes')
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

  it('localizes canonical store category IDs and English aliases while keeping custom labels', () => {
    applyLocaleToDOM('zh-CN')
    expect(localizeCategory('network')).toBe('网络工具')
    expect(localizeCategory('home-automation')).toBe('智能家居')
    expect(localizeCategory('Networking')).toBe('网络工具')
    expect(localizeCategory('Media Server')).toBe('影音媒体')
    expect(localizeCategory('Utilities')).toBe('实用工具')
    expect(localizeCategory('我的自定义分类')).toBe('我的自定义分类')

    applyLocaleToDOM('zh-TW')
    expect(localizeCategory('network')).toBe('網路工具')
    expect(localizeCategory('Networking')).toBe('網路工具')

    applyLocaleToDOM('en-US')
    expect(localizeCategory('network')).toBe('Network')
    expect(localizeCategory('home-automation')).toBe('Home Automation')
    expect(localizeCategory('Networking')).toBe('Network')
    expect(localizeCategory('Media Server')).toBe('Media')
    expect(localizeCategory('Utilities')).toBe('Utilities')

    applyLocaleToDOM('zh-CN')
  })
})

it('keeps action, warning and recovery placeholders aligned in all three locales', () => {
  const placeholders = (text: string) => (text.match(/\{\w+\}/g) ?? []).sort()
  for (const key of Object.keys(zhCN) as MessageKey[]) {
    if (!/^(maint|docker|files|notes|app\.notes|agents|agentSet|feat\.agents)\./.test(key)) continue
    for (const dict of [zhTW, enUS]) {
      expect(dict[key], key).toBeTruthy()
      expect(placeholders(dict[key]), key).toEqual(placeholders(zhCN[key]))
    }
  }
  for (const locale of ['en-US', 'zh-TW', 'zh-CN'] as const) {
    applyLocaleToDOM(locale)
    expect(localizeFeatureField('agents', 'notes', 'fallback')).toBe(t('feat.agents.notes'))
    expect(localizeFeatureField('agents', 'title', 'fallback')).toBe(t('feat.agents.title'))
  }
})
