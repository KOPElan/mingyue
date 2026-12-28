import { expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { gate, setup } from './pageTestHarness'
import Files from './FilesPage.vue'

it('failed launch does not open old same-name file', async () => {
  const { s, get } = await setup(Files)
  s.entries = [{ path: '/old/config.yml', name: 'config.yml', category: 'text', size: 2 }]
  get
    .mockResolvedValueOnce({ error: { detail: 'not found' } })
    .mockResolvedValueOnce({ data: { content: 'old' } })
  await s.applyLaunchTarget('/new', '/new/config.yml')
  const put = vi.spyOn(apiClient, 'PUT').mockResolvedValue({ error: { detail: 'mock' } })
  await s.saveEditorText()
  expect([s.previewEntry?.path, put.mock.calls[0]?.[1]?.body?.path]).toEqual([undefined, undefined])
})

it('only opens a matching absolute path from the newest directory response', async () => {
  const { s, get } = await setup(Files)
  const slow = gate()
  const listing = (path) => ({
    data: { path, entries: [{ path: path + '/a.txt', name: 'a.txt', category: 'text' }] },
  })
  get
    .mockReturnValueOnce(slow.promise)
    .mockResolvedValueOnce(listing('C:/new'))
    .mockResolvedValueOnce({ data: { content: 'new' } })
  const first = s.applyLaunchTarget('/old', '/old/a.txt')
  await s.applyLaunchTarget('C:/new', 'C:\\new\\a.txt')
  slow.resolve(listing('/old'))
  await first
  expect(s.previewEntry.path).toBe('C:/new/a.txt')
  expect(s.editorContent).toBe('new')
  get.mockResolvedValueOnce(listing('/other'))
  await s.applyLaunchTarget('/other', '/new/a.txt')
  expect(s.previewEntry).toBeNull()
})

it('shows upload progress only while uploading', async () => {
  const { w, s } = await setup(Files, { MyProgress: false })
  s.uploading = true
  s.uploadPercent = 65
  await w.vm.$nextTick()
  const bar = w.get('[role="progressbar"]')
  expect(bar.attributes('aria-label')).toBeTruthy()
  expect(bar.attributes('aria-valuenow')).toBe('65')
  s.uploading = false
  await w.vm.$nextTick()
  expect(w.find('[role="progressbar"]').exists()).toBe(false)
})
