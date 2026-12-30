import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { h } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import AppLaunch from '@/components/AppLaunch.vue'
import { usePortalStore } from '@/stores/portal'
import { useToastStore } from '@/stores/toast'
import { useSessionStore } from '@/stores/session'
import { useFloatingNoteStore } from '@/stores/floatingNote'
import { useWidgetStore, widgetKey } from '@/stores/widgets'
import { useAgentTask } from '@/stores/agentTask'
import ServerFilePicker from '@/components/ServerFilePicker.vue'
import FloatingNote from '@/components/notes/FloatingNote.vue'
import * as dialog from '@/composables/useAppDialog'
import NotesPage from './NotesPage.vue'

const path = '/apps/notes'
const work = { id: 'a'.repeat(32), title: 'Work', archived: false, preview: '', revision: 1, updated_at: 1 }
const archive = { ...work, id: 'b'.repeat(32), title: 'Archive', archived: true }
let get, put
enableAutoUnmount(afterEach)
beforeEach(() => {
  setActivePinia(createPinia())
  useSessionStore().user = { id: 20, created_at: 42 }
  sessionStorage.clear()
  localStorage.clear()
  get = vi.spyOn(apiClient, 'GET').mockImplementation(async (url, { params }) => {
    if (url === '/api/v1/notes') return { data: { notes: [params.query.archived ? archive : work] } }
    const note = [work, archive].find(note => note.id === params.path.id)
    return note ? { data: note } : { response: { status: 404 } }
  })
  put = vi.spyOn(apiClient, 'PUT').mockImplementation(async (_, { params, body }) => ({
    data: { ...body, id: params.path.id, revision: body.revision + 1, updated_at: Date.now(), preview: '' },
  }))
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

async function render(query, { modal = false, mobile = false, launch = false, editor = false } = {}) {
  vi.stubGlobal('matchMedia', () => Object.assign(new EventTarget(), { matches: mobile }))
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  const portal = usePortalStore()
  if (modal) portal.openModalApp(path, query)
  await router.push(modal ? '/' : { path, query })
  const page = launch ? { render: () => h(AppLaunch, { path, page: true }, () => h(NotesPage)) } : NotesPage
  const wrapper = mount(page, {
    attachTo: document.body,
    global: {
      plugins: [router], provide: { inAppModal: modal },
      stubs: { NoteEditor: !editor, ServerFilePicker: true, AppHeaderSearch: true },
    },
  })
  await flushPromises()
  async function visit(query) {
    if (modal) portal.openModalApp(path, query)
    else await router.push({ path, query, force: true })
    await flushPromises()
  }
  return { wrapper, router, portal, visit, title: () => wrapper.get('.note-title') }
}

function renderSticky(id, router) {
  return mount(FloatingNote, {
    props: { widget: useWidgetStore().get('note', id) },
    global: {
      plugins: [router],
      stubs: { WidgetFrame: { emits: ['open'], template: '<div><button data-open @click="$emit(\'open\')" /><slot /></div>' } },
    },
  })
}

it('saves and delegates a server reference alone, then detaches it without a file operation', async () => {
  const { wrapper } = await render({ new: '1' }, { mobile: true, editor: true })
  const ref = { name: 'plan.md', path: '/server/plan.md', size: 100 }
  const pick = () => wrapper.get('[aria-label="' + t('files.referenceServer') + '"]').trigger('click')
  const save = async () => {
    await wrapper.get('.note-scroll').trigger('keydown', { key: 's', ctrlKey: true })
    await flushPromises()
  }
  const remove = vi.spyOn(apiClient, 'DELETE')
  const fetch = vi.fn()
  vi.stubGlobal('fetch', fetch)
  await pick()
  const picker = wrapper.getComponent(ServerFilePicker)
  expect(picker.props('limit')).toBe(64)
  picker.vm.$emit('select', [{ ...ref, version: 'do-not-save', mode: '-rw-r--r--' }])
  await flushPromises()
  await save()
  expect(put).toHaveBeenCalledOnce()
  expect(put.mock.calls[0][1].body.blocks[0]).toEqual({ kind: 'reference', reference: ref })
  expect(wrapper.get('.ProseMirror').text()).toContain(ref.name)
  expect(wrapper.find('[aria-label="' + t('common.download') + ' plan.md"]').exists()).toBe(true)
  await pick()
  expect(wrapper.getComponent(ServerFilePicker).props('excluded')).toEqual([ref.path])
  wrapper.getComponent(ServerFilePicker).vm.$emit('close')
  await wrapper.get('[aria-label="' + t('agents.delegate') + '"]').trigger('click')
  expect(useAgentTask().prefill).toMatchObject({ title: ref.name, content: '', references: [ref] })
  await wrapper.get('[aria-label="' + t('files.removeReference') + ' plan.md"]').trigger('click')
  await save()
  expect(put.mock.calls[1][1].body.blocks).toEqual([{ kind: 'text', text: '' }])
  expect(remove).not.toHaveBeenCalled()
  expect(fetch).not.toHaveBeenCalled()
})

it('opens the requested archived note on mobile and returns to the archive list', async () => {
  const { title, wrapper, visit } = await render({ note: archive.id }, { mobile: true })
  expect(title().element.value).toBe(archive.title)
  expect(wrapper.find('aside').exists()).toBe(false)
  await wrapper.get('.note-tools button').trigger('click')
  await flushPromises()
  expect(wrapper.get('.note-row').text()).toContain(archive.title)
  await visit({ note: work.id })
  expect(title().element.value).toBe(work.title)
})

it('focuses a new title only after the launch overlay stops hiding the editor', async () => {
  let onFrame
  vi.stubGlobal('requestAnimationFrame', callback => { onFrame = callback })
  const { title } = await render({ new: '1' }, { launch: true })
  const field = title().element
  expect(field.closest('.app-launch-pending')).toBeNull()
  expect(document.activeElement).not.toBe(field)
  onFrame()
  expect(document.activeElement).toBe(field)
})

it('focuses one blank draft and switches the fullscreen target to its ID as soon as it has content', async () => {
  const { title, portal, visit } = await render({ new: '1' }, { modal: true })
  const blank = title().element
  expect(blank.value).toBe('')
  expect(document.activeElement).toBe(blank)
  await visit({ new: '1' })
  expect(title().element).toBe(blank)
  expect(put).not.toHaveBeenCalled()
  expect(portal.modalAppQuery).toEqual({ new: '1' })
  await title().setValue('Draft')
  const id = portal.modalAppQuery.note
  expect(id).toMatch(/^[a-f0-9]{32}$/)
  await visit({ note: archive.id })
  expect(put).toHaveBeenCalledOnce()
  expect(put.mock.calls[0][1]).toMatchObject({ params: { path: { id } }, body: { title: 'Draft' } })
  expect(title().element.value).toBe(archive.title)
  expect(portal.modalAppQuery).toEqual({ note: archive.id })
})

it('keeps the unsaved draft, its recovery copy and its fullscreen target on conflict', async () => {
  const { title, portal, visit, wrapper } = await render({ note: work.id }, { modal: true })
  put.mockResolvedValueOnce({ response: { status: 409 } })
  await title().setValue('Keep me')
  await visit({ note: archive.id })
  await visit({ new: '1' })
  expect(wrapper.get('[role="alert"]').text()).toContain(t('notes.conflict'))
  expect(title().element.value).toBe('Keep me')
  expect(portal.modalAppQuery).toEqual({ note: work.id })
  expect(sessionStorage.getItem('mingyue.notes.pending.20.42')).toContain('Keep me')
  expect(put).toHaveBeenCalledOnce()
})

it('recovers the last local draft instead of replaying a new command on reload', async () => {
  sessionStorage.setItem('mingyue.notes.pending.20.42', JSON.stringify({ ...work, title: 'Recovered' }))
  const { title, portal } = await render({ new: '1' }, { modal: true })
  expect(title().element.value).toBe('Recovered')
  expect(portal.modalAppQuery).toEqual({ note: work.id })
  expect(put).toHaveBeenCalledOnce()
})

it('ignores stale reads when a second link arrives before the first response', async () => {
  let finish
  get.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const { title, visit, wrapper } = await render({ note: archive.id })
  await visit({ note: work.id })
  expect(title().element.value).toBe(work.title)
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  finish({ data: archive })
  await flushPromises()
  expect(title().element.value).toBe(work.title)
  expect(wrapper.get('.note-row[aria-current="true"]').text()).toContain(work.title)
})

it.each(['c'.repeat(32), 'invalid'])('reports unavailable target %s without opening an unrelated note', async id => {
  const error = vi.spyOn(useToastStore(), 'error')
  const { portal, wrapper } = await render({ note: id }, { modal: true })
  expect(error).toHaveBeenCalledWith(t('notes.unavailable'))
  expect(portal.modalAppQuery).toEqual({})
  expect(wrapper.find('.note-title').exists()).toBe(false)
  await wrapper.get('.note-row').trigger('click')
  await flushPromises()
  expect(portal.modalAppQuery).toEqual({ note: work.id })
})

it('retains only the latest requested action during an upload and accepts the widget afterward', async () => {
  const { wrapper, title, visit, portal, router } = await render({ note: work.id }, { modal: true })
  const editor = wrapper.getComponent({ name: 'NoteEditor' })
  editor.vm.$emit('uploading', true)
  await visit({ new: '1' })
  await visit({ note: archive.id })
  expect(title().element.value).toBe(work.title)
  editor.vm.$emit('uploading', false)
  await flushPromises()
  expect(title().element.value).toBe(archive.title)
  const floating = useFloatingNoteStore()
  floating.show({ ...work, files: [], blocks: [] })
  await renderSticky(work.id, router).get('[data-open]').trigger('click')
  await flushPromises()
  expect(title().element.value).toBe(work.title)
  expect(portal.modalAppQuery).toEqual({ note: work.id })
})

it('keeps the notebook accessible without falling back to the first note on a network error', async () => {
  const error = vi.spyOn(useToastStore(), 'error')
  get.mockRejectedValueOnce(new Error('offline'))
  const { wrapper } = await render({ note: archive.id })
  expect(error).toHaveBeenCalledWith(t('notes.loadFailed'))
  expect(wrapper.find('.note-title').exists()).toBe(false)
  expect(wrapper.get('.note-row').text()).toContain(work.title)
})

it('shares a pending save between rapid requests and opens only the final destination', async () => {
  const { title, visit, portal } = await render({ note: work.id }, { modal: true })
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  await title().setValue('Pending')
  await visit({ note: archive.id })
  await visit({ new: '1' })
  expect(title().element.value).toBe('Pending')
  finish({ data: { ...work, title: 'Pending', revision: 2 } })
  await flushPromises()
  expect(put).toHaveBeenCalledOnce()
  expect(get.mock.calls.some(([, options]) => options.params.path?.id === archive.id)).toBe(false)
  expect(title().element.value).toBe('')
  expect(portal.modalAppQuery).toEqual({ new: '1' })
})

it('keeps a late edit if saving it fails during a note switch', async () => {
  const { title, visit, wrapper } = await render({ note: work.id })
  let finish
  get.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  await visit({ note: archive.id })
  put.mockRejectedValueOnce(new Error('offline'))
  await title().setValue('Late composition')
  finish({ data: archive })
  await flushPromises()
  expect(title().element.value).toBe('Late composition')
  expect(wrapper.get('[role="alert"]').text()).toContain(t('notes.saveFailed'))
  expect(put).toHaveBeenCalledOnce()
})

it('opens the widget target when mobile notes was not mounted yet', async () => {
  const floating = useFloatingNoteStore()
  floating.show({ ...work, blocks: [], files: [] })
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/')
  usePortalStore().isMobile = true
  await renderSticky(work.id, router).get('[data-open]').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe('/apps/notes?note=' + work.id)
  const { title } = await render(router.currentRoute.value.query, { mobile: true })
  expect(title().element.value).toBe(work.title)
})

it('reuses each own sticky, brings it forward, and archives or deletes only the active note', async () => {
  const second = { ...work, title: 'Second', id: 'd'.repeat(32) }
  const rows = [work, second].map(note => ({ ...note, blocks: [{ kind: 'check', text: note.title }], files: [] }))
  get.mockImplementation(async (url, { params }) => url === '/api/v1/notes'
    ? { data: { notes: [] } } : { data: rows.find(row => row.id === params.path.id) })
  put.mockImplementation(async (_, { params, body }) => {
    const row = rows.find(row => row.id === params.path.id)
    Object.assign(row, body, { revision: body.revision + 1 })
    return { data: row }
  })
  const { wrapper, router, title, visit } = await render({ note: work.id }, { modal: true })
  const widgets = useWidgetStore()
  const store = useFloatingNoteStore()
  const click = async key => {
    await wrapper.get('button[aria-label="' + t(key) + '"]').trigger('click')
    await flushPromises()
  }
  await click('notes.float')
  const firstSticky = renderSticky(work.id, router)
  await visit({ note: second.id })
  await click('notes.float')
  const otherSticky = renderSticky(second.id, router)
  expect(firstSticky.get('[role=checkbox]').text()).toBe('Work')
  expect(otherSticky.get('[role=checkbox]').text()).toBe('Second')
  await title().setValue('Editing the second')
  expect(store.get(work.id).note.title).toBe('Work')
  expect(store.get(second.id).note.title).toBe('Editing the second')
  await firstSticky.get('[data-open]').trigger('click')
  await flushPromises()
  expect(title().element.value).toBe('Work')
  expect(store.get(second.id).note.title).toBe('Editing the second')
  widgets.fold('note', work.id)
  await click('widget.show')
  expect(widgets.get('note', work.id).collapsed).toBe(false)
  expect(widgets.stack.at(-1)).toBe(widgetKey(widgets.get('note', work.id)))
  expect(widgets.items).toHaveLength(2)
  await click('notes.archive')
  expect(store.get(work.id)).toBeUndefined()
  expect(store.get(second.id).note.title).toBe('Editing the second')
  await visit({ note: work.id })
  await click('notes.restore')
  expect(store.get(work.id)).toBeUndefined()
  await visit({ note: work.id })
  await click('notes.float')
  await otherSticky.get('[data-open]').trigger('click')
  await flushPromises()
  expect(title().element.value).toBe('Editing the second')
  vi.spyOn(dialog, 'confirmAction').mockResolvedValue(true)
  const remove = vi.spyOn(apiClient, 'DELETE').mockResolvedValue({ response: { ok: true, status: 200 } })
  await click('notes.remove')
  expect(remove.mock.calls[0][1].params.path.id).toBe(second.id)
  expect(store.get(second.id)).toBeUndefined()
  expect(store.get(work.id).note.title).toBe('Work')
})

it('locks the destination during a sticky-to-editor handoff without blocking unrelated notes', async () => {
  const { visit, title } = await render({ new: '1' }, { modal: true })
  const row = { ...work, blocks: [{ kind: 'check', text: 'Ship' }], files: [] }
  const other = { ...row, id: 'f'.repeat(32), title: 'Other' }
  const store = useFloatingNoteStore()
  store.show(row)
  store.show(other)
  let finishWrite, finishRead
  put.mockImplementationOnce(() => new Promise(resolve => { finishWrite = resolve }))
  get.mockImplementationOnce(() => new Promise(resolve => { finishRead = resolve }))
  const saving = store.toggle(row.id, 0)
  await visit({ note: row.id })
  expect(finishRead).toBeUndefined()
  const updated = { ...row, revision: 2, blocks: [{ ...row.blocks[0], checked: true }] }
  finishWrite({ data: updated })
  await saving
  await flushPromises()
  expect(store.get(row.id).locked).toBe(true)
  expect(store.get(other.id).locked).toBe(false)
  await store.toggle(row.id, 0)
  expect(put).toHaveBeenCalledOnce()
  finishRead({ data: updated })
  await flushPromises()
  expect(store.get(row.id).locked).toBe(false)
  expect(store.get(row.id).note.blocks[0].checked).toBe(true)
  expect(title().element.value).toBe(work.title)
})
