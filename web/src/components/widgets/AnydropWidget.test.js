import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import FileReferenceCard from '@/components/FileReferenceCard.vue'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore } from '@/stores/widgets'
import AnydropWidget from './AnydropWidget.vue'

enableAutoUnmount(afterEach)
const message = (id, extra) => ({
  id, topic_id: 2, kind: 'text', content: 'post-' + id, created_at: '2026-03-16T03:45:30Z', ...extra,
})
let widgets, topics, messages, get, telemetry
beforeEach(() => {
  localStorage.clear()
  setActivePinia(createPinia())
  const session = useSessionStore()
  session.user = { id: 7, created_at: '2026-01-01' }
  session.authenticated = true
  telemetry = useTelemetryStore()
  telemetry.sseConnected = true
  widgets = useWidgetStore()
  topics = [{ id: 2, name: 'Work', message_count: 1 }, { id: 5, name: 'Home', message_count: 0 }]
  messages = [message(9)]
  get = vi.spyOn(apiClient, 'GET').mockImplementation(async (path, options) => {
    if (path === '/api/v1/anydrop/topics') return { data: { topics } }
    if (path !== '/api/v1/anydrop/messages') throw new Error('Unexpected endpoint: ' + path)
    const { topic_id, through_id = Infinity, limit } = options.params.query
    return { data: { messages: messages.filter(m => m.topic_id === topic_id && m.id <= through_id).slice(-limit) } }
  })
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.useRealTimers()
  localStorage.clear()
})

async function setup(collapsed = false) {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', name: 'portal-home', component: {} }, { path: '/apps/anydrop', component: {} },
  ] })
  await router.push('/')
  widgets.add('anydrop', '2')
  if (collapsed) widgets.fold('anydrop')
  const w = mount(AnydropWidget, { props: { widget: widgets.get('anydrop') }, global: { plugins: [router] } })
  await flushPromises()
  const click = async (key, values) => {
    await w.get('button[aria-label="' + t(key, values) + '"]').trigger('click')
    await flushPromises()
  }
  return { w, router, click }
}

it('opens the bound topic or the exact message without sending or marking the topic as active', async () => {
  const post = vi.spyOn(apiClient, 'POST')
  const active = vi.spyOn(telemetry, 'setActiveAnydropTopic')
  const { w, router, click } = await setup()
  expect(w.get('h2').text()).toBe('Work')
  expect(w.text()).toContain('post-9')
  expect(w.find('textarea,input').exists()).toBe(false)
  expect(get).toHaveBeenCalledTimes(2)
  expect(get).toHaveBeenCalledWith('/api/v1/anydrop/messages', expect.objectContaining({
    params: { query: { topic_id: 2, limit: 21, through_id: undefined } }, cache: 'no-store',
  }))
  const portal = usePortalStore()
  await click('widget.anydropOpenMessage', { id: 9 })
  expect(portal.activeModalAppPath).toBe('/apps/anydrop')
  expect(portal.modalAppQuery).toEqual({ topic: '2', message: '9' })
  portal.closeModalApp()
  portal.isMobile = true
  await click('widget.open', { name: t('widget.anydropTitle') })
  expect(router.currentRoute.value.fullPath).toBe('/apps/anydrop?topic=2')
  expect(post).not.toHaveBeenCalled()
  expect(active).not.toHaveBeenCalled()
})

it('keeps file references distinct and never auto-loads full media or exposes server paths', async () => {
  messages = ['image', 'video', 'file', 'file'].map((kind, i) => message(i + 1, {
    kind, is_reference: i === 3, file_name: 'file' + i, file_size: 1024, file_path: '/private/dir', content: '',
  }))
  const { w } = await setup()
  expect(w.find('img,video').exists()).toBe(false)
  expect(w.html()).not.toContain('/private/dir')
  expect(w.getComponent(FileReferenceCard).props('url')).toBe('/api/v1/anydrop/messages/4/raw?download=1')
  expect(w.findAll('li a').map(a => a.attributes('href'))).toEqual(
    [3, 2, 1].map(id => '/api/v1/anydrop/messages/' + id + '/raw?download=1'),
  )
})

it('paginates non-contiguous message IDs, refreshing in place on SSE without losing history', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  messages = Array.from({ length: 46 }, (_, i) => message(3 * (i + 1)))
  const { w, click } = await setup()
  const rows = () => w.findAll('li').map(li => li.text().split('post-').at(-1))
  const signal = async () => {
    telemetry.anydropTick++
    await w.vm.$nextTick()
    await vi.advanceTimersByTimeAsync(130)
  }
  expect(rows()).toHaveLength(20)
  expect(rows()[0]).toBe('138')
  await click('widget.anydropOlder')
  expect(rows()[0]).toBe('78')
  messages.push(message(141))
  messages = messages.filter(m => m.id !== 75)
  await signal()
  expect(rows()[0]).toBe('78')
  expect(rows()).not.toContain('75')
  await click('widget.anydropOlder')
  expect(rows()).toEqual(['15', '12', '9', '6', '3'])
  await click('widget.anydropNewer')
  expect(rows()[0]).toBe('78')
  await w.findAll('button').find(btn => btn.text() === t('anydrop.returnLatest')).trigger('click')
  await flushPromises()
  expect(rows()[0]).toBe('141')
  messages.push(message(149))
  await signal()
  expect(rows()[0]).toBe('149')
})

it('suppresses removed or mismatched topics and recovers on a manual refresh', async () => {
  const { w, click } = await setup()
  topics = topics.slice(1)
  await click('common.refresh')
  expect(w.get('[role=alert]').text()).toBe(t('anydrop.topicMissing'))
  expect(w.text()).not.toContain('post-9')
  expect(widgets.get('anydrop').target).toBe('2')
  await click('widget.open', { name: t('widget.anydropTitle') })
  expect(usePortalStore().activeModalAppPath).toBeFalsy()
  topics.push({ id: 2, name: 'Restored' })
  get.mockResolvedValueOnce({ data: { topics } })
    .mockResolvedValueOnce({ data: { messages: [message(18, { topic_id: 5 })] } })
  await click('common.refresh')
  expect(w.text()).not.toContain('post-18')
  expect(w.get('[role=alert]').text()).toBe(t('widget.recordUnavailable'))
  messages = []
  await click('common.refresh')
  expect(w.get('h2').text()).toBe('Restored')
  expect(w.text()).toContain(t('anydrop.noMessages'))
})

it('defers folded requests and keeps independent topics isolated on late responses, SSE and logout', async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  let finish, source
  vi.stubGlobal('EventSource', class extends EventTarget {
    constructor() { super(); source = this }
    close() {}
  })
  telemetry.connectSSE()
  get.mockResolvedValueOnce({ data: { topics } })
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const { w, router } = await setup(true)
  expect(get).not.toHaveBeenCalled()
  widgets.fold('anydrop', '2')
  await flushPromises()
  messages.push(message(10, { topic_id: 5 }))
  widgets.add('anydrop', '5')
  const home = mount(AnydropWidget, { props: { widget: widgets.get('anydrop', '5') }, global: { plugins: [router] } })
  await flushPromises()
  expect(get.mock.calls[1][1].signal.aborted).toBe(false)
  finish({ data: { messages: [message(9)] } })
  await flushPromises()
  expect(w.get('h2').text()).toBe('Work')
  expect(w.text()).toContain('post-9')
  expect(w.text()).not.toContain('post-10')
  expect(home.get('h2').text()).toBe('Home')
  expect(home.text()).toContain('post-10')
  expect(home.text()).not.toContain('post-9')
  get.mockClear()
  messages.push(message(11, { topic_id: 5 }))
  source.dispatchEvent(new MessageEvent('anydrop.created', { data: JSON.stringify({ topic_id: 5 }) }))
  await w.vm.$nextTick()
  await vi.advanceTimersByTimeAsync(130)
  expect(get).toHaveBeenCalledTimes(2)
  expect(home.text()).toContain('post-11')
  expect(w.text()).not.toContain('post-11')
  get.mockResolvedValueOnce({ data: { topics } })
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await home.get('button[aria-label="' + t('common.refresh') + '"]').trigger('click')
  useSessionStore().authenticated = false
  expect(get.mock.calls.at(-1)[1].signal.aborted).toBe(true)
  finish({ data: { messages: [message(12, { topic_id: 5 })] } })
  await flushPromises()
  expect(w.text()).not.toContain('post-9')
  expect(home.text()).not.toContain('post-')
  telemetry.disconnectSSE()
})
