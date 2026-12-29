import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { currentLocale, t } from '@/i18n'
import * as clipboard from '@/utils/clipboard'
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
