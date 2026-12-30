import { expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import DockerPage from './DockerPage.vue'
import { gate, setup } from './pageTestHarness'

it('pulls a trimmed image once and keeps edits made while the pull is running', async () => {
  const { w, s, get } = await setup(DockerPage, { MyInput: false, MyButton: false })
  get.mockImplementation(async (url) => ({
    data: url.endsWith('/summary') ? { enabled: true, helper_reachable: true, running: true } : {},
  }))
  await s.loadSummary()
  s.activeTab = 'images'
  await flushPromises()
  const pending = gate()
  const post = vi.spyOn(apiClient, 'POST').mockReturnValueOnce(pending.promise).mockResolvedValue({ data: {} })
  const form = w.get('form.my-form')
  const input = form.get('input.my-input')
  const submit = form.get('button[type="submit"]')
  expect(input.attributes('aria-label')).toBeTruthy()
  expect(submit.element.disabled).toBe(true)
  await input.setValue('  nginx:alpine  ')
  expect(submit.element.disabled).toBe(false)
  await form.trigger('submit')
  expect(submit.element.disabled).toBe(true)
  await form.trigger('submit')
  expect(post).toHaveBeenCalledTimes(1)
  expect(post).toHaveBeenCalledWith('/api/v1/docker/images/pull', { body: { image: 'nginx:alpine' } })
  await input.setValue('redis:latest')
  pending.resolve({ data: {} })
  await flushPromises()
  expect(input.element.value).toBe('redis:latest')
  await form.trigger('submit')
  await flushPromises()
  expect(input.element.value).toBe('')
})

it('loads stacks only when switching to Compose through the header tabs', async () => {
  const { w, s, get } = await setup(DockerPage, {
    AppHeaderCenter: false,
    MyHeaderPortal: { template: '<div><slot /></div>' },
    MySegmented: false,
  })
  get.mockImplementation(async (url) => ({
    data: url.endsWith('/summary') ? { enabled: true, helper_reachable: true, running: true } : {},
  }))
  await s.loadSummary()
  get.mockClear()
  const tabs = w.findAll('[role="tab"]')
  expect(tabs).toHaveLength(3)
  await tabs[1].trigger('click')
  expect(tabs[1].attributes('aria-selected')).toBe('true')
  await tabs[2].trigger('click')
  expect(w.find('form.my-form .my-input-group').exists()).toBe(true)
  expect(get.mock.calls.filter(([path]) => path.endsWith('/compose'))).toHaveLength(1)
})

it('requires the exact stack name and binds removal to the confirmed directory', async () => {
  const { w, s, get } = await setup(DockerPage, {
    teleport: false, MyModal: false, MyFormField: false, MyInput: false, MyButton: false,
  })
  const stack = { name: 'photos', status: 'running', config_files: '/srv/mingyue/apps/photos/compose.yml', managed: true, managed_dir: '/srv/mingyue/apps/photos' }
  s.enabled = s.helperReachable = s.running = true
  s.activeTab = 'compose'
  s.composeStacks = [stack]
  const pending = gate()
  const del = vi.spyOn(apiClient, 'DELETE').mockReturnValueOnce(pending.promise)
  s.openPurge({ ...stack, managed: false })
  expect(s.purgeTarget).toBeNull()
  await flushPromises()
  await w.get('button.my-btn[data-variant=danger]').trigger('click')
  await flushPromises()
  const dialog = new DOMWrapper(document.querySelector('[role="dialog"]'))
  const submit = dialog.get('button[type=submit]')
  const input = dialog.get('input')
  expect(dialog.text()).toContain(stack.managed_dir)
  expect(submit.element.disabled).toBe(true)
  await input.setValue('Photos')
  expect(s.purgeName).toBe('Photos')
  expect(document.querySelector('input[data-my-autofocus]')).toBe(input.element)
  await dialog.get('form').trigger('submit')
  expect(del).not.toHaveBeenCalled()
  await input.setValue('photos')
  expect(s.purgeName).toBe('photos')
  expect(submit.element.disabled).toBe(false)
  await dialog.get('form').trigger('submit')
  await dialog.get('form').trigger('submit')
  expect(del).toHaveBeenCalledTimes(1)
  expect(del).toHaveBeenCalledWith('/api/v1/docker/compose/{name}', {
    params: { path: { name: 'photos' }, query: { expected_dir: stack.managed_dir } },
  })
  pending.resolve({ error: { detail: 'Service still running' } })
  await flushPromises()
  expect(dialog.get('[role=alert]').text()).toContain('Service still running')
  expect(s.composeStacks).toHaveLength(1)
  expect(submit.element.disabled).toBe(false)
  del.mockResolvedValueOnce({ data: { ok: true } })
  get.mockImplementation(async (url) => ({
    data: url.endsWith('/summary') ? { enabled: true, helper_reachable: true, running: true } : { settings: {}, apps: [] },
  }))
  await dialog.get('form').trigger('submit')
  await flushPromises()
  expect(document.querySelector('[role=dialog]')).toBeNull()
  expect(s.composeStacks).toEqual([])
})

it('stops without removing containers and allows retry after a network error', async () => {
  const { s, get } = await setup(DockerPage)
  const post = vi.spyOn(apiClient, 'POST').mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ data: { ok: true } })
  get.mockClear()
  await s.runComposeAction('photos', 'stop')
  expect(get).not.toHaveBeenCalled()
  expect(s.busyCompose).toBe('')
  await s.runComposeAction('photos', 'stop')
  expect(post).toHaveBeenCalledTimes(2)
  expect(post).toHaveBeenCalledWith('/api/v1/docker/compose/{name}/{action}', { params: { path: { name: 'photos', action: 'stop' } } })
  expect(get).toHaveBeenCalledWith('/api/v1/docker/summary')
})
