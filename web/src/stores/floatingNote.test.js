import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import FloatingNote from '@/components/notes/FloatingNote.vue'
import { apiClient } from '@/api/client'
import { useWidgetStore } from './widgets'
import { useSessionStore } from './session'
import { useFloatingNoteStore } from './floatingNote'

const original = {
  id: 'a'.repeat(32), title: 'Private title', revision: 2, pinned: true, archived: false, updated_at: 1,
  blocks: [{ kind: 'text', text: 'Private details' }, { kind: 'check', text: 'Ship' }, { kind: 'file', file_id: 5 }],
  files: [{ id: 5, name: 'file.png', size: 1, media_type: 'image/png' }],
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
  widgets.move('note', { x: 24, y: 70 })
  widgets.fold('note')
  expect(JSON.parse(localStorage.getItem(localStorage.key(0)))).toEqual({
    id: original.id, position: { x: 24, y: 70 }, collapsed: true,
  })
  session.user = { ...owner, id: 2 }
  expect(store.note).toBeNull()
  expect(store.id).toBe('')
  session.user = owner
  await flushPromises()
  expect(get).toHaveBeenCalledOnce()
  expect(store.note.title).toBe(original.title)
  expect(widgets.get('note').position).toEqual({ x: 24, y: 70 })
  expect(widgets.get('note').collapsed).toBe(true)
  store.close()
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
  expect(store.note.title).toBe('Not yet saved')
  await store.toggle(1)
  expect(toggle).toHaveBeenCalledWith(1)
  expect(put).not.toHaveBeenCalled()
  disconnect()
  await store.toggle(0)
  expect(put).not.toHaveBeenCalled()
  await store.toggle(1)
  expect(put).toHaveBeenCalledOnce()
  expect(put.mock.calls[0][1].body).toEqual({
    revision: 2, title: original.title, archived: false, pinned: true,
    blocks: [original.blocks[0], { kind: 'check', text: 'Ship', checked: true }, original.blocks[2]],
  })
  expect(store.note.revision).toBe(3)
  expect(original.blocks[1].checked).toBeUndefined()
  store.receive({ ...original, revision: 4, archived: true })
  expect(store.id).toBe('')
})

it('never resolves an unsaved line to another reference, and preserves references on checklist edits', async () => {
  const ref = { kind: 'reference', reference: { name: 'plan', path: '/private/plan', size: 99 } }
  const draft = { ...original, blocks: [ref, original.blocks[1]] }
  store.receive(draft)
  const url = store.referenceURLs.get('/private/plan')
  expect(url).toBe('/api/v1/notes/' + original.id + '/references/0?revision=2')
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: {} }] })
  const floating = mount(FloatingNote, {
    props: { widget: widgets.get('note') },
    global: { plugins: [router], stubs: { WidgetFrame: { template: '<div><slot /></div>' } } },
  })
  expect(floating.getComponent(FileReferenceCard).props()).toMatchObject({ url, name: 'plan', removable: false })
  floating.unmount()
  const other = { kind: 'reference', reference: { name: 'new', path: '/other/new', size: 123 } }
  const disconnect = store.connect({ current: () => ({ ...draft, blocks: [other, ref] }), locked: () => false })
  expect(store.referenceURLs.get('/other/new')).toBeUndefined()
  expect(store.referenceURLs.get('/private/plan')).toBe(url)
  disconnect()
  await store.toggle(1)
  expect(put.mock.calls[0][1].body.blocks).toEqual([ref, { ...original.blocks[1], checked: true }])
  expect(store.referenceURLs.get('/private/plan')).toBe(url.replace('revision=2', 'revision=3'))
  expect(localStorage.getItem(localStorage.key(0))).not.toContain('/private/')
})

it('refreshes a conflict without toggling a different item in the new version', async () => {
  put.mockResolvedValueOnce({ response: { status: 409 } })
  vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: { ...original, revision: 6, blocks: [{ kind: 'text', text: 'Updated' }] } })
  await store.toggle(1)
  expect(put).toHaveBeenCalledOnce()
  expect(store.note.revision).toBe(6)
  expect(store.issue).toBe('changed')
})

it('ignores a late response after switching to another sticky note', async () => {
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const first = store.toggle(1)
  store.show({ ...original, id: 'b'.repeat(32) })
  finish({ data: { revision: 3, updated_at: 2 } })
  await first
  expect(store.note.id).toBe('b'.repeat(32))
  expect(store.note.revision).toBe(2)
  expect(store.locked).toBe(false)
})

it('clears an unavailable note on reload and never resurrects it after logout', async () => {
  const get = vi.spyOn(apiClient, 'GET').mockResolvedValueOnce({ response: { status: 404 } })
  await store.refresh()
  expect(store.id).toBe('')
  store.show(original)
  get.mockResolvedValueOnce({ data: original })
  const refreshing = store.refresh()
  session.user = null
  await refreshing
  expect(store.note).toBeNull()
  expect(store.id).toBe('')
})

it('remembers the layer per account independently of list pinning and the selected note', () => {
  expect(store.above).toBe(false)
  widgets.toggleLayer('note')
  expect(store.above).toBe(true)
  expect(store.note.pinned).toBe(original.pinned)
  expect(put).not.toHaveBeenCalled()
  store.close()
  store.show({ ...original, id: 'c'.repeat(32), pinned: false })
  expect(store.above).toBe(true)
  store.close()
  session.user = { ...owner, id: 3 }
  expect(store.above).toBe(false)
  session.user = owner
  expect(store.above).toBe(true)
  expect(store.id).toBe('')
  widgets.toggleLayer('note')
  session.user = null
  session.user = owner
  expect(store.above).toBe(false)
})
