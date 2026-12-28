import { expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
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
    AppHeaderPortal: { template: '<div><slot /></div>' },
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
