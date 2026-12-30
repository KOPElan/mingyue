import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import FloatingNote from '@/components/notes/FloatingNote.vue'
import { apiClient } from '@/api/client'
import { useWidgetStore, widgetKey } from './widgets'
import { useSessionStore } from './session'
import { useFloatingNoteStore } from './floatingNote'

const original = {
  id: 'a'.repeat(32), title: 'Private title', revision: 2, pinned: true, archived: false, updated_at: 1,
  blocks: [{ kind: 'text', text: 'Private details' }, { kind: 'check', text: 'Ship' }, { kind: 'file', file_id: 5 }],
  files: [{ id: 5, name: 'file.png', size: 1, media_type: 'image/png' }],
}
const second = {
  ...original, id: 'b'.repeat(32), title: 'Second note', pinned: false,
  blocks: [{ kind: 'text', text: 'Other details' }, { kind: 'check', text: 'Review' }],
}
const owner = { id: 1, created_at: '2026-01-01' }
let widgets
let store
let session
let put
beforeEach(() => {
  localStorage.clear()
  setActivePinia(createPinia())
  session = useSessionStore()
  session.user = owner
  session.authenticated = true
  widgets = useWidgetStore()
  store = useFloatingNoteStore()
  put = vi.spyOn(apiClient, 'PUT').mockResolvedValue({ data: { id: original.id, revision: 3, updated_at: 2 } })
  store.show(original)
})
afterEach(() => {
  localStorage.clear()
  vi.restoreAllMocks()
})

it('stores only presentation state, restores per user and dismisses without deleting the note', async () => {
  const get = vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: original })
  const remove = vi.spyOn(apiClient, 'DELETE')
  widgets.move('note', { x: 24, y: 70 }, original.id)
  widgets.fold('note', original.id)
  expect(JSON.parse(localStorage.getItem(localStorage.key(0)))).toEqual({
    id: original.id, position: { x: 24, y: 70 }, collapsed: true,
  })
  session.user = { ...owner, id: 2 }
  expect(store.get(original.id)).toBeUndefined()
  session.user = owner
  await flushPromises()
  expect(get).toHaveBeenCalledOnce()
  expect(store.get(original.id).note.title).toBe(original.title)
  expect(widgets.get('note', original.id).position).toEqual({ x: 24, y: 70 })
  expect(widgets.get('note', original.id).collapsed).toBe(true)
  store.close(original.id)
  expect(localStorage.length).toBe(0)
  expect(remove).not.toHaveBeenCalled()
  expect(put).not.toHaveBeenCalled()
})

it('uses the live editor and hands checks back to the server when it closes', async () => {
  const toggle = vi.fn()
  const disconnect = store.connect({
    current: () => ({ ...original, title: 'Not yet saved' }),
    locked: () => false,
    toggle,
  })
  expect(store.get(original.id).note.title).toBe('Not yet saved')
  await store.toggle(original.id, 1)
  expect(toggle).toHaveBeenCalledWith(1)
  expect(put).not.toHaveBeenCalled()
  disconnect()
  await store.toggle(original.id, 0)
  expect(put).not.toHaveBeenCalled()
  await store.toggle(original.id, 1)
  expect(put).toHaveBeenCalledOnce()
  expect(put.mock.calls[0][1].body).toEqual({
    revision: 2, title: original.title, archived: false, pinned: true,
    blocks: [original.blocks[0], { kind: 'check', text: 'Ship', checked: true }, original.blocks[2]],
  })
  expect(store.get(original.id).note.revision).toBe(3)
  expect(original.blocks[1].checked).toBeUndefined()
  store.receive({ ...original, revision: 4, archived: true })
  expect(store.get(original.id)).toBeUndefined()
})

it('never resolves an unsaved line to another reference, and preserves references on checklist edits', async () => {
  const ref = { kind: 'reference', reference: { name: 'plan', path: '/private/plan', size: 99 } }
  const draft = { ...original, blocks: [ref, original.blocks[1]] }
  store.receive(draft)
  const url = store.get(original.id).referenceURLs.get('/private/plan')
  expect(url).toBe('/api/v1/notes/' + original.id + '/references/0?revision=2')
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: {} }] })
  const floating = mount(FloatingNote, {
    props: { widget: widgets.get('note', original.id) },
    global: { plugins: [router], stubs: { WidgetFrame: { template: '<div><slot /></div>' } } },
  })
  expect(floating.getComponent(FileReferenceCard).props()).toMatchObject({ url, name: 'plan', removable: false })
  floating.unmount()
  const other = { kind: 'reference', reference: { name: 'new', path: '/other/new', size: 123 } }
  const disconnect = store.connect({ current: () => ({ ...draft, blocks: [other, ref] }), locked: () => false })
  expect(store.get(original.id).referenceURLs.get('/other/new')).toBeUndefined()
  expect(store.get(original.id).referenceURLs.get('/private/plan')).toBe(url)
  disconnect()
  await store.toggle(original.id, 1)
  expect(put.mock.calls[0][1].body.blocks).toEqual([ref, { ...original.blocks[1], checked: true }])
  expect(store.get(original.id).referenceURLs.get('/private/plan')).toBe(url.replace('revision=2', 'revision=3'))
  expect(localStorage.getItem(localStorage.key(0))).not.toContain('/private/')
})

it('refreshes a conflict without toggling a different item in the new version', async () => {
  put.mockResolvedValueOnce({ response: { status: 409 } })
  vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: { ...original, revision: 6, blocks: [{ kind: 'text', text: 'Updated' }] } })
  await store.toggle(original.id, 1)
  expect(put).toHaveBeenCalledOnce()
  expect(store.get(original.id).note.revision).toBe(6)
  expect(store.get(original.id).issue).toBe('changed')
})

it('keeps a pending write on its own note when another one is added', async () => {
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const first = store.toggle(original.id, 1)
  store.show(second)
  expect(store.get(original.id).locked).toBe(true)
  expect(store.get(second.id).locked).toBe(false)
  put.mockResolvedValueOnce({ data: { id: second.id, revision: 8, updated_at: 3 } })
  await store.toggle(second.id, 1)
  expect(put.mock.calls.map(([, opts]) => opts.params.path.id)).toEqual([original.id, second.id])
  expect(store.get(second.id).note.revision).toBe(8)
  finish({ data: { id: original.id, revision: 3, updated_at: 2 } })
  await first
  expect(store.get(original.id).note.revision).toBe(3)
  expect(store.get(second.id).note.revision).toBe(8)
  expect(store.get(original.id).locked).toBe(false)
})

it('clears an unavailable note on reload and never resurrects it after logout', async () => {
  const get = vi.spyOn(apiClient, 'GET').mockResolvedValueOnce({ response: { status: 404 } })
  await store.refresh(original.id)
  expect(store.get(original.id)).toBeUndefined()
  store.show(original)
  get.mockResolvedValueOnce({ data: original })
  const refreshing = store.refresh(original.id)
  session.user = null
  await refreshing
  expect(store.get(original.id)).toBeUndefined()
})

it('restores a legacy pinned note without leaking its layer to another note or account', async () => {
  const key = 'mingyue.sticky.1.2026-01-01'
  const get = vi.spyOn(apiClient, 'GET').mockImplementation(async (_, { params }) => ({
    data: params.path.id === second.id ? second : original,
  }))
  session.user = null
  localStorage.setItem(key, JSON.stringify({ id: original.id, collapsed: true, position: { x: 24, y: 70 } }))
  localStorage.setItem(key + '.layer', 'pinned')
  session.user = owner
  await flushPromises()
  expect(widgets.get('note', original.id)).toMatchObject({ above: true, collapsed: true, position: { x: 24, y: 70 } })
  store.show(second)
  expect(widgets.get('note', second.id).above).toBe(false)
  widgets.move('note', { x: 102, y: 250 }, second.id)
  store.show(original)
  expect(widgets.get('note', original.id).collapsed).toBe(false)
  expect(widgets.stack.at(-1)).toBe(widgetKey(widgets.get('note', original.id)))
  expect(JSON.parse(localStorage.getItem(key))).toHaveLength(2)
  expect(localStorage.getItem(key)).not.toContain(second.title)
  session.user = { ...owner, id: 3 }
  expect(store.get(original.id)).toBeUndefined()
  expect(store.get(second.id)).toBeUndefined()
  store.show(original)
  expect(widgets.get('note', original.id).above).toBe(false)
  session.user = owner
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(3)
  expect(widgets.get('note', original.id)).toMatchObject({ above: true, position: { x: 24, y: 70 } })
  expect(widgets.get('note', second.id)).toMatchObject({ above: false, position: { x: 102, y: 250 } })
  expect(store.get(second.id).note.title).toBe(second.title)
  widgets.toggleLayer('note', second.id)
  widgets.toggleLayer('note', original.id)
  store.close(original.id)
  session.user = null
  session.user = owner
  await flushPromises()
  expect(widgets.get('note', second.id).above).toBe(true)
  expect(store.get(original.id)).toBeUndefined()
  expect(put).not.toHaveBeenCalled()
})

it('keeps independent refresh, issue and dismissal state for each note', async () => {
  store.show(second)
  let finish
  const get = vi.spyOn(apiClient, 'GET').mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    .mockRejectedValueOnce(new Error('offline'))
  const pending = store.refresh(original.id)
  await store.refresh(second.id)
  expect(store.get(original.id).loading).toBe(true)
  expect(store.get(second.id).issue).toBe('loadFailed')
  widgets.close('note', original.id)
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  store.show({ ...original, revision: 5 })
  finish({ response: { status: 404 } })
  await pending
  expect(store.get(original.id).note.revision).toBe(5)
  store.receive({ ...second, revision: 3, archived: true })
  expect(store.get(second.id)).toBeUndefined()
  expect(store.get(original.id).note.revision).toBe(5)
})

it('isolates late writes even if another account shows a note with the same identifier', async () => {
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const pending = store.toggle(original.id, 1)
  session.user = { ...owner, id: 2 }
  store.show({ ...original, title: 'Next account' })
  finish({ data: { id: original.id, revision: 3, updated_at: 2 } })
  await pending
  expect(store.get(original.id).note).toMatchObject({ title: 'Next account', revision: 2 })
})
