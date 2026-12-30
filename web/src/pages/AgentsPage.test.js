import { expect, it, vi } from 'vitest'
import { config, flushPromises } from '@vue/test-utils'
import { useAgentTask } from '@/stores/agentTask'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import { t } from '@/i18n'
import { apiClient } from '@/api/client'
import Agents from './AgentsPage.vue'
import { setup, gate } from './pageTestHarness'
it('binds the summary toggle to the displayed task, including detail refreshes', async () => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (_, o) => ({ data: {
    task: { id: o.params.path.id, project_id: 1, status: 'open', title: 'test' },
  } }))
  await s.openTaskDetail(1)
  s.prSidebarCollapsed = true
  await s.openTaskDetail(2)
  expect(s.prSidebarCollapsed).toBe(false)
  await s.openTaskDetail(1)
  expect(s.prSidebarCollapsed).toBe(true)
  s.prSidebarCollapsed = false
  await s.openTaskDetail(1)
  expect(s.prSidebarCollapsed).toBe(false)
})
it('late task detail does not reopen after leaving', async () => {
  const { s, get } = await setup(Agents)
  const slow = gate()
  get.mockReturnValueOnce(slow.promise)
  const p = s.openTaskDetail(10)
  s.selectScope('project', 20)
  slow.resolve({ data: { task: { id: 10, project_id: 1, status: 'open', title: 'test' } } })
  await p
  expect(s.activeTaskDetail?.task.id).toBeUndefined()
})
it('leaving task A while comment is pending keeps draft B', async () => {
  const { s, get } = await setup(Agents)
  const slow = gate()
  const task = (id) => ({ data: { task: { id, project_id: 1, status: 'open', title: 'test' } } })
  get.mockImplementation(async (p, o) => (p.endsWith('{id}') ? task(o.params.path.id) : { data: null }))
  await s.openTaskDetail(1)
  vi.spyOn(apiClient, 'POST').mockReturnValue(slow.promise)
  s.commentText = 'comment for A'
  const submit = s.submitComment()
  s.closeTaskDetail()
  await s.openTaskDetail(2)
  s.commentText = 'draft B'
  slow.resolve({ data: {} })
  await submit
  expect(s.commentText).toBe('draft B')
})
it('agent submit event is single-flight even while the send button is disabled', async () => {
  const { s, get, w } = await setup(Agents)
  get.mockImplementation(async (p) =>
    p.endsWith('{id}')
      ? { data: { task: { id: 1, project_id: 1, status: 'open', title: 'test' } } }
      : { data: null },
  )
  await s.openTaskDetail(1)
  s.commentText = 'note'
  await flushPromises()
  const slow = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValue(slow.promise)
  const editor = w.findComponent({ name: 'AgentMentionEditor' })
  expect(editor.exists()).toBe(true)
  await editor.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await flushPromises()
  await editor.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  const count = post.mock.calls.length
  slow.resolve({ data: {} })
  await flushPromises()
  expect(count).toBe(1)
})

it('keeps new text and attachments on the same task and lets a failed comment retry', async () => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (p) =>
    p.endsWith('{id}')
      ? { data: { task: { id: 8, project_id: 1, status: 'open', title: 'test' } } }
      : { data: null },
  )
  await s.openTaskDetail(8)
  const slow = gate()
  const post = vi
    .spyOn(apiClient, 'POST')
    .mockResolvedValueOnce({ error: {} })
    .mockReturnValueOnce(slow.promise)
  s.commentText = 'first'
  await s.submitComment()
  expect(s.commentText).toBe('first')
  const retry = s.submitComment()
  s.commentText = 'second'
  s.commentAttachments = [{ id: 3 }]
  slow.resolve({ data: {} })
  await retry
  expect(s.commentText).toBe('second')
  expect(s.commentAttachments.map((a) => a.id)).toEqual([3])
  s.activeTaskDetail.task.status = 'running'
  s.commentText = '@{agent:codex} test'
  await s.submitComment()
  expect(post).toHaveBeenCalledTimes(2)
})
it('does not reopen a closed task when its comment completes', async () => {
  const { s, get } = await setup(Agents)
  get.mockResolvedValueOnce({ data: { task: { id: 8, project_id: 1, status: 'open', title: 'test' } } })
  await s.openTaskDetail(8)
  const slow = gate()
  vi.spyOn(apiClient, 'POST').mockReturnValueOnce(slow.promise)
  s.commentText = 'first'
  const pending = s.submitComment()
  s.closeTaskDetail()
  slow.resolve({ data: {} })
  await pending
  expect(s.activeTaskDetail).toBeNull()
})

it('loads the requested task on each in-page navigation and ignores stale task responses', async () => {
  const { w, s, get } = await setup(Agents)
  const slow = gate()
  const detail = (id) => ({ data: { task: { id, project_id: 1, status: 'open', title: 'Task ' + id } } })
  get.mockReturnValueOnce(slow.promise).mockResolvedValueOnce(detail(10))
  await w.vm.$router.push('/apps/agents?task=9')
  await flushPromises()
  await w.vm.$router.push('/apps/agents?task=10')
  await flushPromises()
  slow.resolve(detail(9))
  await flushPromises()
  expect(s.activeTaskDetail.task.id).toBe(10)
  expect(s.workspace.activeTaskId).toBe(10)
})

it.each(['modal', 'page', 'mobile'])('returns only the delegated task to its file source in %s mode', async (mode) => {
  const portal = usePortalStore()
  portal.isMobile = mode === 'mobile'
  if (mode === 'modal') portal.openModalApp('/apps/agents')
  const previous = config.global.provide
  config.global.provide = { ...previous, inAppModal: mode === 'modal' }
  const { w, s, get } = await setup(Agents, { MyButton: false }).finally(() => { config.global.provide = previous })
  const dir = '/home/original dir'
  useAgentTask().taskOrigin = { taskId: 9, dir }
  get.mockImplementation(async (_, opt) => ({ data: {
    task: { id: opt.params.path.id, project_id: 1, work_dir: '/project', status: 'open', title: 'Task' },
  } }))
  const button = () => w.findAll('button').find(b => b.text().includes(s.t('agents.returnSourceDir')))
  await s.openTaskDetail(10)
  expect(button()).toBeUndefined()
  await s.openTaskDetail(9)
  await button().trigger('click')
  await flushPromises()
  expect(portal.filesLaunchTarget).toMatchObject({
    dir, returnTo: { path: '/apps/agents', inModal: mode === 'modal' },
  })
  if (mode === 'mobile') {
    expect(w.vm.$route.path).toBe('/apps/files')
    expect(w.vm.$route.query).toEqual({ path: dir })
  } else {
    expect(portal.activeModalAppPath).toBe('/apps/files')
  }
  expect(JSON.stringify(sessionStorage)).not.toContain(dir)
})

it('adds a single approvals widget from the overview even when nothing is pending', async () => {
  useSessionStore().user = { id: 1, created_at: 'test' }
  const widgets = useWidgetStore()
  const { w } = await setup(Agents, { AddWidgetButton: false, MyButton: false })
  const button = action => w.get('button[aria-label="' + t(action) + ' · ' + t('widget.approvalsTitle') + '"]')
  await button('widget.add').trigger('click')
  expect(widgets.get('approvals')).toMatchObject({ target: '', above: false, collapsed: false })
  widgets.fold('approvals')
  await button('widget.show').trigger('click')
  expect(widgets.get('approvals').collapsed).toBe(false)
  expect(widgets.items).toHaveLength(1)
  widgets.close('approvals')
})
