import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { useAgentTaskStreams } from '@/stores/agentTaskStreams'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import AgentTaskWidget from './AgentTaskWidget.vue'

enableAutoUnmount(afterEach)
let get, session, telemetry, router, sources, enabled, detail
class Source extends EventTarget {
  constructor(url) {
    super()
    this.url = url
    this.close = vi.fn()
    sources.push(this)
  }
  event(fields) {
    this.dispatchEvent(new MessageEvent('agent.event', { data: JSON.stringify(fields) }))
  }
}

function record(id, status = 'running') {
  const running = status === 'running' || status === 'waiting_approval'
  return { data: {
    task: { id, project_name: 'Web', seq_no: id + 1, title: 'Task ' + id, body: '@{agent:demo} Do it', active_agent: 'demo', status },
    entries: [{ id: id * 10, kind: 'agent_reply', run_status: running ? status : 'completed', content: running ? '' : 'Done ' + id }],
  } }
}
beforeEach(async () => {
  setActivePinia(createPinia())
  session = useSessionStore()
  session.user = { id: 1 }
  session.authenticated = true
  telemetry = useTelemetryStore()
  telemetry.sseConnected = true
  sources = []
  enabled = true
  detail = vi.fn(id => record(id))
  vi.stubGlobal('EventSource', Source)
  router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/')
  get = vi.spyOn(apiClient, 'GET').mockImplementation(async (path, opts) => {
    if (path.endsWith('/summary')) return { data: { enabled } }
    if (path.endsWith('/tasks/{id}')) return detail(opts.params.path.id, opts.signal)
    throw new Error('Unexpected request ' + path)
  })
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
})
const widget = id => ({ kind: 'agent_task', target: String(id), collapsed: false, above: false })
function setup(id = 4) {
  return mount(AgentTaskWidget, {
    props: { widget: widget(id) },
    global: {
      plugins: [router],
      stubs: {
        WidgetFrame: {
          props: ['title', 'widget'], emits: ['open'],
          template: '<section><button data-open @click="$emit(\'open\')">{{ title }}</button><slot name="actions"/><main v-show="!widget.collapsed"><slot/></main></section>',
        },
      },
    },
  })
}
const retry = wrapper => wrapper.get('button[aria-label="' + t('common.refresh') + '"]').trigger('click')
async function tick() {
  await nextTick()
  await vi.advanceTimersByTimeAsync(130)
  await flushPromises()
}

it('shows the current task and opens its detail in the application window or on mobile', async () => {
  detail.mockImplementation(id => record(id, 'in_review'))
  const wrapper = setup()
  await flushPromises()
  expect(wrapper.text()).toContain('Web#5')
  expect(wrapper.text()).toContain('Task 4')
  expect(wrapper.text()).toContain(t('agents.statusInReview'))
  expect(wrapper.text()).toContain('Done 4')
  expect(sources).toHaveLength(0)
  const portal = usePortalStore()
  await wrapper.get('main button').trigger('click')
  expect(portal.activeModalAppPath).toBe('/apps/agents')
  expect(portal.modalAppQuery).toEqual({ task: '4' })
  portal.isMobile = true
  await wrapper.get('[data-open]').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe('/apps/agents?task=4')
})

it('keeps bounded progress with no log fetches and coalesces the end event with portal updates', async () => {
  const wrapper = setup()
  await flushPromises()
  expect(wrapper.text()).toContain('@demo Do it')
  const [src] = sources
  expect(src.url).toBe('/api/v1/agents/tasks/4/stream')
  src.event({ type: 'text_delta', seq: 2, entry_id: 50, text: 'wrong entry' })
  src.event({ type: 'reasoning_delta', seq: 1, text: 'private' })
  src.event({ type: 'item_started', seq: 2, title: 'Check files' })
  src.event({ type: 'item_started', seq: 2, title: 'duplicate' })
  await nextTick()
  expect(wrapper.text()).toContain('Check files')
  expect(wrapper.text()).toContain(t('agents.stepsCount', { count: 1 }))
  src.event({ type: 'item_completed', seq: 3, text: 'private output', title: 'secret', command: 'secret', item_kind: 'shell' })
  await nextTick()
  expect(wrapper.text()).toContain('shell')
  expect(wrapper.text()).not.toMatch(/wrong entry|private|secret|duplicate/)
  src.event({ type: 'text_delta', seq: 4, text: 'old' + 'a'.repeat(400) + 'newest reply' })
  await nextTick()
  expect(wrapper.text()).toContain('newest reply')
  expect(wrapper.text()).not.toContain('old')
  await vi.advanceTimersByTimeAsync(120000)
  expect(get).toHaveBeenCalledTimes(2)
  detail.mockImplementation(id => record(id, 'in_review'))
  src.event({ type: 'status', status: 'completed', seq: 5 })
  telemetry.agentsTick++
  telemetry.agentsTick++
  await tick()
  expect(src.close).toHaveBeenCalledTimes(1)
  expect(detail).toHaveBeenCalledTimes(2)
  expect(sources).toHaveLength(1)
  expect(wrapper.text()).toContain('Done 4')
  expect(wrapper.text()).not.toContain('newest reply')
})

it('gates history by feature status, clears failed or stale contents and supports a manual retry', async () => {
  const wrapper = setup()
  await flushPromises()
  enabled = false
  telemetry.featuresTick++
  await flushPromises()
  expect(sources[0].close).toHaveBeenCalled()
  expect(wrapper.text()).toContain(t('agents.lockedTitle'))
  expect(wrapper.text()).not.toContain('Task 4')
  expect(detail).toHaveBeenCalledTimes(1)
  enabled = true
  detail.mockResolvedValueOnce({ error: { status: 404 } })
  telemetry.featuresTick++
  await flushPromises()
  expect(wrapper.get('[role=alert]').text()).toContain(t('widget.recordUnavailable'))
  await retry(wrapper)
  await flushPromises()
  expect(wrapper.text()).toContain('Task 4')
  session.user = { id: 2 }
  await flushPromises()
  expect(sources[1].close).toHaveBeenCalled()
  expect(wrapper.text()).not.toContain('Task 4')
  expect(detail).toHaveBeenCalledTimes(3)
})

it('aborts stale requests and subscriptions on retarget, fold, hide and unmount', async () => {
  let resolve
  detail.mockImplementationOnce(() => new Promise(done => { resolve = done }))
  const wrapper = setup()
  await flushPromises()
  const signal = detail.mock.calls[0][1]
  await wrapper.setProps({ widget: widget(5) })
  await flushPromises()
  expect(signal.aborted).toBe(true)
  resolve(record(4))
  await flushPromises()
  expect(wrapper.text()).toContain('Task 5')
  expect(wrapper.text()).not.toContain('Task 4')
  expect(sources).toHaveLength(1)
  await wrapper.setProps({ widget: { ...widget(5), collapsed: true } })
  expect(sources[0].close).toHaveBeenCalled()
  await wrapper.setProps({ widget: widget(6) })
  await flushPromises()
  sources[0].event({ type: 'text_delta', text: 'stale' })
  expect(wrapper.text()).not.toContain('stale')
  const hidden = vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(sources[1].close).toHaveBeenCalled()
  hidden.mockReturnValue(false)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(sources).toHaveLength(3)
  wrapper.unmount()
  expect(sources[2].close).toHaveBeenCalled()
})

it('reuses the detail stream, bounds independent streams and hands off released capacity', async () => {
  const streams = useAgentTaskStreams()
  const receive = vi.fn()
  const page = streams.follow(4, 40, receive)
  sources[0].event({ type: 'text_delta', seq: 1, text: 'shared' })
  const wrappers = [4, 5, 6, 7].map(setup)
  await flushPromises()
  expect(sources.map(src => src.url)).toEqual([4, 5, 6].map(id => '/api/v1/agents/tasks/' + id + '/stream'))
  expect(get.mock.calls.filter(([url]) => url.endsWith('/summary'))).toHaveLength(1)
  expect(wrappers[0].text()).toContain('shared')
  expect(wrappers[1].text()).not.toContain('shared')
  sources[1].event({ type: 'text_delta', seq: 1, text: 'other' })
  await nextTick()
  expect(wrappers[1].text()).toContain('other')
  expect(receive).toHaveBeenCalledTimes(1)
  wrappers[1].unmount()
  await flushPromises()
  expect(sources[1].close).toHaveBeenCalled()
  expect(sources[3].url).toBe('/api/v1/agents/tasks/7/stream')
  wrappers[0].unmount()
  expect(sources[0].close).not.toHaveBeenCalled()
  page.close()
  expect(sources[0].close).toHaveBeenCalled()
})

it('does not reconnect a broken unattended stream until manually refreshed', async () => {
  const wrapper = setup()
  await flushPromises()
  sources[0].dispatchEvent(new Event('error'))
  await nextTick()
  expect(sources[0].close).toHaveBeenCalled()
  expect(wrapper.text()).toContain(t('widget.agentTaskPaused'))
  telemetry.agentsTick++
  await tick()
  expect(sources).toHaveLength(1)
  await retry(wrapper)
  await flushPromises()
  expect(sources).toHaveLength(2)
})

it('reloads the current snapshot on portal reconnect without replaying the active stream', async () => {
  const wrapper = setup()
  await flushPromises()
  telemetry.sseConnected = false
  await nextTick()
  expect(wrapper.text()).toContain(t('widget.approvalsOffline'))
  detail.mockImplementation(id => record(id, 'waiting_approval'))
  telemetry.sseConnected = true
  await flushPromises()
  expect(wrapper.text()).toContain(t('agents.approvalRequired'))
  expect(sources).toHaveLength(1)
  expect(detail).toHaveBeenCalledTimes(2)
})

it('hands the stream to a detail page joining mid-run and ignores late frames from the old source', async () => {
  const wrapper = setup()
  await flushPromises()
  sources[0].event({ type: 'text_delta', seq: 1, text: 'old progress' })
  const receive = vi.fn()
  const page = useAgentTaskStreams().follow(4, 40, receive)
  expect(sources[0].close).toHaveBeenCalledTimes(1)
  expect(sources).toHaveLength(2)
  sources[0].event({ type: 'text_delta', seq: 2, text: 'stale' })
  sources[1].event({ type: 'text_delta', seq: 1, text: 'new progress' })
  await nextTick()
  expect(wrapper.text()).toContain('new progress')
  expect(wrapper.text()).not.toMatch(/stale|old progress/)
  expect(receive).toHaveBeenCalledTimes(1)
  page.close()
  expect(sources[1].close).not.toHaveBeenCalled()
  wrapper.unmount()
  expect(sources[1].close).toHaveBeenCalledTimes(1)
})

it('does not briefly start pending streams when hiding several widgets together', async () => {
  const wrappers = [1, 2, 3, 4].map(setup)
  await flushPromises()
  expect(sources).toHaveLength(2)
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  document.dispatchEvent(new Event('visibilitychange'))
  await flushPromises()
  expect(sources).toHaveLength(2)
  for (const source of sources) expect(source.close).toHaveBeenCalledTimes(1)
  for (const wrapper of wrappers) wrapper.unmount()
})

it('invalidates just the deleted task and closes its live stream, even amid unrelated updates', async () => {
  telemetry.connectSSE()
  const [portal] = sources
  const first = setup(4)
  const second = setup(5)
  await flushPromises()
  detail.mockClear()
  detail.mockResolvedValueOnce({ error: { status: 404 } })
  const send = (type, fields) => portal.dispatchEvent(new MessageEvent(type, { data: JSON.stringify(fields) }))
  send('agent.summary.updated', { open_count: 1 })
  send('agent.task.deleted', { id: 4 })
  send('agent.task.updated', { id: 9 })
  await tick()
  expect(detail).toHaveBeenCalledTimes(1)
  expect(detail.mock.calls[0][0]).toBe(4)
  expect(first.get('[role=alert]').text()).toBe(t('widget.recordUnavailable'))
  expect(first.text()).not.toContain('Task 4')
  expect(second.text()).toContain('Task 5')
  expect(sources[1].close).toHaveBeenCalledTimes(1)
  expect(sources[2].close).not.toHaveBeenCalled()
  telemetry.disconnectSSE()
})
