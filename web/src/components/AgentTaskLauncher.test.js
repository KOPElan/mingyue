import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { useAgentTask } from '@/stores/agentTask'
import { useSessionStore } from '@/stores/session'
import { t } from '@/i18n'
import AgentTaskDialog from './AgentTaskDialog.vue'
import AgentTaskLauncher from './AgentTaskLauncher.vue'

enableAutoUnmount(afterEach)
const seed = { title: 'Private', content: 'Only here', source: 'Notes' }
const status = {
  enabled: true, agents: [{ id: 'codex', installed: true }, { id: 'unavailable', installed: false }],
  profiles: [{ slug: 'dev', cli_type: 'codex', enabled: true }, { slug: 'host', cli_type: 'unavailable', enabled: true }],
}
let get, post, launcher, router
beforeEach(async () => {
  setActivePinia(createPinia())
  useSessionStore().user = { id: 2 }
  launcher = useAgentTask()
  router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/apps/notes')
  get = vi.spyOn(apiClient, 'GET')
  post = vi.spyOn(apiClient, 'POST')
})
afterEach(() => vi.restoreAllMocks())

async function open() {
  launcher.openAgentTask({ ...seed, dispatch_agent: 'dev', project_id: 9, attachment_ids: [1] })
  const w = mount(AgentTaskLauncher, { attachTo: document.body, global: { plugins: [router] } })
  await flushPromises()
  return w
}

it('only exposes text, filters projects and engines, and waits for an explicit click to navigate', async () => {
  get.mockResolvedValueOnce({ data: status }).mockResolvedValueOnce({ data: { projects: [
    { id: 1, name: 'A' }, { id: 2, name: 'B', archived: true },
  ] } })
  const w = await open()
  const dialog = w.getComponent(AgentTaskDialog)
  expect(dialog.props('prefill')).toEqual(seed)
  expect(dialog.props('profiles').map(p => p.slug)).toEqual(['dev'])
  expect(dialog.props('projects').map(p => p.id)).toEqual([1])
  expect(post).not.toHaveBeenCalled()
  expect(sessionStorage.length).toBe(0)
  dialog.vm.$emit('created', { task: { id: 42 }, entry: { run_status: 'queued' } })
  await flushPromises()
  expect(launcher.prefill).toBeUndefined()
  expect(router.currentRoute.value.path).toBe('/apps/notes')
  expect(document.body.textContent).toContain(t('agents.queueAdded'))
  document.querySelector('.task-notice button').click()
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe('/apps/agents?task=42')
})

it('offers refresh when disabled or empty and allows creating a draft without an installed CLI', async () => {
  get.mockResolvedValueOnce({ data: { enabled: false } })
    .mockResolvedValueOnce({ data: status }).mockResolvedValueOnce({ data: { projects: [] } })
    .mockResolvedValueOnce({ data: { enabled: true } }).mockResolvedValueOnce({ data: { projects: [{ id: 1 }] } })
  const w = await open()
  expect(get).toHaveBeenCalledTimes(1)
  expect(document.body.textContent).toContain('sudo mingyue feature enable agents')
  await w.vm.$.setupState.load()
  expect(document.body.textContent).toContain(t('agents.emptyProjects'))
  await w.vm.$.setupState.load()
  expect(w.getComponent(AgentTaskDialog).props('profiles')).toEqual([])
  expect(document.body.textContent).toContain(t('agents.draftOnly'))
  expect(post).not.toHaveBeenCalled()
})

it('discards stale responses and clears the snapshot on logout', async () => {
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const w = await open()
  useSessionStore().user = null
  finish({ data: status })
  await flushPromises()
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  expect(get).toHaveBeenCalledTimes(1)
  expect(launcher.prefill).toBeUndefined()
  expect(w.findComponent(AgentTaskDialog).exists()).toBe(false)
  expect(post).not.toHaveBeenCalled()
})
