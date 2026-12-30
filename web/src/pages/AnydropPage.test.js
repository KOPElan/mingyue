import { expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import * as client from '@/api/client'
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
