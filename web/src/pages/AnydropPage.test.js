import { expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import * as client from '@/api/client'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import ServerFilePicker from '@/components/ServerFilePicker.vue'
import AddWidgetButton from '@/components/widgets/AddWidgetButton.vue'
import * as dialog from '@/composables/useAppDialog'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import Any from './AnydropPage.vue'
import { setup, gate } from './pageTestHarness'
it('switch to 2, then 1, latest topic wins', async () => {
  const { s, get } = await setup(Any)
  const slow = gate()
  get
    .mockReturnValueOnce(slow.promise)
    .mockResolvedValueOnce({ data: { messages: [{ id: 10, topic_id: 1, kind: 'text', content: 'one' }] } })
  const first = s.selectTopic(2)
  await s.selectTopic(1)
  slow.resolve({ data: { messages: [{ id: 20, topic_id: 2, kind: 'text', content: 'two' }] } })
  await first
  expect([s.activeTopicId, s.messages[0].topic_id]).toEqual([1, 1])
})

it('adds the current topic to the widget without closing the app or touching drafts', async () => {
  const { w, s } = await setup(Any, { AddWidgetButton: false, MyButton: false })
  const session = useSessionStore()
  session.user = { id: 101, created_at: '2026-01-01' }
  session.authenticated = true
  const portal = usePortalStore()
  portal.openModalApp('/apps/anydrop')
  const widgets = useWidgetStore()
  await s.selectTopic(2)
  s.draftText = 'still here'
  await w.getComponent(AddWidgetButton).trigger('click')
  expect(widgets.get('anydrop')?.target).toBe('2')
  expect(portal.activeModalAppPath).toBe('/apps/anydrop')
  expect(s.draftText).toBe('still here')
  await s.selectTopic(1)
  expect(widgets.get('anydrop')?.target).toBe('2')
  await w.getComponent(AddWidgetButton).trigger('click')
  expect(widgets.get('anydrop')?.target).toBe('1')
  await w.getComponent(AddWidgetButton).trigger('click')
  expect(widgets.items.filter(w => w.kind === 'anydrop').map(w => w.target)).toEqual(['2', '1'])
  widgets.close('anydrop', '1')
  expect(widgets.get('anydrop')?.target).toBe('2')
  widgets.close('anydrop', '2')
})
it('Ctrl+Enter while sending posts only once and preserves new text', async () => {
  const { s, w } = await setup(Any, { MyTextarea: false })
  const slow = gate()
  const post = vi.spyOn(client.apiClient, 'POST').mockReturnValue(slow.promise)
  const input = w.get('textarea')
  await input.setValue('first')
  await input.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await input.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await input.setValue('next')
  slow.resolve({ data: {} })
  await flushPromises()
  expect([post.mock.calls.length, s.draftText]).toEqual([1, 'next'])
})

it('invalidates old results even after returning to the same topic', async () => {
  const { s, get } = await setup(Any)
  const slow = gate(),
    search = gate()
  get.mockReturnValueOnce(slow.promise).mockReturnValueOnce(search.promise)
  const old = s.loadTopicMessages()
  s.drawerDatePreset = 'today'
  const query = s.fetchDateFilteredMessages()
  get
    .mockResolvedValueOnce({ data: { messages: [] } })
    .mockResolvedValueOnce({ data: { messages: [{ id: 9, topic_id: 1, kind: 'text', content: 'new' }] } })
  await s.selectTopic(2)
  await s.selectTopic(1)
  slow.resolve({ data: { messages: [] } })
  search.resolve({ data: { messages: [] } })
  await Promise.all([old, query])
  expect(s.messages[0].id).toBe(9)
  expect(s.drawerRemoteMessages).toBeNull()
})
it('keeps drafts separate while one topic is sending and allows retry after failure', async () => {
  const { s } = await setup(Any)
  const slow = gate()
  const post = vi
    .spyOn(client.apiClient, 'POST')
    .mockResolvedValueOnce({ error: {} })
    .mockReturnValueOnce(slow.promise)
  s.draftText = 'draft 1'
  await s.sendText()
  expect(s.draftText).toBe('draft 1')
  const pending = s.sendText()
  await s.selectTopic(2)
  expect(s.draftText).toBe('')
  s.draftText = 'draft 2'
  slow.resolve({ data: {} })
  await pending
  expect(s.draftText).toBe('draft 2')
  expect(post).toHaveBeenCalledTimes(2)
})
it('date search can jump to records older than latest 300', async () => {
  const { s, get } = await setup(Any)
  const msg = (id) => ({
    id,
    topic_id: 1,
    kind: 'text',
    content: 'm' + id,
    created_at: new Date().toISOString(),
    file_name: '',
    link_title: '',
    link_desc: '',
  })
  const messages = Array.from({ length: 301 }, (_, i) => msg(i + 1))
  get.mockImplementation(async (p, opt) => ({
    data: {
      messages: messages
        .filter((m) => m.id <= (opt.params.query.through_id ?? Infinity))
        .slice(-opt.params.query.limit),
    },
  }))
  await s.loadTopicMessages()
  s.drawerDatePreset = 'today'
  await s.fetchDateFilteredMessages()
  s.searchMode = true
  await flushPromises()
  expect(s.drawerResults.length).toBe(301)
  HTMLElement.prototype.scrollIntoView = vi.fn()
  await s.jumpToMessage(1)
  expect(s.highlightedId).toBe(1)
  expect(s.messages.map((m) => m.id)).toEqual([1])
  expect(s.searchMode).toBe(false)
  await s.loadTopicMessages(true)
  expect(s.messages).toHaveLength(300)
  expect(s.historyEnd).toBeUndefined()
})

it('keeps search open if a historical target was deleted', async () => {
  const { s, get } = await setup(Any)
  s.searchMode = true
  get.mockResolvedValueOnce({ data: { messages: [] } })
  await s.jumpToMessage(42)
  expect(s.searchMode).toBe(true)
  expect(s.highlightedId).toBeNull()
})

it('preserves Enter for newlines and IME composition, then sends committed text with Command+Enter', async () => {
  const { w, s } = await setup(Any, { MyTextarea: false })
  const post = vi.spyOn(client.apiClient, 'POST').mockResolvedValue({ data: {} })
  const input = w.get('textarea.my-textarea')
  expect(input.attributes('rows')).toBe('1')
  expect(input.attributes('aria-keyshortcuts')).toBe('Control+Enter Meta+Enter')
  expect(input.attributes('aria-description')).toBe(input.attributes('title'))
  expect(input.attributes('placeholder')).not.toBe(input.attributes('title'))
  await input.setValue('草稿')
  const enter = (options) => input.element.dispatchEvent(new KeyboardEvent('keydown', {
    key: 'Enter', bubbles: true, cancelable: true, ...options,
  }))
  expect(enter({})).toBe(true)
  await input.trigger('compositionstart')
  input.element.value = '草稿ming'
  await input.trigger('input')
  expect(s.draftText).toBe('草稿')
  expect(enter({ ctrlKey: true, isComposing: true })).toBe(true)
  expect(post).not.toHaveBeenCalled()
  input.element.value = '草稿明'
  await input.trigger('compositionend')
  expect(enter({ metaKey: true })).toBe(false)
  await flushPromises()
  expect(post).toHaveBeenCalledWith('/api/v1/anydrop/messages', { body: { topic_id: 1, content: '草稿明' } })
})

it('leaves text paste alone and forwards pasted attachments with accessible progress', async () => {
  const { w } = await setup(Any, { MyTextarea: false, MyProgress: false })
  const pending = gate()
  const upload = vi.spyOn(client, 'uploadMultipartWithProgress').mockImplementation((url, files, onProgress) => {
    onProgress(37)
    return pending.promise
  })
  const input = w.get('.my-input-group textarea')
  const paste = (files) => {
    const event = new Event('paste', { bubbles: true, cancelable: true })
    Object.defineProperty(event, 'clipboardData', { value: { files } })
    return input.element.dispatchEvent(event)
  }
  expect(paste([])).toBe(true)
  expect(upload).not.toHaveBeenCalled()
  const files = [new File(['test'], 'demo.txt')]
  expect(paste(files)).toBe(false)
  await flushPromises()
  expect(upload).toHaveBeenCalledWith('/api/v1/anydrop/upload?topic_id=1', files, expect.any(Function))
  const progress = w.get('[role="progressbar"]')
  expect(progress.attributes('aria-label')).toBeTruthy()
  expect(progress.attributes('aria-valuenow')).toBe('37')
  pending.resolve({})
  await flushPromises()
  expect(w.find('[role="progressbar"]').exists()).toBe(false)
})

it('sends server references only on confirmation and keeps drafts and topics independent', async () => {
  const { w, s } = await setup(Any, { MyButton: false })
  const pending = gate()
  const post = vi.spyOn(client.apiClient, 'POST').mockReturnValue(pending.promise)
  const upload = vi.spyOn(client, 'uploadMultipartWithProgress')
  const link = w.get(`button[aria-label="${s.t('files.referenceServer')}"]`)
  s.draftText = 'unfinished'
  await link.trigger('click')
  const picker = w.getComponent(ServerFilePicker)
  expect(picker.props('limit')).toBe(64)
  expect(picker.props('confirmLabel')).toBe(s.t('files.sendReferences'))
  expect(picker.props('hint')).toBe(s.t('anydrop.referenceHint'))
  expect(post).not.toHaveBeenCalled()
  const paths = ['/doc.txt', '/img.png']
  const files = paths.map(path => ({ path, size: 30, mode: '-rw-r--r--' }))
  picker.vm.$emit('select', files)
  picker.vm.$emit('select', files)
  await flushPromises()
  expect(post).toHaveBeenCalledExactlyOnceWith('/api/v1/anydrop/references', { body: { topic_id: 1, paths } })
  expect(upload).not.toHaveBeenCalled()
  expect(link.attributes('disabled')).toBeDefined()
  await s.selectTopic(2)
  s.draftText = 'topic two'
  pending.resolve({ data: {} })
  await flushPromises()
  expect([s.activeTopicId, s.draftText]).toEqual([2, 'topic two'])
  await s.selectTopic(1)
  expect(s.draftText).toBe('unfinished')
})

it('dismisses a reference picker on a topic switch and ignores stale confirmation', async () => {
  const { w, s } = await setup(Any, { MyButton: false })
  const post = vi.spyOn(client.apiClient, 'POST')
  await w.get(`button[aria-label="${s.t('files.referenceServer')}"]`).trigger('click')
  expect(w.findComponent(ServerFilePicker).exists()).toBe(true)
  await s.selectTopic(2)
  expect(w.findComponent(ServerFilePicker).exists()).toBe(false)
  await s.sendReferences([{ path: '/sample' }])
  expect(post).not.toHaveBeenCalled()
})

it('marks live files, downloads by message ID and removes only the reference', async () => {
  const { w, s } = await setup(Any, { AnydropAttachment: false, FileReferenceCard: false })
  const message = {
    id: 18, topic_id: 1, kind: 'file', is_reference: true, file_size: 64, file_name: 'report.png',
    file_path: '', content: '', created_at: new Date().toISOString(),
  }
  s.messages = [message]
  await w.vm.$nextTick()
  const card = w.getComponent(FileReferenceCard)
  expect(card.text()).toContain(s.t('files.reference'))
  expect(card.props('url')).toBe('/api/v1/anydrop/messages/18/raw?download=1')
  expect(card.props('path')).toBeUndefined()
  const confirm = vi.spyOn(dialog, 'confirmAction').mockResolvedValue(true)
  const del = vi.spyOn(client.apiClient, 'DELETE').mockResolvedValue({ data: {} })
  await s.deleteSingleMessage(message)
  expect(confirm).toHaveBeenCalledWith(s.t('anydrop.removeReference'))
  expect(del).toHaveBeenCalledWith('/api/v1/anydrop/messages/{id}', {
    params: { path: { id: 18 }, query: { delete_file: false } },
  })
})

it('keeps media previews and downloads for uploads on the full page', async () => {
  const { w, s } = await setup(Any, { AnydropAttachment: false })
  s.messages = ['image', 'video', 'file'].map((kind, i) => ({
    id: i + 1, topic_id: 1, kind, file_size: 64, file_name: kind, created_at: new Date().toISOString(),
  }))
  await w.vm.$nextTick()
  expect(w.get('img[alt="image"]').attributes('src')).toBe('/api/v1/anydrop/messages/1/raw')
  expect(w.get('video').attributes('src')).toBe('/api/v1/anydrop/messages/2/raw')
  expect(w.findAll('a[href*="/raw?download=1"]').map(a => a.attributes('href'))).toEqual(
    [1, 2, 3].map(id => '/api/v1/anydrop/messages/' + id + '/raw?download=1'),
  )
})

it('releases the composer and leaves text untouched when sending references fails', async () => {
  const { s } = await setup(Any)
  const error = vi.spyOn(s.toast, 'error')
  vi.spyOn(client.apiClient, 'POST').mockRejectedValue(new Error('offline'))
  s.draftText = 'draft'
  s.referenceTopic = 1
  await s.sendReferences([{ path: '/doc.txt' }])
  expect(error).toHaveBeenCalledWith(s.t('anydrop.referenceFailed'))
  expect([s.sending, s.draftText]).toEqual([false, 'draft'])
})

it('updates the selection badge through a named checkbox and clears it on cancel', async () => {
  const { w, s } = await setup(Any, { MyCheckbox: false, MyBadge: false })
  s.messages = [{ id: 9, topic_id: 1, kind: 'text', content: 'hello', created_at: new Date().toISOString() }]
  s.toggleSelectMode()
  await w.vm.$nextTick()
  const checkbox = w.get('input.my-checkbox')
  expect(checkbox.attributes('aria-label')).toContain('9')
  await checkbox.setValue(true)
  expect(s.selectedIds.has(9)).toBe(true)
  expect(w.get('[role=status]').text()).toContain('1')
  await checkbox.setValue(false)
  expect(s.selectedIds.size).toBe(0)
  s.toggleSelectAllMessages()
  s.toggleSelectMode()
  expect(s.selectedIds.size).toBe(0)
})

it('preserves default topic protections in the shared menu', async () => {
  const { s } = await setup(Any)
  expect(s.topicMenuItems.map((item) => item.id)).toEqual(['edit', 'archive', 'divider', 'delete'])
  s.activeTopic.is_default = true
  expect(s.topicMenuItems.some((item) => item.id === 'archive')).toBe(false)
  expect(s.topicMenuItems.at(-1)).toMatchObject({ id: 'delete', disabled: true, tone: 'danger' })
})

const topicPair = [{ id: 2, name: 'Project A', message_count: 18 }, { id: 3, name: 'Project B', message_count: 9 }]
const topicResponse = () => ({ data: { topics: topicPair.map(topic => ({ ...topic })) } })
function topicRequests(path, opts) {
  if (path.endsWith('/topics')) return topicResponse()
  const id = opts.params.query.topic_id
  return { data: { messages: [{
    id: opts.params.query.through_id ?? 120, topic_id: id, kind: 'text', content: 'Topic ' + id, created_at: new Date().toISOString(),
  }] } }
}

it('dismisses a real delete dialog on browser back and never redirects confirmation to the new topic', async () => {
  const { s, w, get } = await setup(Any, { MyModal: false, MyButton: false })
  const del = vi.spyOn(client.apiClient, 'DELETE').mockResolvedValue({ data: { ok: true } })
  get.mockImplementation(topicRequests)
  const router = w.vm.$router
  await router.push('/apps/anydrop?topic=3')
  await flushPromises()
  await router.push('/apps/anydrop?topic=2')
  await flushPromises()
  s.openDeleteTopicConfirm()
  await flushPromises()
  const dialog = w.get('[role=dialog]')
  expect(dialog.text()).toContain('Project A')
  const staleConfirm = dialog.get('button[data-variant="danger-solid"]')
  const back = gate()
  get.mockReturnValueOnce(back.promise)
  router.back()
  await flushPromises()
  expect(s.openingRecord).toBe(true)
  expect(w.find('[role=dialog]').exists()).toBe(false)
  back.resolve(topicResponse())
  await flushPromises()
  expect(s.activeTopicId).toBe(3)
  expect(w.find('[role=dialog]').exists()).toBe(false)
  await staleConfirm.trigger('click')
  await s.confirmDeleteTopic()
  expect(del).not.toHaveBeenCalled()
})

it('invalidates a pending delete on a rename and only submits a newly confirmed target once', async () => {
  const { s, w, get } = await setup(Any, { MyModal: false, MyButton: false })
  const deletion = gate()
  const del = vi.spyOn(client.apiClient, 'DELETE').mockReturnValue(deletion.promise)
  get.mockImplementation(topicRequests)
  await w.vm.$router.push('/apps/anydrop?topic=2')
  await flushPromises()
  s.openDeleteTopicConfirm()
  await flushPromises()
  expect(w.get('[role=dialog]').text()).toContain('Project A')
  s.activeTopic.name = 'Renamed project'
  void s.confirmDeleteTopic()
  await flushPromises()
  expect(del).not.toHaveBeenCalled()
  expect(w.find('[role=dialog]').exists()).toBe(false)
  s.openDeleteTopicConfirm()
  await flushPromises()
  const dialog = w.get('[role=dialog]')
  expect(dialog.text()).toContain('Renamed project')
  await dialog.get('button[data-variant="danger-solid"]').trigger('click')
  void s.confirmDeleteTopic()
  expect(del).toHaveBeenCalledExactlyOnceWith('/api/v1/anydrop/topics/{id}', {
    params: { path: { id: 2 }, query: { delete_files: true } },
  })
  deletion.resolve({ data: { ok: true } })
  await flushPromises()
})

it('drops delete confirmation if a topic disappears, even while a fallback topic is shown', async () => {
  const { s, w, get } = await setup(Any, { MyModal: false, MyButton: false })
  const del = vi.spyOn(client.apiClient, 'DELETE')
  get.mockImplementation(topicRequests)
  await w.vm.$router.push('/apps/anydrop?topic=2')
  await flushPromises()
  s.openDeleteTopicConfirm()
  await flushPromises()
  expect(w.get('[role=dialog]').text()).toContain('Project A')
  s.topics = s.topics.filter(topic => topic.id !== 2)
  await s.confirmDeleteTopic()
  expect(del).not.toHaveBeenCalled()
  expect(w.find('[role=dialog]').exists()).toBe(false)
})

it.each(['text', 'reference', 'upload'])('finishes a pending %s send without interrupting notification navigation to another topic', async kind => {
  const { s, w, get } = await setup(Any)
  HTMLElement.prototype.scrollIntoView = vi.fn()
  const post = gate(), topics = gate()
  const send = kind === 'upload'
    ? vi.spyOn(client, 'uploadMultipartWithProgress')
    : vi.spyOn(client.apiClient, 'POST')
  send.mockReturnValueOnce(post.promise)
  get.mockImplementation(topicRequests)
  await w.vm.$router.push('/apps/anydrop?topic=2')
  await flushPromises()
  s.draftText = 'hello'
  let sending
  if (kind === 'reference') {
    s.referenceTopic = 2
    sending = s.sendReferences([{ path: '/sample' }])
  } else if (kind === 'upload') {
    sending = s.uploadAttachments([new File(['hello'], 'sample.txt')])
  } else {
    sending = s.sendText()
  }
  expect(send).toHaveBeenCalledOnce()
  get.mockClear().mockReturnValueOnce(topics.promise)
  await w.vm.$router.push('/apps/anydrop?topic=3&message=17')
  await flushPromises()
  expect(s.openingRecord).toBe(true)
  post.resolve({ data: {} })
  await flushPromises()
  expect(get).toHaveBeenCalledOnce()
  topics.resolve(topicResponse())
  await sending
  await flushPromises()
  expect(get.mock.calls.filter(([url]) => url.endsWith('/topics'))).toHaveLength(2)
  expect(s.drafts.get(2)).toBe(kind === 'text' ? undefined : 'hello')
  expect([s.activeTopicId, s.historyEnd, s.highlightedId]).toEqual([3, 17, 17])
  expect(s.messages.map(m => [m.topic_id, m.id])).toEqual([[3, 17]])
})

it('does not let a concurrent list refresh supersede a pending notification jump', async () => {
  const { w, s, get } = await setup(Any)
  HTMLElement.prototype.scrollIntoView = vi.fn()
  const lookup = gate()
  get.mockImplementation(topicRequests).mockReturnValueOnce(lookup.promise)
  await w.vm.$router.push('/apps/anydrop?topic=3&message=17')
  await flushPromises()
  expect(s.openingRecord).toBe(true)
  await Promise.all([s.loadTopics(), s.loadTopicMessages(false)])
  lookup.resolve(topicResponse())
  await flushPromises()
  expect([s.activeTopicId, s.historyEnd, s.highlightedId]).toEqual([3, 17, 17])
  expect(s.messages.map(m => m.id)).toEqual([17])
})

it('opens an exact message from a link, reports the visible topic and locates older records', async () => {
  const { w, s, get } = await setup(Any)
  HTMLElement.prototype.scrollIntoView = vi.fn()
  const active = vi.spyOn(s.telemetry, 'setActiveAnydropTopic')
  const msg = (id) => ({ id, topic_id: 2, kind: 'text', content: 'hello', created_at: new Date().toISOString() })
  get.mockImplementation(async (path, opt) => path.endsWith('/topics')
    ? { data: { topics: [{ id: 2, name: 'Old', archived: true }] } }
    : { data: { messages: [msg(opt.params.query.through_id ?? 1000)] } })
  await w.vm.$router.push('/apps/anydrop?topic=2&message=7')
  await flushPromises()
  expect([s.activeTopicId, s.showArchived, s.historyEnd, s.highlightedId]).toEqual([2, true, 7, 7])
  expect(active).not.toHaveBeenCalledWith(2)
  await w.vm.$router.push('/apps/anydrop?topic=2&message=1000')
  await flushPromises()
  expect([s.historyEnd, s.highlightedId]).toEqual([undefined, 1000])
  expect(active).toHaveBeenLastCalledWith(2)
  s.searchMode = true
  await flushPromises()
  expect(active).toHaveBeenLastCalledWith(0)
  s.searchMode = false
  await flushPromises()
  expect(active).toHaveBeenLastCalledWith(2)
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(active).toHaveBeenLastCalledWith(0)
  hidden.mockReturnValue(false)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(active).toHaveBeenLastCalledWith(2)
  w.unmount()
  expect(active).toHaveBeenLastCalledWith(0)
})

it('warns when a message or topic is gone and never highlights a different record', async () => {
  const { w, s, get } = await setup(Any)
  const info = vi.spyOn(s.toast, 'info')
  get.mockImplementation(async (path) => path.endsWith('/topics')
    ? { data: { topics: [{ id: 2, name: 'Second' }] } }
    : { data: { messages: [] } })
  await w.vm.$router.push('/apps/anydrop?topic=2&message=17')
  await flushPromises()
  expect(info).toHaveBeenCalledWith(s.t('anydrop.messageMissing'))
  expect(s.highlightedId).toBeNull()
  await w.vm.$router.push('/apps/anydrop?topic=4&message=17')
  await flushPromises()
  expect(info).toHaveBeenCalledWith(s.t('anydrop.topicMissing'))
  expect(s.activeTopicId).toBe(2)
})
