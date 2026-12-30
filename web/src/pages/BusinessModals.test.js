import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import Cron from './CronPage.vue'
import Store from './AppStorePage.vue'
import { gate, setup } from './pageTestHarness'

afterEach(() => vi.unstubAllGlobals())

const controls = { MyModal: false, MyButton: false, MyInput: false }
const escape = async (w) => {
  await w.findAll('[role="dialog"]').at(-1).trigger('keydown', { key: 'Escape' })
}

it('associates a fixed footer with the task form and keeps it open while saving', async () => {
  const { w, s } = await setup(Cron, controls)
  s.cronModalOpen = true
  await w.vm.$nextTick()
  const save = w.get('button[type=submit]')
  expect(save.attributes('form')).toBe(w.get('form').attributes('id'))
  expect(w.get('form').element.noValidate).toBe(false)
  expect(w.get('form input[required]').element.validity.valueMissing).toBe(true)
  s.savingCron = true
  await w.vm.$nextTick()
  await escape(w)
  expect(s.cronModalOpen).toBe(true)
  s.savingCron = false
  await w.vm.$nextTick()
  await escape(w)
  expect(s.cronModalOpen).toBe(false)
})

it('groups refresh and close at the end of the history header, even while loading', async () => {
  const { w, s, get } = await setup(Cron, controls)
  const pending = gate()
  get.mockResolvedValueOnce({ data: { runs: [] } }).mockReturnValueOnce(pending.promise)
  await s.openCronHistory({ id: 7, name: 'Backup' })
  await flushPromises()
  const dialog = w.get('[role="dialog"]')
  const action = (key) => w.get('[role="dialog"] .my-capsule button[aria-label="' + t(key) + '"]')
  expect(dialog.findAll('button[aria-label="' + t('common.close') + '"]')).toHaveLength(1)
  await action('common.refresh').trigger('click')
  expect(action('common.refresh').element.disabled).toBe(true)
  expect(get).toHaveBeenLastCalledWith('/api/v1/ops/cron/{id}/runs', {
    params: { path: { id: 7 }, query: { limit: 30 } },
  })
  expect(get.mock.calls.filter(([path]) => path.endsWith('/runs'))).toHaveLength(2)
  await action('common.close').trigger('click')
  expect(w.find('[role="dialog"]').exists()).toBe(false)
  get.mockResolvedValueOnce({ data: { runs: [] } })
  await s.openCronHistory({ id: 8, name: 'Cleanup' })
  pending.resolve({ data: { runs: [{ id: 1, output: 'old' }] } })
  await flushPromises()
  expect(s.cronRuns).toEqual([])
  await escape(w)
  expect(s.historyModalOpen).toBe(false)
})

it('dismisses only the top preflight dialog and blocks dismissal during deployment', async () => {
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
  const { w, s } = await setup(Store, controls)
  s.selectedDetail = { id: 'demo', title: 'Demo', screenshots: [] }
  s.detailOpen = true
  await flushPromises()
  s.preflightModalOpen = true
  await w.vm.$nextTick()
  expect(w.findAll('[role="dialog"]')).toHaveLength(2)
  await escape(w)
  expect(s.preflightModalOpen).toBe(false)
  expect(s.detailOpen).toBe(true)
  s.deploying = true
  await w.vm.$nextTick()
  await escape(w)
  await w.get('.my-modal-backdrop').trigger('click')
  expect(s.detailOpen).toBe(true)
  s.deploying = false
  await w.vm.$nextTick()
  await escape(w)
  expect(s.detailOpen).toBe(false)
})

it('scrolls only the installation dialog body to the latest log', async () => {
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
  const { w, s } = await setup(Store, controls)
  s.selectedDetail = { id: 'demo', title: 'Demo', screenshots: [] }
  s.detailOpen = true
  await flushPromises()
  const body = w.get('.my-modal-body').element
  Object.defineProperty(body, 'scrollHeight', { value: 480 })
  body.scrollTo = vi.fn()
  await s.scrollInstallBodyToBottom()
  expect(body.scrollTo).toHaveBeenCalledWith({ top: 480, behavior: 'smooth' })
})

it('measures the real store chips and keeps room for the overflow menu', async () => {
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
  const { w, s } = await setup(Store, { MyChipGroup: false, MyChip: false })
  s.orderedCategories = ['one', 'two', 'three']
  await w.vm.$nextTick()
  expect(s.allCategoryBtnRef.el.getAttribute('aria-pressed')).toBe('true')
  expect(s.moreBtnMeasureRef.el.tabIndex).toBe(-1)
  Object.defineProperty(s.categoryMeasureRef, 'clientWidth', { value: 250, configurable: true })
  Object.defineProperty(s.allCategoryBtnRef.el, 'offsetWidth', { value: 60 })
  for (const chip of s.categoryMeasureRef.querySelectorAll('button')) {
    Object.defineProperty(chip, 'offsetWidth', { value: 60 })
  }
  s.recomputeCategoryOverflow()
  expect(s.visibleCategories).toEqual(['one'])
  expect(s.categoryMenuItems.map((item) => item.id)).toEqual(['two', 'three'])
  Object.defineProperty(s.categoryMeasureRef, 'clientWidth', { value: 300 })
  s.recomputeCategoryOverflow()
  expect(s.categoryMenuItems).toEqual([])
})

it('allows one manual run of a system job while keeping its configuration locked', async () => {
  const { w, s, get } = await setup(Cron, { ...controls, MySegmented: false, MySwitch: false })
  s.cronTasks = [
    { id: 1, name: 'Backup', kind: 'shell', enabled: true, command: 'echo ok', schedule: '@daily' },
    { id: 2, name: 'cleanup', kind: 'internal', enabled: true, system_key: 'attachments.cleanup', schedule: '17 3 * * *' },
  ]
  await w.vm.$nextTick()
  const choose = (key) => w.findAll('button').find((b) => b.text() === t(key)).trigger('click')
  await choose('ops.cronSystem')
  expect(w.text()).toContain(t('ops.cronCleanup'))
  expect(w.text()).toContain(t('ops.cronHistory'))
  expect(w.text()).toContain(t('ops.cronCleanupHint'))
  expect(w.find('[role=switch]').exists()).toBe(false)
  expect(w.find('[title="' + t('common.delete') + '"]').exists()).toBe(false)
  expect(w.find('[title="' + t('common.edit') + '"]').exists()).toBe(false)
  const pending = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(pending.promise)
  get.mockResolvedValue({ data: { tasks: s.cronTasks } })
  const run = w.findAll('button').find((b) => b.text() === t('ops.cronRunNow'))
  await run.trigger('click')
  expect(run.element.disabled).toBe(true)
  await s.runCronNow(s.filteredCronTasks[0])
  expect(post).toHaveBeenCalledTimes(1)
  expect(post).toHaveBeenCalledWith('/api/v1/ops/cron/{id}/run', { params: { path: { id: 2 } } })
  pending.resolve({ data: { status: 'success', duration_ms: 3 } })
  await flushPromises()
  expect(get).toHaveBeenLastCalledWith('/api/v1/ops/cron')
  expect(run.element.disabled).toBe(false)
  s.historyTask = s.filteredCronTasks[0]
  const output = 'expired_refs=2 removed_objects=1 freed_bytes=1024'
  expect(s.cronOutput({ status: 'failed', output })).toContain('1.0 KB')
  expect(s.cronOutput({ status: 'failed', output })).toContain(t('ops.cronCleanupRetry'))
  s.historyTask = undefined
  expect(s.cronOutput({ output })).toBe(output)
  await choose('ops.cronUser')
  expect(w.text()).toContain('Backup')
  expect(w.text()).toContain(t('ops.cronRunNow'))
  expect(w.text()).not.toContain(t('ops.cronCleanup'))
})
