import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { t } from '@/i18n'
import { apiClient } from '@/api/client'
import AgentTaskDialog from './AgentTaskDialog.vue'

enableAutoUnmount(afterEach)
const projects = [{ id: 1, name: 'Archive', archived: true }, { id: 2, name: 'MoonBean' }]
const profiles = [{ name: 'Coder', slug: 'coder', enabled: true }]
const prefill = { title: 'Release', content: 'Test @{agent:coder}\n- [x] done\n- [ ] check @{agent:other}', source: 'Notes' }
const created = { task: { id: 33 } }
let post
beforeEach(() => {
  setActivePinia(createPinia())
  post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: created })
})
afterEach(() => vi.restoreAllMocks())

function open(props = {}) {
  const wrapper = mount(AgentTaskDialog, {
    props: { projects, profiles, ...props },
    attachTo: document.body,
  })
  // Exercise the actual teleported form so field focus and identity are observable.
  return Object.assign(new DOMWrapper(document.body), { emitted: event => wrapper.emitted(event) })
}

it('uses the current project in Agent Hub and prevents duplicate shortcut submissions', async () => {
  const w = open({ initialProject: 2 })
  expect(w.get('select').element.value).toBe('2')
  await w.get('input[type=text]').setValue('Check release')
  const editor = w.get('[role=textbox]')
  editor.element.textContent = 'Check @{agent:coder}'
  await editor.trigger('input')
  let done
  post.mockReturnValueOnce(new Promise(resolve => { done = resolve }))
  await editor.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await editor.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][1].body).toMatchObject({ project_id: 2, dispatch_agent: 'coder' })
  done({ data: created })
  await flushPromises()
  expect(w.emitted('created')).toEqual([[created]])
})

it('requires explicit project and recipient choices and keeps imported mentions inert', async () => {
  const w = open({ prefill })
  const [project, recipient] = w.findAll('select')
  expect(project.element.value).toBe('')
  expect(project.text()).not.toContain('Archive')
  expect(recipient.element.value).toBe('')
  expect(w.get('[role=textbox]').text()).toBe('Test @coder\n- [x] done\n- [ ] check @other')
  expect(w.find('[data-agent-slug]').exists()).toBe(false)
  await w.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await project.setValue('2')
  await w.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  expect(post).not.toHaveBeenCalled()
  await recipient.setValue(':draft')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledWith('/api/v1/agents/tasks', { body: {
    title: 'Release', body: 'Test @coder\n- [x] done\n- [ ] check @other',
    project_id: 2, dispatch_agent: undefined, approval_mode: undefined, attachment_ids: [],
  } })
})

it('allows editing before dispatch, preserves user edits after errors and leaves the source alone', async () => {
  const w = open({ prefill })
  const [project, recipient, approval] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue('coder')
  expect(w.findAll('select')[2].element).toBe(approval.element)
  await approval.setValue('approval')
  await w.get('input[type=text]').setValue('My task')
  const editor = w.get('[role=textbox]')
  editor.element.textContent = 'My requirements'
  await editor.trigger('input')
  post.mockResolvedValueOnce({ error: {} })
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(w.emitted('created')).toBeUndefined()
  expect(w.get('input[type=text]').element.value).toBe('My task')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post.mock.calls[1][1].body).toEqual({
    title: 'My task', body: 'My requirements', project_id: 2, dispatch_agent: 'coder',
    approval_mode: 'approval', attachment_ids: [],
  })
  expect(prefill.title).toBe('Release')
  expect(prefill.content).toContain('@{agent:coder}')
})

it('previews imported files and binds only those kept, without re-uploading', async () => {
  const files = [
    { source: 'note', id: 1, media_type: 'image/png', size: 1024, name: 'screen.png' },
    { source: 'note', id: 2, media_type: 'text/plain', size: 36, name: 'trace.txt' },
  ]
  const w = open({ prefill: { ...prefill, files } })
  expect(w.get('img[alt="screen.png"]').attributes('src')).toBe('/api/v1/notes/files/1?preview=1')
  expect(w.get('a[download="trace.txt"]').attributes('href')).toBe('/api/v1/notes/files/2')
  expect(post).not.toHaveBeenCalled()
  await w.get('button[aria-label*="trace.txt"]').trigger('click')
  expect(w.find('a[download="trace.txt"]').exists()).toBe(false)
  expect(files.length).toBe(2)
  const [project, recipient] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue(':draft')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][1].body).toMatchObject({
    attachment_refs: [{ source: 'note', id: 1 }], attachment_ids: [], dispatch_agent: undefined,
  })
})

const serverFile = (name, size = 76) => ({
  name, path: '/docs/' + name, size, mod_time: '2026-01-02T01:02:03.123456789Z', version: 'dev-ino-ctime',
})
const staged = (id, filename) => ({ data: { attachment: {
  id, filename, is_image: true, url: '/api/v1/agents/attachments/' + id + '/raw',
} } })
const button = (w, text) => w.findAll('button').find(b => b.text() === text)
const importButton = (w, count = 1) => button(w, t('agents.importConfirm', { count }))

it('waits for explicit snapshot import, preserves precision and submits only IDs once', async () => {
  const file = serverFile('report.png')
  const w = open({ prefill: { ...prefill, serverFiles: [file] } })
  const [project, recipient] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue(':draft')
  await w.get('form').trigger('submit')
  expect(post).not.toHaveBeenCalled()
  expect(w.find('img[alt="report.png"]').exists()).toBe(false)
  let finish
  post.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const trigger = importButton(w)
  await trigger.trigger('click')
  await trigger.trigger('click')
  await w.get('form').trigger('submit')
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][0]).toBe('/api/v1/agents/attachments/import')
  const { path, size, mod_time, version } = file
  expect(post.mock.calls[0][1].body).toEqual({ path, size, mod_time, version })
  finish(staged(7, file.name))
  await flushPromises()
  expect(w.get('img[alt="report.png"]').attributes('src')).toBe('/api/v1/agents/attachments/7/raw')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post.mock.calls[1][0]).toBe('/api/v1/agents/tasks')
  const body = post.mock.calls[1][1].body
  expect(body.attachment_ids).toEqual([7])
  expect(body.dispatch_agent).toBeUndefined()
  expect(JSON.stringify(body)).not.toContain('/docs/')
})

it('keeps edited text and completed snapshots after a partial failure and can exclude a stale file', async () => {
  const w = open({ prefill: { ...prefill, serverFiles: [serverFile('ready.png'), serverFile('stale.txt'), serverFile('retry.txt')] } })
  const [project, recipient] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue('coder')
  await w.get('input[type=text]').setValue('Updated')
  post.mockResolvedValueOnce(staged(9, 'ready.png')).mockResolvedValueOnce({ response: { status: 409 } })
    .mockRejectedValueOnce(new Error('offline'))
  await importButton(w, 3).trigger('click')
  await flushPromises()
  expect(w.findAll('[role=alert]')).toHaveLength(2)
  await w.get('form').trigger('submit')
  expect(post).toHaveBeenCalledTimes(3)
  await w.get('button[aria-label*="stale.txt"]').trigger('click')
  post.mockResolvedValueOnce(staged(10, 'retry.txt'))
  await importButton(w).trigger('click')
  await flushPromises()
  expect(post.mock.calls[3][1].body.path).toBe('/docs/retry.txt')
  expect(w.findAll('[role=alert]')).toHaveLength(0)
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post.mock.calls[4][1].body).toMatchObject({
    title: 'Updated', attachment_ids: [9, 10], dispatch_agent: 'coder',
  })
})

it('can mix picked files and note references, remove either and cancel without creating anything', async () => {
  const file = serverFile('copy.png')
  const w = open({ prefill: { ...prefill, files: [
    { source: 'note', id: 7, name: 'note.png', size: 3, media_type: 'image/png' },
  ] } })
  vi.spyOn(apiClient, 'GET').mockResolvedValueOnce({ data: { default_home: '/docs', quick_roots: [] } })
    .mockResolvedValueOnce({ data: { path: '/docs', entries: [{ ...file, mode: '-rw-------' }] } })
  await button(w, t('files.pickServerFiles')).trigger('click')
  await flushPromises()
  await w.get('input[type=checkbox]').setValue(true)
  const picker = w.findAll('[role=dialog]').at(-1)
  await picker.get('button[data-variant=primary]').trigger('click')
  expect(w.findAll('[role=dialog]')).toHaveLength(1)
  expect(post).not.toHaveBeenCalled()
  post.mockResolvedValueOnce(staged(7, file.name))
  await importButton(w).trigger('click')
  await flushPromises()
  expect(w.get('img[alt="note.png"]').attributes('src')).toBe('/api/v1/notes/files/7?preview=1')
  await w.get('button[aria-label*="copy.png"]').trigger('click')
  expect(w.find('img[alt="copy.png"]').exists()).toBe(false)
  expect(w.find('img[alt="note.png"]').exists()).toBe(true)
  await button(w, t('common.cancel')).trigger('click')
  expect(w.emitted('close')).toHaveLength(1)
  expect(post).toHaveBeenCalledTimes(1)
})

it('can stop a batch without losing confirmed snapshots, then import only the remaining files', async () => {
  const files = ['one.txt', 'two.txt', 'three.txt'].map(name => serverFile(name))
  const w = open({ prefill: { ...prefill, serverFiles: files } })
  expect(w.text()).toContain(t('agents.awaitingImport', { count: 3 }))
  expect(w.text()).not.toContain(t('agents.includedFiles', { count: 3 }))
  post.mockResolvedValueOnce(staged(1, 'one.txt')).mockImplementationOnce((_, { signal }) =>
    new Promise((_, reject) => signal.addEventListener('abort', () => reject(signal.reason))))
  await importButton(w, 3).trigger('click')
  await flushPromises()
  await button(w, t('agents.stopImport')).trigger('click')
  await flushPromises()
  expect(w.emitted('close')).toBeUndefined()
  expect(w.findAll('[role=alert]')).toHaveLength(0)
  expect(w.text()).toContain(t('agents.includedFiles', { count: 1 }))
  expect(w.text()).toContain(t('agents.awaitingImport', { count: 2 }))
  expect(post).toHaveBeenCalledTimes(2)
  post.mockResolvedValueOnce(staged(2, 'two.txt')).mockResolvedValueOnce(staged(3, 'three.txt'))
  await importButton(w, 2).trigger('click')
  await flushPromises()
  expect(post.mock.calls.map(([, options]) => options.body.path)).toEqual([
    '/docs/one.txt', '/docs/two.txt', '/docs/two.txt', '/docs/three.txt',
  ])
  expect(w.text()).toContain(t('agents.includedFiles', { count: 3 }))
})

it('distinguishes identically named files from different directories before import', async () => {
  const one = serverFile('report.txt')
  const two = { ...one, path: '/archive/report.txt' }
  const w = open({ prefill: { ...prefill, serverFiles: [one, two] } })
  expect(w.text()).toContain('/docs')
  expect(w.text()).toContain('/archive')
  expect(post).not.toHaveBeenCalled()
})
