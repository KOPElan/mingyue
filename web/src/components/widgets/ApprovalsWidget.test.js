import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import ApprovalsWidget from './ApprovalsWidget.vue'

enableAutoUnmount(afterEach)
let get, post, session, telemetry
beforeEach(() => {
  setActivePinia(createPinia())
  session = useSessionStore()
  session.user = { id: 1 }
  session.authenticated = true
  telemetry = useTelemetryStore()
  telemetry.sseConnected = true
  get = vi.spyOn(apiClient, 'GET')
  post = vi.spyOn(apiClient, 'POST')
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

const summary = (id, count = 1) => ({ data: {
  enabled: true, summary: { waiting_approval_count: count },
  latest_waiting: { id, project_name: 'Website', seq_no: 7, title: 'Task ' + id },
} })

async function setup() {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/')
  const wrapper = mount(ApprovalsWidget, {
    props: { widget: { kind: 'approvals', target: '', collapsed: false, above: false } },
    global: {
      plugins: [router],
      stubs: {
        WidgetFrame: {
          props: ['title', 'widget', 'icon'], emits: ['open'],
          template: '<section><button data-open @click="$emit(\'open\')">{{ title }}</button><slot name="actions"/><main v-show="!widget.collapsed"><slot/></main></section>',
        },
      },
    },
  })
  await flushPromises()
  return { wrapper, router }
}

it('only requests the lightweight summary and opens the task by ID without making approval decisions', async () => {
  get.mockResolvedValue(summary(29, 3))
  const { wrapper, router } = await setup()
  expect(get).toHaveBeenCalledWith('/api/v1/agents/summary', expect.objectContaining({
    params: { query: { include_latest: true } }, cache: 'no-store',
  }))
  expect(wrapper.get('[data-open]').text()).toContain('3')
  expect(wrapper.text()).toContain('Website')
  expect(wrapper.text()).toContain('#7')
  expect(wrapper.text()).toContain('Task 29')
  const portal = usePortalStore()
  await wrapper.get('main button').trigger('click')
  expect(portal.activeModalAppPath).toBe('/apps/agents')
  expect(portal.modalAppQuery).toEqual({ task: '29' })
  portal.isMobile = true
  await wrapper.get('[data-open]').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe('/apps/agents?task=29')
  expect(get).toHaveBeenCalledTimes(1)
  expect(post).not.toHaveBeenCalled()
})

it('distinguishes a locked module, empty inbox, failed fetch and retry without stale details', async () => {
  get.mockResolvedValueOnce(summary(14))
    .mockResolvedValueOnce({ data: { ...summary(14).data, enabled: false } })
    .mockResolvedValueOnce(summary(15, 0))
    .mockResolvedValueOnce({ error: { status: 500 } })
    .mockResolvedValueOnce(summary(16))
  const { wrapper } = await setup()
  telemetry.featuresTick++
  await flushPromises()
  expect(wrapper.text()).toContain(t('agents.lockedTitle'))
  expect(wrapper.text()).not.toContain('Task 14')
  telemetry.featuresTick++
  await flushPromises()
  expect(wrapper.text()).toContain(t('widget.approvalsEmpty'))
  expect(wrapper.text()).not.toContain('Task 15')
  const refresh = wrapper.get('button[aria-label="' + t('common.refresh') + '"]')
  await refresh.trigger('click')
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toBe(t('widget.approvalsFailed'))
  await refresh.trigger('click')
  await flushPromises()
  expect(wrapper.text()).toContain('Task 16')
})

it('coalesces task and summary events and repairs stale data after reconnect or visibility change', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  let finish
  get.mockResolvedValueOnce(summary(5))
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(summary(7))
    .mockResolvedValueOnce(summary(8))
    .mockResolvedValueOnce(summary(9))
  const { wrapper } = await setup()
  const event = async ms => {
    telemetry.agentsTick++
    await wrapper.vm.$nextTick()
    await vi.advanceTimersByTimeAsync(ms)
  }
  await event(10)
  await event(200)
  await event(200)
  expect(get).toHaveBeenCalledTimes(2)
  finish(summary(6))
  await flushPromises()
  expect(wrapper.text()).toContain('Task 7')
  telemetry.sseConnected = false
  await wrapper.vm.$nextTick()
  expect(wrapper.text()).toContain(t('widget.approvalsOffline'))
  await vi.advanceTimersByTimeAsync(120_000)
  expect(get).toHaveBeenCalledTimes(3)
  telemetry.sseConnected = true
  await flushPromises()
  expect(wrapper.text()).toContain('Task 8')
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  document.dispatchEvent(new Event('visibilitychange'))
  await event(200)
  expect(get).toHaveBeenCalledTimes(4)
  hidden.mockReturnValue(false)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(wrapper.text()).toContain('Task 9')
})

it.each(['switch', 'logout'])('clears prior titles and discards pending results on account %s', async mode => {
  let finish
  get.mockResolvedValueOnce(summary(11)).mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const { wrapper } = await setup()
  await wrapper.get('button[aria-label="' + t('common.refresh') + '"]').trigger('click')
  if (mode === 'switch') session.user = { id: 2 }
  else session.authenticated = false
  await flushPromises()
  expect(wrapper.text()).not.toContain('Task 11')
  expect(get).toHaveBeenCalledTimes(2)
  expect(get.mock.calls[1][1].signal.aborted).toBe(true)
  finish(summary(12))
  await flushPromises()
  expect(wrapper.text()).not.toContain('Task 12')
  await wrapper.get('[data-open]').trigger('click')
  expect(usePortalStore().activeModalAppPath).toBeNull()
})
