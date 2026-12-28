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

it('keeps hidden selections during range selection and filtered select-all', async () => {
  const { w, s } = await setup(Files, { MyDataTable: false })
  document.body.appendChild(w.element)
  s.viewMode = 'list'
  s.errorMsg = ''
  s.entries = ['hidden', 'doc-1', 'doc-2', 'doc-3'].map((name) => ({
    name, path: '/' + name, size: 10, mod_time: new Date().toISOString(),
  }))
  await w.vm.$nextTick()
  expect(w.find('.my-table-list tbody [data-part="title"]').text()).toContain('hidden')
  expect(w.find('.my-table-list tbody [data-part="actions"]').exists()).toBe(true)
  const checkboxes = () => w.findAll('tbody input[type=checkbox]')
  const click = async (input, shiftKey = false) => {
    input.element.dispatchEvent(new MouseEvent('click', { bubbles: true, shiftKey }))
    await w.vm.$nextTick()
  }
  await click(checkboxes()[0])
  s.searchQuery = 'doc'
  await w.vm.$nextTick()
  await click(checkboxes()[0])
  const header = w.get('thead input[type=checkbox]')
  expect(header.element.indeterminate).toBe(true)
  await click(checkboxes()[2], true)
  expect(header.element.checked).toBe(true)
  expect(s.selectedPaths.size).toBe(4)
  await click(header)
  expect([...s.selectedPaths]).toEqual(['/hidden'])
  await click(header)
  expect(s.selectedPaths.size).toBe(4)
  expect(s.previewEntry).toBeNull()
})

it('shares the range anchor by path across grid and list even after filtering', async () => {
  const { w, s } = await setup(Files, { MyDataTable: false })
  document.body.appendChild(w.element)
  s.viewMode = 'grid'
  s.errorMsg = ''
  s.entries = ['hidden', 'doc-1', 'doc-2', 'doc-3'].map(name => ({
    name, path: '/' + name, size: 10, mod_time: new Date().toISOString(),
  }))
  await w.vm.$nextTick()
  await w.get('input[aria-label*="doc-1"]').trigger('click')
  s.viewMode = 'list'
  s.searchQuery = 'doc'
  await w.vm.$nextTick()
  await w.get('tbody input[aria-label*="doc-3"]').trigger('click', { shiftKey: true })
  expect([...s.selectedPaths]).toEqual(['/doc-1', '/doc-2', '/doc-3'])
  s.viewMode = 'grid'
  await w.vm.$nextTick()
  await w.get('input[aria-label*="doc-2"]').trigger('click', { shiftKey: true })
  expect([...s.selectedPaths]).toEqual(['/doc-1'])
})

it('switches file views by keyboard and persists the mode', async () => {
  const { w, s } = await setup(Files, { MySegmented: false })
  const tabs = w.findAll('[data-icon-only] [role=tab]')
  expect(tabs).toHaveLength(2)
  const original = localStorage.getItem('mingyue.files.viewMode')
  try {
    expect(tabs[0].attributes('aria-label')).toBeTruthy()
    await tabs[0].trigger('keydown', { key: 'End' })
    expect(s.viewMode).toBe('grid')
    expect(tabs[1].attributes('aria-selected')).toBe('true')
    expect(localStorage.getItem('mingyue.files.viewMode')).toBe('grid')
    await tabs[1].trigger('keydown', { key: 'Home' })
    expect(s.viewMode).toBe('list')
    expect(tabs[0].attributes('aria-selected')).toBe('true')
  } finally {
    if (original === null) localStorage.removeItem('mingyue.files.viewMode')
    else localStorage.setItem('mingyue.files.viewMode', original)
  }
})

it('keeps file commands bound to stable action IDs and ignores input while transferring', async () => {
  const { w, s } = await setup(Files)
  s.selectedPaths = new Set(['/photos'])
  await w.vm.$nextTick()
  const toolbar = w.getComponent({ name: 'MyToolbar' })
  const move = toolbar.props('actions').find(item => item.id === 'files.batchMove')
  toolbar.vm.$emit('select', move)
  expect(s.batchModalMode).toBe('move')
  s.batchBusy = true
  await w.vm.$nextTick()
  expect(toolbar.props('actions').every(item => item.disabled)).toBe(true)
  toolbar.vm.$emit('select', { id: 'files.batchCopy' })
  expect(s.batchModalMode).toBe('move')
})
