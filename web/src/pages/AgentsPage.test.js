import { expect, it, vi } from 'vitest'
import { config, flushPromises } from '@vue/test-utils'
import * as dialog from '@/composables/useAppDialog'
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

function agentData(path, options) {
  if (path.endsWith('/status')) return { data: { enabled: true } }
  if (path.endsWith('/projects')) return { data: { projects: [
    { id: 1, name: 'Current' }, { id: 7, name: 'Archive', archived: true },
  ] } }
  if (path.endsWith('/tasks')) {
    const id = options.params.query.project_id
    return { data: { tasks: id ? [{ id: id * 10, project_id: id, status: 'closed', title: 'Done' }] : [] } }
  }
  if (path.endsWith('/tasks/{id}')) {
    const id = options.params.path.id
    return { data: { task: { id, project_id: 1, status: 'open', title: 'Task ' + id } } }
  }
  throw new Error('Unexpected request ' + path)
}

it('keeps the task body editor across repeated links and independent project and task selections', async () => {
  const { w, s, get } = await setup(Agents)
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(9)
  s.startEditTaskBody()
  const edit = s.editTaskForm
  Object.assign(edit, {
    title: 'new title', body: 'private draft', approval_mode: 'unattended',
    attachments: [{ id: 51 }], references: [{ path: '/tmp/new', name: 'new', size: 8 }],
  })
  const visit = async query => {
    await w.vm.$router.push('/apps/agents?' + query)
    await flushPromises()
  }
  await visit('task=9')
  expect(s.editTaskForm).toBe(edit)
  expect(w.findAllComponents({ name: 'AgentMentionEditor' })[0].props('modelValue')).toBe('private draft')
  await visit('project=1')
  expect(s.editTaskForm).toBeNull()
  await visit('task=10')
  expect(s.editTaskForm).toBeNull()
  s.startEditTaskBody()
  s.editTaskForm.title = 'task 10'
  await visit('task=9')
  expect(s.editTaskForm).toBe(edit)
  expect(JSON.stringify(sessionStorage)).not.toContain('private draft')
  const slow = gate()
  const put = vi.spyOn(apiClient, 'PUT').mockResolvedValueOnce({ error: {} }).mockReturnValueOnce(slow.promise)
  await s.saveTaskBodyEdit()
  expect(s.editTaskForm).toBe(edit)
  const pending = s.saveTaskBodyEdit()
  expect(put.mock.calls[1][1].body).toEqual({
    title: 'new title', body: 'private draft', approval_mode: 'unattended',
    attachment_ids: [51], server_paths: ['/tmp/new'],
  })
  await visit('task=10')
  slow.resolve({ data: {} })
  await pending
  expect(s.activeTaskDetail.task.id).toBe(10)
  expect(s.editTaskForm.title).toBe('task 10')
  await visit('task=9')
  expect(s.editTaskForm).toBeNull()
})

it('evicts denied drafts and does not resurrect old account data from a delayed response', async () => {
  const session = useSessionStore()
  session.user = { id: 2, created_at: 'a' }
  const { w, s, get } = await setup(Agents)
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(9)
  s.startEditTaskBody()
  s.editTaskForm.body = 'private draft'
  s.commentText = 'private comment'
  get.mockImplementation(async (path, options) => path.endsWith('/tasks/{id}')
    ? { error: {}, response: { status: 403 } } : agentData(path, options))
  await w.vm.$router.push('/apps/agents?task=9')
  await flushPromises()
  expect(s.activeTaskDetail).toBeNull()
  expect(s.workspace.getDraft(9)).toBeNull()
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(9)
  expect(s.editTaskForm).toBeNull()
  const slow = gate()
  vi.spyOn(apiClient, 'POST').mockReturnValueOnce(slow.promise)
  s.commentText = 'identical'
  s.commentAttachments = [{ id: 17 }]
  const send = s.submitComment()
  s.startEditTaskBody()
  session.user = { id: 2, created_at: 'b' }
  expect(s.activeTaskDetail).toBeNull()
  await s.openTaskDetail(9)
  expect(s.editTaskForm).toBeNull()
  expect(s.commentText).toBe('')
  s.commentText = 'identical'
  s.commentAttachments = [{ id: 17 }]
  slow.resolve({ data: {} })
  await send
  expect(s.commentText).toBe('identical')
  expect(s.commentAttachments).toEqual([{ id: 17 }])
})

it('retains drafts on transient errors but drops them when module access is revoked', async () => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(1)
  s.startEditTaskBody()
  s.editTaskForm.body = 'private draft'
  await s.openTaskDetail(2)
  s.commentText = 'private comment'
  get.mockResolvedValueOnce({ error: { status: 503 } })
  await s.loadStatus()
  expect(s.workspace.getDraft(1).edit.body).toBe('private draft')
  expect(s.commentText).toBe('private comment')
  get.mockResolvedValueOnce({ error: { status: 403 } })
  await s.loadStatus()
  expect(s.activeTaskDetail).toBeNull()
  expect(s.featureEnabled).toBe(false)
  expect(s.workspace.drafts.size).toBe(0)
})

it.each([false, true])('consumes only posted uploads and references on success, switched=%s', async switched => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(9)
  const slow = gate()
  const post = vi.spyOn(apiClient, 'POST').mockResolvedValueOnce({ error: {} })
    .mockReturnValueOnce(slow.promise).mockResolvedValue({ data: {} })
  const file = { path: '/old', name: 'old', size: 1 }
  const next = { path: '/next', name: 'next', size: 2 }
  s.commentText = 'first'
  s.commentAttachments = [{ id: 17 }]
  s.commentReferences = [file]
  await s.submitComment()
  expect(s.commentAttachments).toEqual([{ id: 17 }])
  expect(s.commentReferences).toEqual([file])
  const pending = s.submitComment()
  s.commentText = 'next'
  s.commentAttachments.push({ id: 18 })
  s.commentReferences.push(next)
  if (switched) {
    await s.openTaskDetail(10)
    s.commentText = 'task 10'
  }
  slow.resolve({ data: {} })
  await pending
  expect(s.workspace.getDraft(9)).toMatchObject({
    text: 'next', attachments: [{ id: 18 }], references: [next],
  })
  if (switched) {
    expect(s.commentText).toBe('task 10')
    await s.openTaskDetail(9)
  }
  await s.submitComment()
  expect(post.mock.calls[2][1].body).toMatchObject({ content: 'next', attachment_ids: [18], server_paths: ['/next'] })
})

it('keeps files uploading during a send and an explicitly re-selected path after reopening', async () => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (...args) => agentData(...args))
  await s.openTaskDetail(9)
  const sending = gate()
  const uploading = gate()
  const fetch = vi.spyOn(globalThis, 'fetch').mockReturnValueOnce(uploading.promise)
  vi.spyOn(apiClient, 'POST').mockReturnValueOnce(sending.promise)
  const file = { path: '/same', name: 'same', size: 1 }
  s.commentAttachments = [{ id: 19 }]
  s.commentReferences = [file]
  s.commentText = 'sent text'
  const send = s.submitComment()
  s.commentReferences = [{ ...file }]
  const upload = s.uploadDraftFiles([new File(['a'], 'later.txt')], s.draft)
  expect(fetch).toHaveBeenCalledTimes(1)
  await s.openTaskDetail(10)
  expect(s.draft.uploads).toBe(0)
  await s.openTaskDetail(9)
  expect(s.canSubmitComment).toBe(false)
  sending.resolve({ data: {} })
  await send
  expect(s.canSubmitComment).toBe(false)
  uploading.resolve({ ok: true, json: () => ({ id: 20 }) })
  await upload
  expect(s.commentText).toBe('')
  expect(s.commentReferences).toEqual([file])
  expect(s.commentAttachments).toEqual([{ id: 20 }])
  expect(s.canSubmitComment).toBe(true)
})

it('loads the requested task on each in-page navigation and ignores stale task responses', async () => {
  const { w, s, get } = await setup(Agents)
  const slow = gate()
  const detail = (id) => ({ data: { task: { id, project_id: 1, status: 'open', title: 'Task ' + id } } })
  get.mockImplementation(async (path, options) =>
    options?.params?.path?.id === 9 ? slow.promise : agentData(path, options))
  await w.vm.$router.push('/apps/agents?task=9')
  await flushPromises()
  await w.vm.$router.push('/apps/agents?task=10')
  await flushPromises()
  slow.resolve(detail(9))
  await flushPromises()
  expect(s.activeTaskDetail.task.id).toBe(10)
  expect(s.workspace.activeTaskId).toBe(10)
})

it('opens an archived project over a saved task and tracks the latest modal selection', async () => {
  const previous = config.global.provide
  config.global.provide = { ...previous, inAppModal: true }
  const { s, get } = await setup(Agents).finally(() => { config.global.provide = previous })
  const portal = usePortalStore()
  get.mockImplementation(async (path, options) => agentData(path, options))
  await s.openTaskDetail(10)
  s.commentText = 'draft'
  s.searchQuery = 'old filter'
  s.setStatusFilter('running')
  portal.openModalApp('/apps/agents', { project: '7' })
  await flushPromises()
  expect(s.activeTaskDetail).toBeNull()
  expect(s.workspace.activeTaskId).toBe(0)
  expect(s.workspace.getDraft(10)?.text).toBe('draft')
  expect(s.currentProject).toMatchObject({ id: 7, archived: true })
  expect(s.showArchivedProjects).toBe(true)
  expect(s.filteredTasks.map(task => task.id)).toEqual([70])
  expect(portal.modalAppQuery).toEqual({ project: '7' })
  s.selectScope('project', 1)
  await flushPromises()
  expect(portal.modalAppQuery).toEqual({ project: '1' })
  await s.openTaskDetail(10)
  expect(portal.modalAppQuery).toEqual({ task: '10' })
  s.closeTaskDetail()
  expect(portal.modalAppQuery).toEqual({ project: '1' })
  portal.openModalApp('/apps/agents', { project: '7' })
  await flushPromises()
  expect(s.currentProject.id).toBe(7)
  expect(portal.modalAppQuery).toEqual({ project: '7' })
})

it.each(['status', 'projects', 'tasks'])('ignores a slow project %s reply after a newer selection', async endpoint => {
  const { w, s, get } = await setup(Agents)
  const slow = gate()
  let blocked = false
  get.mockImplementation(async (path, options) => {
    if (!blocked && path.endsWith('/' + endpoint)) {
      blocked = true
      return slow.promise
    }
    return agentData(path, options)
  })
  await w.vm.$router.push('/apps/agents?project=7')
  await flushPromises()
  expect(blocked).toBe(true)
  await w.vm.$router.push('/apps/agents?project=1')
  await flushPromises()
  slow.resolve({ data: { enabled: false, projects: [], tasks: [] } })
  await flushPromises()
  expect(s.featureEnabled).toBe(true)
  expect(s.currentProject?.id).toBe(1)
  expect(s.tasks.map(task => task.id)).toEqual([10])
  expect(s.openingRecord).toBe(false)
})

it('does not restore an old task after a project switch or a denied request', async () => {
  const { w, s, get } = await setup(Agents)
  const slow = gate()
  get.mockImplementation(async (path, options) => {
    if (path.endsWith('/tasks/{id}')) return slow.promise
    if (options?.params?.query?.project_id === 1) return { error: { status: 403 } }
    return agentData(path, options)
  })
  await w.vm.$router.push('/apps/agents?task=19')
  await flushPromises()
  expect(get).toHaveBeenCalledWith('/api/v1/agents/tasks/{id}', { params: { path: { id: 19 } } })
  await w.vm.$router.push('/apps/agents?project=7')
  await flushPromises()
  slow.resolve({ data: { task: { id: 19, status: 'open', project_id: 1 } } })
  await flushPromises()
  expect(s.currentProject?.id).toBe(7)
  expect(s.activeTaskDetail).toBeNull()
  await w.vm.$router.push('/apps/agents?project=1')
  await flushPromises()
  expect(s.currentProject).toBeNull()
  expect(s.tasks).toEqual([])
  expect(s.workspace.activeTaskId).toBe(0)
})

it('checks the module before loading a project and follows the pending link on unlock', async () => {
  const { w, s, get } = await setup(Agents)
  get.mockClear().mockResolvedValueOnce({ data: { enabled: false } })
    .mockImplementation(async (path, options) => agentData(path, options))
  await w.vm.$router.push('/apps/agents?project=7')
  await flushPromises()
  expect(s.featureEnabled).toBe(false)
  expect(get.mock.calls.map(([path]) => path)).toEqual(['/api/v1/agents/status'])
  await s.loadAll()
  expect(s.currentProject?.id).toBe(7)
})

it('clears the previous record on missing, forbidden and ambiguous links', async () => {
  const { w, s, get } = await setup(Agents)
  let denied = false
  get.mockImplementation(async (path, options) =>
    denied && path.endsWith('/projects') ? { error: { status: 403 } } : agentData(path, options))
  const error = vi.spyOn(s.toast, 'error')
  for (const query of ['project=99', 'project=1&task=3', 'project=1']) {
    await s.openTaskDetail(10)
    denied = query === 'project=1'
    await w.vm.$router.push('/apps/agents?' + query)
    await flushPromises()
    expect(s.activeTaskDetail).toBeNull()
    expect(s.workspace.activeTaskId).toBe(0)
    expect(s.currentProject).toBeNull()
    expect(s.activeView).toBe('overview')
  }
  expect(error).toHaveBeenCalledWith(t('agents.loadProjectFailed'))
  expect(error).toHaveBeenCalledTimes(3)
  expect(get.mock.calls.filter(([path]) => path.endsWith('/tasks/{id}'))).toHaveLength(3)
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

it('adds each displayed task to the desktop once without closing its detail', async () => {
  useSessionStore().user = { id: 1, created_at: 'test' }
  const widgets = useWidgetStore()
  const { w, s, get } = await setup(Agents, { AddWidgetButton: false, MyButton: false })
  get.mockImplementation(async (...args) => agentData(...args))
  for (const id of [10, 11]) {
    await s.openTaskDetail(id)
    const hint = t('widget.add') + ' · ' + t('widget.agentTaskTitle')
    await w.get('button[aria-label="' + hint + '"]').trigger('click')
    expect(widgets.get('agent_task', String(id))).toMatchObject({ target: String(id), above: false, collapsed: false })
    expect(s.activeTaskDetail.task.id).toBe(id)
  }
  const show = t('widget.show') + ' · ' + t('widget.agentTaskTitle')
  await w.get('button[aria-label="' + show + '"]').trigger('click')
  expect(widgets.items).toHaveLength(2)
  widgets.close('agent_task', '10')
  widgets.close('agent_task', '11')
})

it('keeps a link-only draft with its task and sends paths separately from uploads', async () => {
  const { s, get } = await setup(Agents)
  get.mockImplementation(async (path, opts) => path.endsWith('{id}')
    ? { data: { task: { id: opts.params.path.id, project_id: 1, status: 'open', title: 'test' } } }
    : { data: null })
  const file = { path: '/docs/a.txt', name: 'a.txt', size: 3 }
  await s.openTaskDetail(1)
  s.commentReferences = [file]
  await s.openTaskDetail(2)
  expect(s.commentReferences).toEqual([])
  await s.openTaskDetail(1)
  expect(s.commentReferences).toEqual([file])
  const slow = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(slow.promise).mockResolvedValue({ data: {} })
  const pending = s.submitComment()
  expect(post.mock.calls[0][1].body).toMatchObject({ content: '', attachment_ids: [], server_paths: [file.path] })
  s.commentReferences = [{ ...file, path: '/next/a.txt' }]
  slow.resolve({ data: {} })
  await pending
  expect(s.commentReferences[0].path).toBe('/next/a.txt')
  await s.submitComment()
  expect(s.commentReferences).toEqual([])
})

it('removes a posted reference only after confirmation and leaves the comment in place', async () => {
  const { s, get, w } = await setup(Agents)
  const file = { id: 18, entry_id: 5, filename: 'file.txt', size_bytes: 5, is_reference: true }
  const detail = { task: { id: 4, status: 'open', title: 'test' },
    entries: [{ id: 5, kind: 'user_comment', content: '' }], attachments: [file] }
  get.mockResolvedValue({ data: detail })
  await s.openTaskDetail(4)
  const confirm = vi.spyOn(dialog, 'confirmAction').mockResolvedValueOnce(false).mockResolvedValue(true)
  const remove = vi.spyOn(apiClient, 'DELETE').mockResolvedValue({ data: { ok: true } })
  await s.removeReference(file)
  expect(confirm).toHaveBeenCalledWith(t('agents.unlinkConfirm', { name: file.filename }))
  expect(remove).not.toHaveBeenCalled()
  get.mockResolvedValue({ data: { ...detail, attachments: [] } })
  await s.removeReference(file)
  expect(remove).toHaveBeenCalledWith('/api/v1/agents/tasks/{id}/references/{attachment_id}', {
    params: { path: { id: 4, attachment_id: 18 } },
  })
  expect(s.activeTaskDetail.entries).toHaveLength(1)
  expect(s.activeTaskDetail.attachments).toEqual([])
  expect(w.text()).toContain(t('agents.linkRemoved'))
})
