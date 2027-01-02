import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { usePortalStore } from '@/stores/portal'
import { currentLocale, t } from '@/i18n'
import * as dialog from '@/composables/useAppDialog'
import { apiClient } from '@/api/client'
import { useAgentTask } from '@/stores/agentTask'
import { useSessionStore } from '@/stores/session'
import { gate, setup } from './pageTestHarness'
import Files from './FilesPage.vue'

it('shows a single leading slash and keeps each breadcrumb navigable', async () => {
  const { w, s, get } = await setup(Files)
  get.mockImplementation(async (_, { params }) => ({ data: { path: params.query.path, entries: [] } }))
  await s.loadDir('/home/agent')
  const crumbs = () => w.get('button[aria-current="location"]').element.parentElement
  expect(crumbs().textContent).toBe('/home/agent')
  await w.get('button[title="/home"]').trigger('click')
  await flushPromises()
  expect(crumbs().textContent).toBe('/home')
  await w.get('button[title="/"]').trigger('click')
  await flushPromises()
  expect(crumbs().textContent).toBe('/')
  await s.loadDir('C:\\Users\\agent')
  expect(crumbs().textContent).toBe('C:/Users/agent')
})

it('only the foreground instance consumes a launch and late roots do not replace the preview', async () => {
  const { w, s, get } = await setup(Files)
  const router = w.vm.$router
  const portal = usePortalStore()
  await router.push('/apps/files?path=/original')
  const roots = gate()
  get.mockImplementation(async (path, opts) => {
    if (path.endsWith('/roots')) return roots.promise
    if (path.endsWith('/list')) {
      const dir = opts.params.query.path
      return { data: { path: dir, entries: [{ name: 'a.txt', path: dir + '/a.txt', category: 'text' }] } }
    }
    return { data: { content: 'selected file' } }
  })
  await s.loadDir('/original')
  const pending = s.loadRoots()
  portal.openModalApp('/apps/files')
  const modal = mount(Files, { shallow: true, global: { plugins: [router], provide: { inAppModal: true } } })
  portal.openFilesAt({ dir: '/selected', filePath: '/selected/a.txt' }, router)
  await flushPromises()
  expect(portal.activeModalAppPath).toBeNull()
  expect(portal.filesLaunchTarget).toBeNull()
  expect(s.previewEntry?.path).toBe('/selected/a.txt')
  expect(modal.vm.$.setupState.previewEntry).toBeNull()
  roots.resolve({ data: { default_home: '/home', webdav: {} } })
  await pending
  await flushPromises()
  expect(s.currentPath).toBe('/selected')
  expect(s.previewEntry?.path).toBe('/selected/a.txt')
  expect(get.mock.calls.filter(([url, opts]) => url.endsWith('/list') && opts.params.query.path === '/selected')).toHaveLength(1)
})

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
  const pending = get.mock.calls.at(-1)[1].signal
  await s.applyLaunchTarget('C:/new', 'C:\\new\\a.txt')
  expect(pending.aborted).toBe(true)
  slow.resolve(listing('/old'))
  await first
  expect(s.previewEntry.path).toBe('C:/new/a.txt')
  expect(s.editorContent).toBe('new')
  get.mockResolvedValueOnce(listing('/other'))
  await s.applyLaunchTarget('/other', '/new/a.txt')
  expect(s.previewEntry).toBeNull()
})

it('keeps the last successful listing while navigating and cancels the read on unmount', async () => {
  const { w, s, get } = await setup(Files, { MyDataTable: false, FileEntryIcon: false })
  const item = { name: 'photo.jpg', category: 'image', path: '/docs/photo.jpg' }
  const pending = gate()
  get.mockResolvedValueOnce({ data: { path: '/docs', parent: '/', entries: [item] } })
    .mockReturnValueOnce(pending.promise)
  s.viewMode = 'list'
  await s.loadDir('/docs')
  const result = s.loadDir('/elsewhere')
  const { signal, cache } = get.mock.calls.at(-1)[1]
  expect(cache).toBe('no-store')
  expect(s.loading).toBe(true)
  expect(s.currentPath).toBe('/docs')
  expect(w.get('tbody .file-open').text()).toBe(item.name)
  expect(w.getComponent({ name: 'FileEntryIcon' }).props('item').category).toBe('image')
  w.unmount()
  expect(signal.aborted).toBe(true)
  pending.resolve({ data: { path: '/elsewhere', parent: '/', entries: [] } })
  expect(await result).toBeUndefined()
  expect(s.currentPath).toBe('/docs')
})

it('cancels a text preview and clears the listing on account change', async () => {
  const session = useSessionStore()
  session.user = { id: 1, created_at: 'old' }
  const { s, get } = await setup(Files)
  const item = { name: 'note', category: 'text', path: '/docs/note' }
  const pending = gate()
  get.mockResolvedValueOnce({ data: { path: '/docs', parent: '/', entries: [item] } })
    .mockReturnValueOnce(pending.promise)
  await s.loadDir('/docs')
  const reading = s.openEntry(item)
  const { signal } = get.mock.calls.at(-1)[1]
  session.user = { id: 1, created_at: 'new' }
  expect(signal.aborted).toBe(true)
  pending.resolve({ data: { content: 'private' } })
  await reading
  expect(s.entries).toEqual([])
  expect(s.currentPath).toBe('')
  expect(s.previewEntry).toBeNull()
  expect(s.editorContent).toBe('')
})

it('offers a file widget for the current directory only after navigation settles', async () => {
  const { w, s, get } = await setup(Files, { MyHeaderPortal: { template: '<div><slot /></div>' } })
  const button = w.getComponent({ name: 'AppWidgetButton' })
  expect(button.props('kind')).toBe('files')
  expect(button.props('disabled')).toBe(true)
  s.currentPath = '/old'
  await w.vm.$nextTick()
  expect(button.props('target')).toBe('/old')
  expect(button.props('disabled')).toBe(false)
  const next = gate()
  get.mockReturnValueOnce(next.promise)
  const loading = s.loadDir('/new')
  await w.vm.$nextTick()
  expect(button.props('disabled')).toBe(true)
  next.resolve({ data: { path: '/new', parent: '/', entries: [] } })
  await loading
  await w.vm.$nextTick()
  expect(button.props('disabled')).toBe(false)
  expect(button.props('target')).toBe('/new')
  get.mockResolvedValueOnce({ error: { detail: 'gone' } })
  await s.loadDir('/missing')
  await w.vm.$nextTick()
  expect(button.props('disabled')).toBe(true)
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

it.each(['list', 'grid'])('delegates a single file or the whole selection from %s without reading files', async view => {
  const agent = useAgentTask()
  const delegate = vi.spyOn(agent, 'openFileTask')
  const { w, s, get } = await setup(Files, { MyButton: false, MyDataTable: false, MyToolbar: false, DelegateAgentButton: false, MyTooltip: false })
  const file = { name: 'readme.txt', path: '/docs/readme.txt', size: 7, mode: '-rw-r--r--', is_dir: false, is_symlink: false }
  const other = { ...file, name: 'ref.zip', path: '/docs/ref.zip' }
  const invalid = [
    { ...file, name: 'dir', path: '/docs/dir', is_dir: true, mode: 'drwxr-xr-x' },
    { ...file, name: 'link', path: '/docs/link', is_symlink: true },
    { ...file, name: 'pipe', path: '/docs/pipe', mode: 'prw-------' },
    { ...file, name: 'socket', path: '/docs/socket', mode: 'Srw-------' },
  ]
  s.viewMode = view
  s.currentPath = '/docs'
  s.errorMsg = ''
  s.entries = [file, other, ...invalid]
  await w.vm.$nextTick()
  const selector = 'button[aria-label="' + t('agents.delegate') + '"]'
  const singles = w.findAll(selector)
  expect(singles).toHaveLength(2)
  expect(singles[0].text()).toBe('')
  const post = vi.spyOn(apiClient, 'POST')
  const fetch = vi.spyOn(globalThis, 'fetch')
  get.mockClear()
  await singles[0].trigger('click')
  expect(delegate).toHaveBeenCalledWith([file], '/docs')
  expect(agent.prefill.references.map(f => f.path)).toEqual([file.path])
  expect(agent.sourceDir).toBe('/docs')
  expect(s.previewEntry).toBeNull()
  agent.close()

  const batch = '.my-toolbar ' + selector
  s.selectedPaths = new Set([file.path, other.path])
  s.searchQuery = 'readme'
  await w.vm.$nextTick()
  expect(w.get(batch).text()).toBe('')
  await w.get(batch).trigger('click')
  expect(delegate).toHaveBeenLastCalledWith([file, other], '/docs')
  expect(agent.prefill.references.map(f => f.path)).toEqual([file.path, other.path])
  agent.close()
  expect([...s.selectedPaths]).toEqual([file.path, other.path])

  // A hidden non-file or stale path must block the entire selection.
  for (const path of [...invalid.map(item => item.path), '/docs/gone']) {
    s.selectedPaths = new Set([file.path, path])
    await w.vm.$nextTick()
    expect(w.findAll(selector)).toHaveLength(1)
    expect(w.get(batch).element.disabled).toBe(true)
    expect(w.get(batch).attributes('aria-description')).toBe(t('files.agentRegularOnly'))
    await w.get(batch).trigger('click')
  }
  expect(delegate).toHaveBeenCalledTimes(2)
  expect(get).not.toHaveBeenCalled()
  expect(post).not.toHaveBeenCalled()
  expect(fetch).not.toHaveBeenCalled()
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

it('bounds large directories, extends Shift selection across pages and preserves hidden paths', async () => {
  const { w, s } = await setup(Files, { MyDataTable: false, MyPagination: false })
  document.body.appendChild(w.element)
  s.viewMode = 'list'
  s.errorMsg = ''
  s.entries = Array.from({ length: 121 }, (_, i) => ({
    name: 'report-' + i, path: '/report-' + i, size: 1, mod_time: new Date().toISOString(),
  }))
  await w.vm.$nextTick()
  expect(w.findAll('tbody tr')).toHaveLength(60)
  await w.get('tbody input[aria-label*="report-58"]').trigger('click')
  await w.get('.my-pagination button:last-child').trigger('click')
  expect(w.get('tbody .file-open').text()).toBe('report-60')
  await w.get('tbody input[aria-label*="report-61"]').trigger('click', { shiftKey: true })
  expect([...s.selectedPaths].sort()).toEqual(['/report-58', '/report-59', '/report-60', '/report-61'])
  s.viewMode = 'grid'
  await w.vm.$nextTick()
  expect(w.findAll('.file-tile')).toHaveLength(60)
  await w.get('.file-tile input[aria-label*="report-62"]').trigger('click', { shiftKey: true })
  expect(s.selectedPaths.has('/report-62')).toBe(true)
  s.searchQuery = 'report-1'
  await w.vm.$nextTick()
  expect(s.filePage).toBe(1)
  expect(w.find('.my-pagination').exists()).toBe(false)
  s.toggleMatches()
  expect(s.selectedPaths.has('/report-120')).toBe(true)
  s.toggleMatches()
  expect(s.selectedPaths.size).toBe(5)
  s.searchQuery = ''
  await w.vm.$nextTick()
  await s.changeFilePage(3)
  expect(w.findAll('.file-tile')).toHaveLength(1)
  s.entries = s.entries.slice(0, 120)
  await w.vm.$nextTick()
  expect(s.filePage).toBe(2)
})

it.each(['mkdir', 'extract'])('blocks %s on a stale listing or after navigation during confirmation', async action => {
  const { s, get } = await setup(Files)
  const dialogs = await import('@/composables/useAppDialog')
  const answer = gate()
  const dialog = vi.spyOn(dialogs, action === 'mkdir' ? 'promptText' : 'confirmAction').mockReturnValue(answer.promise)
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { entry_count: 1 } })
  const start = () => action === 'mkdir' ? s.promptMkdir() : s.extractArchiveFile({ name: 'abc.zip', path: '/old/abc.zip' })
  s.currentPath = '/old'
  const pending = start()
  const listing = gate()
  get.mockReturnValueOnce(listing.promise)
  const navigating = s.loadDir('/new')
  await start()
  expect(dialog).toHaveBeenCalledTimes(1)
  listing.resolve({ data: { path: '/new', entries: [] } })
  await navigating
  answer.resolve(action === 'mkdir' ? 'abc' : true)
  await pending
  expect(post).not.toHaveBeenCalled()
  s.currentPath = '/old'
  await start()
  expect(post).toHaveBeenCalledWith('/api/v1/files/' + action, {
    body: action === 'mkdir' ? { path: '/old/abc' } : { archive_path: '/old/abc.zip', dest_dir: '/old' },
  })
})

const initialLocale = currentLocale.value
afterEach(() => { currentLocale.value = initialLocale })

it.each(['zh-CN', 'zh-TW', 'en-US'])('confirms the literal name, scope and result of deletes in %s', async (lang) => {
  const { s } = await setup(Files)
  currentLocale.value = lang
  const ask = vi.spyOn(dialog, 'confirmAction').mockResolvedValue(false)
  const del = vi.spyOn(apiClient, 'DELETE').mockRejectedValue(new Error('offline'))
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: { succeeded: 1, failed: [{ error: 'Busy' }] } })
  const error = vi.spyOn(s.toast, 'error')
  const item = { name: '$&.txt', path: '/photos/$&.txt' }
  await s.removeEntry(item)
  expect(ask).toHaveBeenLastCalledWith(t('files.deleteFileConfirm', { name: item.name }))
  expect(ask.mock.calls[0][0]).toContain(item.name)
  await s.removeEntry({ ...item, is_dir: true })
  expect(ask).toHaveBeenLastCalledWith(t('files.deleteFolderConfirm', { name: item.name }))
  expect(del).not.toHaveBeenCalled()
  ask.mockResolvedValue(true)
  await s.removeEntry(item)
  expect(error).toHaveBeenCalledWith(t('files.deleteFailed'))
  s.selectedPaths = new Set([item.path, '/photos/other'])
  await s.runBatchDelete()
  expect(ask).toHaveBeenLastCalledWith(t('files.batchDeleteConfirm', { count: 2 }))
  expect(post).toHaveBeenCalledOnce()
  expect(error).toHaveBeenLastCalledWith([t('files.deletedCount', { count: 1 }), t('files.failedCount', { count: 1 }), 'Busy'].join(' · '))
})

it('cancels a stale file deletion after directory navigation during confirmation', async () => {
  const { s } = await setup(Files)
  const answer = gate()
  vi.spyOn(dialog, 'confirmAction').mockReturnValue(answer.promise)
  const del = vi.spyOn(apiClient, 'DELETE')
  const post = vi.spyOn(apiClient, 'POST')
  s.currentPath = '/old'
  s.selectedPaths = new Set(['/old/file'])
  const single = s.removeEntry({ name: 'file', path: '/old/file' })
  const batch = s.runBatchDelete()
  s.currentPath = '/new'
  answer.resolve(true)
  await Promise.all([single, batch])
  expect(del).not.toHaveBeenCalled()
  expect(post).not.toHaveBeenCalled()
})
