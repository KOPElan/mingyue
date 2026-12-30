import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import FilesWidget from './FilesWidget.vue'

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())
const file = (path, extra = {}) => ({ path, name: path.split('/').at(-1), size: 12, mode: '-rw-r--r--', ...extra })
const dir = (path, entries = [], parent = '/') => ({ data: { path, entries, parent } })
let get
beforeEach(() => {
  localStorage.clear()
  setActivePinia(createPinia())
  useSessionStore().user = { id: 7, created_at: '2026-01-01' }
  get = vi.spyOn(apiClient, 'GET')
})

async function setup(target = '/work', collapsed = false) {
  const widgets = useWidgetStore()
  widgets.add('files', target)
  if (collapsed) widgets.fold('files')
  const widget = widgets.get('files')
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:pathMatch(.*)*', component: {} }] })
  await router.push('/')
  const open = vi.spyOn(usePortalStore(), 'openFilesAt')
  const setTarget = vi.spyOn(widgets, 'setTarget')
  const w = mount(FilesWidget, {
    props: { widget },
    global: {
      plugins: [router],
      stubs: { WidgetFrame: { emits: ['open'], template: '<section><button class="launch" @click="$emit(\'open\')" /><slot /></section>' } },
    },
  })
  await flushPromises()
  const button = name => w.get('button[aria-label="' + t(name) + '"]')
  return { w, widget, router, open, setTarget, button }
}

it('browses from home, preserves the successful directory and opens folders and files in File Manager', async () => {
  const child = file('/home/docs', { is_dir: true })
  const note = file('/home/docs/notes & #1.md')
  get.mockResolvedValueOnce(dir('/home', [child]))
    .mockResolvedValueOnce(dir(child.path, [note], '/home'))
    .mockResolvedValueOnce(dir('/home', [child]))
  const { w, widget, router, open, setTarget, button } = await setup('')
  expect(widget.target).toBe('/home')
  await w.get('li button[aria-label]').trigger('click')
  expect(open).toHaveBeenLastCalledWith({ dir: child.path }, router)
  await w.get('li button').trigger('click')
  await flushPromises()
  expect(setTarget).toHaveBeenLastCalledWith('files', child.path)
  await w.get('.launch').trigger('click')
  expect(usePortalStore().activeModalAppPath).toBe('/apps/files')
  expect(open).toHaveBeenLastCalledWith({ dir: child.path }, router)
  usePortalStore().isMobile = true
  await w.get('li button').trigger('click')
  await flushPromises()
  expect(open).toHaveBeenLastCalledWith({ dir: child.path, filePath: note.path }, router)
  expect(router.currentRoute.value.query).toEqual({ path: child.path, file: note.path })
  const download = new URL(w.get('a').element.href)
  expect(download.searchParams.get('path')).toBe(note.path)
  expect(download.searchParams.get('download')).toBe('1')
  await w.get('button[aria-haspopup="dialog"]').trigger('click')
  expect(useAgentTask().prefill.references[0].path).toBe(note.path)
  await button('files.parentDir').trigger('click')
  await flushPromises()
  expect(widget.target).toBe('/home')
  expect(get.mock.calls.map(([path, opts]) => [path, opts.params.query.path])).toEqual([
    ['/api/v1/files/list', ''], ['/api/v1/files/list', '/home/docs'], ['/api/v1/files/list', '/home'],
  ])
})

it('reuses the full-page Files instance for directory and file jumps from a pinned widget', async () => {
  const portal = usePortalStore()
  const note = file('/selected/notes.txt')
  get.mockResolvedValueOnce(dir('/selected', [note]))
  const { w, router } = await setup('/selected')
  useWidgetStore().toggleLayer('files')
  await router.push('/apps/files?path=/original')
  await w.get('.launch').trigger('click')
  await flushPromises()
  expect(portal.activeModalAppPath).toBeNull()
  expect(router.currentRoute.value.query).toEqual({ path: '/selected' })
  expect(portal.consumeFilesLaunchTarget()?.dir).toBe('/selected')
  await w.get('li button').trigger('click')
  await flushPromises()
  expect(portal.activeModalAppPath).toBeNull()
  expect(router.currentRoute.value.query).toEqual({ path: '/selected', file: note.path })
  expect(portal.consumeFilesLaunchTarget()).toMatchObject({ dir: '/selected', filePath: note.path })
})

it('does not remember an inaccessible child and recovers from a removed directory', async () => {
  get.mockResolvedValueOnce(dir('/work', [file('/work/private', { is_dir: true })]))
    .mockResolvedValueOnce({ error: { detail: 'denied' } })
    .mockResolvedValueOnce(dir('/work'))
    .mockRejectedValueOnce(new Error('gone'))
    .mockResolvedValueOnce(dir('/home'))
  const { w, widget, button } = await setup()
  await w.get('li button').trigger('click')
  await flushPromises()
  expect(w.get('[role="alert"]').text()).toContain('denied')
  expect(widget.target).toBe('/work')
  await w.get('[title="/work"]').trigger('click')
  await flushPromises()
  expect(w.get('[role="status"]').text()).toBe(t('widget.filesEmpty'))
  await button('common.refresh').trigger('click')
  await flushPromises()
  expect(w.get('[role="alert"]').text()).toContain(t('files.readFailed'))
  await w.findAll('button').find(b => b.text() === t('files.homeDir')).trigger('click')
  await flushPromises()
  expect(widget.target).toBe('/home')
})

it('defers folded widgets, ignores replaced requests and bounds large listings', async () => {
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(dir('/new', [
      file('/new/link', { is_symlink: true }), file('/new/pipe', { mode: 'prw-------' }),
      ...Array.from({ length: 19 }, (_, i) => file('/new/' + i)),
    ]))
  const { w, widget } = await setup('/old', true)
  expect(get).not.toHaveBeenCalled()
  useWidgetStore().fold('files')
  await flushPromises()
  useWidgetStore().add('files', '/new')
  await flushPromises()
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  finish(dir('/old', [file('/old/stale')]))
  await flushPromises()
  expect(widget.target).toBe('/new')
  expect(w.text()).not.toContain('stale')
  expect(w.findAll('li')).toHaveLength(20)
  for (const row of w.findAll('li').slice(0, 2)) {
    expect(row.find('a, [aria-haspopup="dialog"]').exists()).toBe(false)
  }
  await w.get('.my-pagination button:last-child').trigger('click')
  expect(w.findAll('li')).toHaveLength(1)
  expect(w.get('li').text()).toContain('18')
  expect(get).toHaveBeenCalledTimes(2)
})

it('never saves a late directory response to another account', async () => {
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const { w } = await setup('')
  useSessionStore().user = { id: 8, created_at: '2026-01-02' }
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  useWidgetStore().add('files', '/new-home')
  finish(dir('/old-home', [file('/old-home/private')]))
  await flushPromises()
  expect(useWidgetStore().get('files').target).toBe('/new-home')
  expect(w.text()).not.toContain('private')
})

it('cancels navigation on fold and resumes from the last successful directory', async () => {
  let finish
  get.mockResolvedValueOnce(dir('/work', [file('/work/docs', { is_dir: true })]))
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(dir('/work', [file('/work/photo.jpg', { category: 'image' })]))
  const { w, widget } = await setup()
  const widgets = useWidgetStore()
  await w.get('li button').trigger('click')
  expect(w.get('[role="status"]').text()).toBe(t('files.readingDir'))
  widgets.fold('files')
  expect(get.mock.calls[1][1].signal.aborted).toBe(true)
  widgets.fold('files')
  await flushPromises()
  expect(get.mock.calls[2][1].params.query.path).toBe('/work')
  finish(dir('/work/docs', [file('/work/docs/stale')]))
  await flushPromises()
  expect(widget.target).toBe('/work')
  expect(w.get('li').text()).toContain('photo.jpg')
  expect(w.getComponent({ name: 'FileEntryIcon' }).props('item').category).toBe('image')
})
