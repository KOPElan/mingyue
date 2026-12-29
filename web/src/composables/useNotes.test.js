import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, ref } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { useNotes } from './useNotes'

let wrapper
let notes
let put
beforeEach(async () => {
  setActivePinia(createPinia())
  sessionStorage.clear()
  vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: { notes: [] } })
  put = vi.spyOn(apiClient, 'PUT').mockImplementation(async (_, { body, params }) => ({
    data: { ...body, id: params.path.id, revision: body.revision + 1, updated_at: Date.now() },
  }))
  wrapper = mount(defineComponent({
    setup() {
      notes = useNotes(ref(false))
      return () => null
    },
  }))
  await flushPromises()
  await notes.create()
})
afterEach(() => {
  wrapper.unmount()
  vi.restoreAllMocks()
})

it('does not persist empty drafts and flushes pending changes when switching', async () => {
  await notes.create()
  expect(put).not.toHaveBeenCalled()
  notes.edit({ title: 'MoonBean' })
  const id = notes.current.value.id
  await notes.create()
  expect(put).toHaveBeenCalledOnce()
  expect(notes.list.value[0].title).toBe('MoonBean')
  expect(notes.current.value.id).not.toBe(id)
})

it('serializes edits made during a save using the last acknowledged revision', async () => {
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  notes.edit({ title: 'A' })
  const saved = notes.flush()
  notes.edit({ title: 'B' })
  expect(notes.flush()).toBe(saved)
  const id = notes.current.value.id
  finish({ data: { id, revision: 1, title: 'A', archived: false } })
  await saved
  expect(put.mock.calls[1][1].body).toMatchObject({ title: 'B', revision: 1 })
  expect(notes.current.value).toMatchObject({ title: 'B', revision: 2 })
  expect(notes.list.value).toHaveLength(1)
  expect(notes.dirty.value).toBe(false)
})

it('keeps the draft on failure, retries, then clears the tab recovery copy', async () => {
  put.mockRejectedValueOnce(new Error('offline'))
  notes.edit({ title: '未保存' })
  await notes.open()
  expect(notes.current.value.title).toBe('未保存')
  expect(notes.issue.value).toBe('saveFailed')
  expect(sessionStorage.length).toBe(1)
  await notes.flush()
  expect(sessionStorage.length).toBe(0)
  expect(notes.current.value.revision).toBe(1)
})

it('does not overwrite another device or navigate away on a revision conflict', async () => {
  put.mockResolvedValueOnce({ response: { status: 409 } })
  notes.edit({ title: '本机' })
  await notes.changeTab(true)
  expect(notes.issue.value).toBe('conflict')
  expect(notes.archived.value).toBe(false)
  expect(notes.current.value.title).toBe('本机')
  await notes.create()
  expect(put).toHaveBeenCalledOnce()
  expect(notes.current.value.title).toBe('本机')
})

it('waits for a closing app window before loading the same notebook in full screen', async () => {
  let finish
  put.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
  const draft = { ...notes.current.value, title: '切换窗口' }
  notes.edit({ title: draft.title })
  wrapper.unmount()
  expect(sessionStorage.length).toBe(1)
  vi.mocked(apiClient.GET).mockResolvedValueOnce({ data: { notes: [draft] } })
    .mockResolvedValueOnce({ data: { ...draft, revision: 1 } })
  wrapper = mount(defineComponent({
    setup() {
      notes = useNotes(ref(false))
      return () => null
    },
  }))
  await flushPromises()
  expect(notes.busy.value).toBe(true)
  expect(put).toHaveBeenCalledOnce()
  finish({ data: { ...draft, revision: 1 } })
  await flushPromises()
  expect(notes.current.value).toMatchObject({ title: draft.title, revision: 1 })
  expect(notes.dirty.value).toBe(false)
  expect(put).toHaveBeenCalledOnce()
  expect(sessionStorage.length).toBe(0)
})

it.each([[401, 'sessionExpired'], [403, 'denied'], [503, 'serverError']])('keeps the save notice stable through a retry after HTTP %s', async (status, issue) => {
  put.mockResolvedValueOnce({ response: { status } })
  notes.edit({ title: 'A' })
  await notes.flush()
  expect(notes.issue.value).toBe(issue)
  notes.edit({ title: 'B' })
  const retry = notes.flush()
  expect(notes.issue.value).toBe(issue)
  expect(await retry).toBe(true)
  expect(notes.issue.value).toBeNull()
  expect(notes.current.value.title).toBe('B')
})
