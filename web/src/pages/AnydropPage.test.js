import { expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { apiClient } from '@/api/client'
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
  const { s, w } = await setup(Any)
  const slow = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValue(slow.promise)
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
    .spyOn(apiClient, 'POST')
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
