import { expect, it } from 'vitest'
import DisksPage from './DisksPage.vue'
import { setup } from './pageTestHarness'

it('names usage by device and hides the meter for unmounted partitions', async () => {
  const { w, s } = await setup(DisksPage, { MyDataTable: false, MyProgress: false })
  s.devices = [{
    path: '/dev/vda',
    size_bytes: 8192,
    children: [
      { path: '/dev/vda1', size_bytes: 4096, mount_point: '/', used_percent: 52 },
      { path: '/dev/vda2', size_bytes: 4096, mount_point: '', used_percent: 0 },
    ],
  }]
  await w.vm.$nextTick()
  const bars = w.findAll('[role="progressbar"]')
  expect(bars).toHaveLength(1)
  expect(bars[0].attributes('aria-label')).toContain('/dev/vda1')
  expect(bars[0].attributes('aria-valuenow')).toBe('52')
})
