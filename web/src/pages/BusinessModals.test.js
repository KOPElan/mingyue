import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { t } from '@/i18n'
import Cron from './CronPage.vue'
import Store from './AppStorePage.vue'
import { setup } from './pageTestHarness'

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

it('refreshes runs for the task being viewed', async () => {
  const { w, s, get } = await setup(Cron, controls)
  get.mockResolvedValue({ data: { runs: [] } })
  await s.openCronHistory({ id: 7, name: 'Backup' })
  await w.get('button[aria-label="' + t('common.refresh') + '"]').trigger('click')
  expect(get).toHaveBeenLastCalledWith('/api/v1/ops/cron/{id}/runs', {
    params: { path: { id: 7 }, query: { limit: 30 } },
  })
  expect(get.mock.calls.filter(([path]) => path.endsWith('/runs'))).toHaveLength(2)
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
