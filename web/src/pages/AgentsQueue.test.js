import { flushPromises } from '@vue/test-utils'
import { afterEach, expect, it, vi } from 'vitest'
import { currentLocale, t } from '@/i18n'
import { apiClient } from '@/api/client'
import { gate, setup } from './pageTestHarness'
import Agents from './AgentsPage.vue'

const initialLocale = currentLocale.value
afterEach(() => { currentLocale.value = initialLocale })

const queue = { position: 1, entry_id: 55, previous_task_id: 7, previous_seq_no: 3, previous_project: 'Sky' }
const queued = { id: 8, project_id: 1, seq_no: 4, status: 'queued', title: 'Second task', body: '', queue }
const done = { id: 7, project_id: 1, seq_no: 3, status: 'in_review', title: 'First task', body: '' }
const detail = (task) => ({
  data: {
    task,
    entries: task.queue ? [{ id: task.queue.entry_id, kind: 'agent_reply', run_status: 'queued', author: 'codex' }] : [],
  },
})

async function mountQueue(info = queue) {
  const view = await setup(Agents, { MyButton: false })
  const { s, get } = view
  get.mockResolvedValueOnce(detail({ ...queued, queue: info }))
  await s.openTaskDetail(8)
  await flushPromises()
  return view
}

it.each(['zh-CN', 'zh-TW', 'en-US'])('shows queue order and links to the predecessor in %s', async (lang) => {
  currentLocale.value = lang
  const { w, s, get } = await mountQueue()
  expect(w.text()).toContain(t('agents.queuePosition', { position: 1 }))
  expect(w.text()).toContain(t('agents.queueCancel'))
  expect(w.text()).not.toContain(t('agents.queueResume'))
  expect(w.text()).not.toContain(t('agents.viewLog'))
  expect(w.text()).not.toContain(t('agents.stopRun'))
  s.commentText = '@{agent:codex} duplicate'
  expect(s.canSubmitComment).toBe(false)
  s.commentText = 'separate note'
  expect(s.canSubmitComment).toBe(true)
  get.mockResolvedValueOnce(detail(done))
  await w.findAll('button').find((b) => b.text().includes('Sky #3')).trigger('click')
  await flushPromises()
  expect(s.activeTaskDetail.task.id).toBe(7)
})

it('includes queued tasks in the overview and lets users filter them out of the active group', async () => {
  const { s } = await setup(Agents)
  s.tasks = [done, queued]
  expect(s.activeWorkTasks.map((task) => task.id)).toEqual([7, 8])
  expect(s.statusFilterTabs.find((tab) => tab.value === 'queued').count).toBe(1)
  s.setStatusFilter('queued')
  expect(s.filteredTasks.map((task) => task.id)).toEqual([8])
})

it('rejects repeat clicks and refreshes a stale cancellation without stopping a running agent', async () => {
  const { s, get } = await mountQueue()
  const pending = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(pending.promise)
  const error = vi.spyOn(s.toast, 'error')
  get.mockImplementation(async (path) => path.endsWith('/{id}') ? detail({ ...done, id: 8 }) : { data: null })
  const request = s.changeQueue('cancel')
  await s.changeQueue('cancel')
  expect(post).toHaveBeenCalledTimes(1)
  expect(post).toHaveBeenCalledWith('/api/v1/agents/tasks/{id}/queue', {
    params: { path: { id: 8 } }, body: { action: 'cancel', entry_id: 55 },
  })
  pending.resolve({ error: {}, response: { status: 409 } })
  await request
  expect(error).toHaveBeenCalledWith(t('agents.queueChanged'))
  expect(s.activeQueue).toBeUndefined()
  expect(s.queueChanging).toBe(false)
})

it('allows confirmation only at the paused head and keeps the current page on a late response', async () => {
  const { w, s, get } = await mountQueue({ ...queue, pause_reason: 'restart', position: 2 })
  expect(w.text()).toContain(t('agents.queueRestart'))
  expect(w.text()).not.toContain(t('agents.queueResume'))
  get.mockResolvedValueOnce(detail({ ...queued, queue: { position: 1, entry_id: 55, pause_reason: 'restart' } }))
  await s.openTaskDetail(8)
  const pending = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(pending.promise)
  await w.findAll('button').find((b) => b.text() === t('agents.queueResume')).trigger('click')
  expect(post).toHaveBeenCalledWith('/api/v1/agents/tasks/{id}/queue', {
    params: { path: { id: 8 } }, body: { action: 'resume', entry_id: 55 },
  })
  get.mockResolvedValueOnce(detail(done))
  await s.openTaskDetail(7)
  pending.resolve({ data: { ok: true } })
  await flushPromises()
  expect(s.activeTaskDetail.task.id).toBe(7)
})

it('reconciles a queue held after restart without reloading the page or losing the draft', async () => {
  const { w, s, get } = await mountQueue()
  s.commentText = 'unsent note'
  get.mockImplementation(async (path) => path.endsWith('/{id}')
    ? detail({ ...queued, queue: { position: 1, entry_id: 55, pause_reason: 'restart' } })
    : { data: null })
  s.telemetry.sseConnected = true
  await flushPromises()
  expect(w.text()).toContain(t('agents.queueRestart'))
  expect(w.text()).toContain(t('agents.queueResume'))
  expect(s.commentText).toBe('unsent note')
})
