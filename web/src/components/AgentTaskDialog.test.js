import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import AgentTaskDialog from './AgentTaskDialog.vue'

enableAutoUnmount(afterEach)
const projects = [{ id: 1, name: 'Archive', archived: true }, { id: 2, name: 'MoonBean' }]
const profiles = [{ name: 'Coder', slug: 'coder', enabled: true }]
const prefill = { title: 'Release', content: 'Test @{agent:coder}\n- [x] done\n- [ ] check @{agent:other}', source: 'Notes' }
const created = { task: { id: 33 } }
let post
beforeEach(() => {
  setActivePinia(createPinia())
  post = vi.spyOn(apiClient, 'POST').mockResolvedValue({ data: created })
})
afterEach(() => vi.restoreAllMocks())

function open(props = {}) {
  const wrapper = mount(AgentTaskDialog, {
    props: { projects, profiles, ...props },
    attachTo: document.body,
  })
  // Exercise the actual teleported form so field focus and identity are observable.
  return Object.assign(new DOMWrapper(document.body), { emitted: event => wrapper.emitted(event) })
}

it('uses the current project in Agent Hub and prevents duplicate shortcut submissions', async () => {
  const w = open({ initialProject: 2 })
  expect(w.get('select').element.value).toBe('2')
  await w.get('input[type=text]').setValue('Check release')
  const editor = w.get('[role=textbox]')
  editor.element.textContent = 'Check @{agent:coder}'
  await editor.trigger('input')
  let done
  post.mockReturnValueOnce(new Promise(resolve => { done = resolve }))
  await editor.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await editor.trigger('keydown', { ctrlKey: true, key: 'Enter' })
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][1].body).toMatchObject({ project_id: 2, dispatch_agent: 'coder' })
  done({ data: created })
  await flushPromises()
  expect(w.emitted('created')).toEqual([[created]])
})

it('requires explicit project and recipient choices and keeps imported mentions inert', async () => {
  const w = open({ prefill })
  const [project, recipient] = w.findAll('select')
  expect(project.element.value).toBe('')
  expect(project.text()).not.toContain('Archive')
  expect(recipient.element.value).toBe('')
  expect(w.get('[role=textbox]').text()).toBe('Test @coder\n- [x] done\n- [ ] check @other')
  expect(w.find('[data-agent-slug]').exists()).toBe(false)
  await w.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  await project.setValue('2')
  await w.get('[role=textbox]').trigger('keydown', { ctrlKey: true, key: 'Enter' })
  expect(post).not.toHaveBeenCalled()
  await recipient.setValue(':draft')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledWith('/api/v1/agents/tasks', { body: {
    title: 'Release', body: 'Test @coder\n- [x] done\n- [ ] check @other',
    project_id: 2, dispatch_agent: undefined, approval_mode: undefined, attachment_ids: [],
  } })
})

it('allows editing before dispatch, preserves user edits after errors and leaves the source alone', async () => {
  const w = open({ prefill })
  const [project, recipient, approval] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue('coder')
  expect(w.findAll('select')[2].element).toBe(approval.element)
  await approval.setValue('approval')
  await w.get('input[type=text]').setValue('My task')
  const editor = w.get('[role=textbox]')
  editor.element.textContent = 'My requirements'
  await editor.trigger('input')
  post.mockResolvedValueOnce({ error: {} })
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(w.emitted('created')).toBeUndefined()
  expect(w.get('input[type=text]').element.value).toBe('My task')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post.mock.calls[1][1].body).toEqual({
    title: 'My task', body: 'My requirements', project_id: 2, dispatch_agent: 'coder',
    approval_mode: 'approval', attachment_ids: [],
  })
  expect(prefill.title).toBe('Release')
  expect(prefill.content).toContain('@{agent:coder}')
})

it('previews imported files and binds only those kept, without re-uploading', async () => {
  const files = [
    { source: 'note', id: 1, media_type: 'image/png', size: 1024, name: 'screen.png' },
    { source: 'note', id: 2, media_type: 'text/plain', size: 36, name: 'trace.txt' },
  ]
  const w = open({ prefill: { ...prefill, files } })
  expect(w.get('img[alt="screen.png"]').attributes('src')).toBe('/api/v1/notes/files/1?preview=1')
  expect(w.get('a[download="trace.txt"]').attributes('href')).toBe('/api/v1/notes/files/2')
  expect(post).not.toHaveBeenCalled()
  await w.get('button[aria-label*="trace.txt"]').trigger('click')
  expect(w.find('a[download="trace.txt"]').exists()).toBe(false)
  expect(files.length).toBe(2)
  const [project, recipient] = w.findAll('select')
  await project.setValue('2')
  await recipient.setValue(':draft')
  await w.get('form').trigger('submit')
  await flushPromises()
  expect(post).toHaveBeenCalledTimes(1)
  expect(post.mock.calls[0][1].body).toMatchObject({
    attachment_refs: [{ source: 'note', id: 1 }], attachment_ids: [], dispatch_agent: undefined,
  })
})
