import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { currentLocale, t } from '@/i18n'
import * as clipboard from '@/utils/clipboard'
import { apiClient } from '@/api/client'
import * as dialog from '@/composables/useAppDialog'
import SystemMaintenancePage from './SystemMaintenancePage.vue'
import { gate, setup } from './pageTestHarness'

const initialLocale = currentLocale.value
afterEach(() => { currentLocale.value = initialLocale })

it.each(['zh-CN', 'zh-TW', 'en-US'])('copies the architecture-aware installer in %s and clears stale results', async (lang) => {
  const { w, s, get } = await setup(SystemMaintenancePage, { MyButton: false })
  currentLocale.value = lang
  const copy = vi.spyOn(clipboard, 'copyToClipboard').mockResolvedValue(true)
  const cmd = 'curl -fsSL https://raw.githubusercontent.com/KOPElan/mingyue/main/install.sh | sudo bash -s -- --lang ' + lang
  get.mockResolvedValueOnce({ data: { check_status: 'available', current_version: '1.2.9', latest_version: 'v1.2.10', has_update: true } })
  await s.checkUpdate()
  await flushPromises()
  expect(w.get('[role=status]').text()).toContain(cmd)
  expect(w.text()).toContain('v1.2.9')
  await w.get('[role=status] button').trigger('click')
  expect(copy).toHaveBeenCalledWith(cmd)
  const pending = gate()
  get.mockClear().mockReturnValueOnce(pending.promise)
  const checking = s.checkUpdate()
  await s.checkUpdate()
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(1)
  expect(w.text()).not.toContain(cmd)
  pending.resolve({ error: { status: 503 } })
  await checking
  expect(w.text()).toContain(t('maint.checkFailed'))
  expect(w.text()).not.toContain(t('maint.upToDate'))
  get.mockRejectedValueOnce(new Error('offline'))
  await s.checkUpdate()
  expect(w.text()).toContain(t('maint.checkFailed'))
})

it('distinguishes non-upgrade states without suggesting an install', async () => {
  const { w, s, get } = await setup(SystemMaintenancePage)
  for (const [status, message] of Object.entries({
    unknown: 'unknown', development: 'development', current: 'upToDate', ahead: 'ahead',
    unavailable: 'checkFailed', invalid_release: 'invalidRelease', no_release: 'noRelease',
  })) {
    get.mockResolvedValueOnce({ data: { check_status: status, current_version: '3.0.0-dev', latest_version: 'v1.2.10', has_update: false } })
    await s.checkUpdate()
    expect(w.get('[role=status]').text()).toContain(t('maint.' + message, { version: 'v1.2.10' }))
    expect(w.text()).not.toContain('sudo bash')
  }
})

const snapshot = { format_version: 1, exported_at: '2026-01-01T00:00:00Z', settings: { 'portal.title': 'Home' }, portal_apps: [], file_bookmarks: [] }

it('downloads only a complete export and stays on the page on failure', async () => {
  const { s } = await setup(SystemMaintenancePage)
  const error = vi.spyOn(s.toast, 'error')
  const download = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  const fetch = vi.spyOn(globalThis, 'fetch')
    .mockResolvedValueOnce(new Response('Error', { status: 500 }))
    .mockResolvedValueOnce(new Response('{"format_version":1}'))
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce(new Response(JSON.stringify(snapshot), { headers: { 'Content-Disposition': 'attachment; filename="mingyue-backup-20260101-110001.json"' } }))
  vi.stubGlobal('URL', Object.assign(class extends URL {}, { createObjectURL: vi.fn(() => 'blob:test'), revokeObjectURL: vi.fn() }))
  vi.useFakeTimers()
  try {
    for (let i = 0; i < 3; i++) await s.exportBackup()
    expect(error).toHaveBeenCalledTimes(3)
    expect(error).toHaveBeenCalledWith(t('maint.exportFailed'))
    expect(download).not.toHaveBeenCalled()
    await Promise.all([s.exportBackup(), s.exportBackup()])
    expect(fetch).toHaveBeenCalledTimes(4)
    expect(download).toHaveBeenCalledTimes(1)
    expect(download.mock.instances[0].download).toBe('mingyue-backup-20260101-110001.json')
    vi.advanceTimersByTime(1100)
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:test')
    expect(s.exporting).toBe(false)
  } finally {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  }
})

it('checks a snapshot before confirming and reports only successfully restored records', async () => {
  const { s } = await setup(SystemMaintenancePage)
  const error = vi.spyOn(s.toast, 'error')
  const success = vi.spyOn(s.toast, 'success')
  const ask = vi.spyOn(dialog, 'confirmAction').mockResolvedValueOnce(false).mockResolvedValue(true)
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValueOnce({ error: { status: 400 } })
    .mockResolvedValueOnce({ data: { restored_settings: 1, restored_apps: 0, restored_bookmarks: 2 } })
  const restore = (text) => s.handleRestoreFile({ target: { files: [{ text: async () => text }] } })
  await restore('not json')
  await restore(JSON.stringify({ ...snapshot, format_version: 2 }))
  expect(error).toHaveBeenCalledWith(t('maint.invalidBackup'))
  expect(ask).not.toHaveBeenCalled()
  const valid = JSON.stringify(snapshot)
  await restore(valid)
  expect(ask).toHaveBeenCalledWith(t('maint.confirmRestore'))
  expect(post).not.toHaveBeenCalled()
  await restore(valid)
  expect(error).toHaveBeenCalledWith(t('maint.restoreFailed'))
  expect(success).not.toHaveBeenCalled()
  await restore(valid)
  expect(post).toHaveBeenCalledWith('/api/v1/system/backup/restore', { body: snapshot })
  expect(success).toHaveBeenCalledWith(t('maint.restoreSuccess', { settings: 1, apps: 0, bookmarks: 2 }))
  expect(s.restoring).toBe(false)
})

it('does not suggest repeating a completed restore when the portal refresh fails', async () => {
  const { s, get } = await setup(SystemMaintenancePage)
  const info = vi.spyOn(s.toast, 'info')
  const error = vi.spyOn(s.toast, 'error')
  vi.spyOn(dialog, 'confirmAction').mockResolvedValue(true)
  vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { restored_settings: 1, restored_apps: 0, restored_bookmarks: 0 } })
  get.mockRejectedValueOnce(new Error('offline'))
  await s.handleRestoreFile({ target: { files: [{ text: async () => JSON.stringify(snapshot) }] } })
  expect(error).not.toHaveBeenCalled()
  expect(info).toHaveBeenCalledWith(t('maint.reloadAfterRestore'))
})
