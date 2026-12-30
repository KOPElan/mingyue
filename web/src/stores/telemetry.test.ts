import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { flushPromises } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { type NotificationItem } from '@/api/client'
import { useTelemetryStore } from './telemetry'

const { GET, POST, DELETE, toast } = vi.hoisted(() => ({
  GET: vi.fn(), POST: vi.fn(), DELETE: vi.fn(), toast: vi.fn(),
}))
vi.mock('@/api/client', () => ({ apiClient: { GET, POST, DELETE } }))
vi.mock('@/stores/toast', () => ({ useToastStore: () => ({ error: toast }) }))

const streams: EventTarget[] = []
class Stream extends EventTarget {
  constructor() {
    super()
    streams.push(this)
  }
  close() {}
}

const message = (id: number, topic = 1): NotificationItem => ({
  id, level: 'info', source: 'anydrop', category: 'anydrop', title: 'Anydrop',
  link: `/apps/anydrop?topic=${topic}&message=${id}`,
  message: '收到新消息', read: false, created_at: '2026-01-01T00:00:00Z',
})
const snapshot = (...items: NotificationItem[]) => ({
  data: { items, unread_count: items.filter(n => !n.read).length },
})
const clients: ReturnType<typeof useTelemetryStore>[] = []
function connect() {
  const store = useTelemetryStore(createPinia())
  clients.push(store)
  store.connectSSE()
  return store
}
function broadcast(event: string) {
  for (const source of streams) source.dispatchEvent(new Event(event))
}

beforeEach(() => {
  vi.stubGlobal('EventSource', Stream)
  GET.mockResolvedValue(snapshot())
})
afterEach(() => {
  for (const client of clients) client.disconnectSSE()
  clients.length = streams.length = 0
  vi.unstubAllGlobals()
  vi.resetAllMocks()
})

it('invalidates job snapshots without fetching history for inactive applications', async () => {
  const client = connect()
  await flushPromises()
  GET.mockClear()
  broadcast('jobs.changed')
  await flushPromises()
  expect(client.jobsTick).toBe(1)
  expect(GET).not.toHaveBeenCalled()
})

it('filters task and topic changes, including explicit and cascading deletions', () => {
  const store = connect()
  const scope = effectScope()
  const send = (name: string, payload: unknown) => streams[0]!.dispatchEvent(new MessageEvent(name, {
    data: JSON.stringify(payload),
  }))
  const [task, topic] = scope.run(() => [
    store.recordTick('agents', () => '4'),
    store.recordTick('anydrop', () => '3'),
  ] as const)!
  send('agent.summary.updated', { open_count: 1 })
  expect(store.agentsSummary.openCount).toBe(1)
  expect(store.agentsTick).toBe(1)
  send('agent.task.deleted', { id: 8 })
  send('anydrop.created', { topic_id: 4 })
  expect([task(), topic()]).toEqual([0, 0])
  send('agent.task.updated', { id: 4 })
  send('agent.task.updated', { id: 12 })
  send('anydrop.deleted', { topic_id: 3 })
  expect([task(), topic()]).toEqual([1, 1])
  send('agent.task.deleted', { id: 4 })
  send('agent.task.updated', { id: 7 })
  send('anydrop.deleted', { batch_count: 9 })
  expect([task(), topic()]).toEqual([2, 2])
  send('agent.task.deleted', { project_id: 5 })
  send('agent.task.updated', {})
  expect(task()).toBe(4)
  store.disconnectSSE()
  store.connectSSE()
  send('agent.task.deleted', { id: 4 })
  send('anydrop.deleted', { topic_id: 3 })
  expect([task(), topic()]).toEqual([4, 2])
  scope.stop()
  broadcast('anydrop.created')
  broadcast('agent.task.updated')
  expect([task(), topic()]).toEqual([4, 2])
})

describe('notification inbox sync', () => {
  it('uses one persisted alert across two devices, mutes only the visible topic and syncs reads and clears', async () => {
    const desktop = connect()
    const phone = connect()
    desktop.setActiveAnydropTopic(1)
    broadcast('anydrop.created')
    expect(phone.anydropTick).toBe(1)
    expect(phone.notifications).toEqual([])
    GET.mockResolvedValue(snapshot(message(2, 10), message(1)))
    broadcast('notification.created')
    broadcast('notification.created')
    await flushPromises()
    expect(desktop.notifications.map(n => n.id)).toEqual([2])
    expect(desktop.anydropUnread).toBe(1)
    expect(phone.anydropUnread).toBe(2)
    expect(POST).not.toHaveBeenCalled()

    GET.mockResolvedValue(snapshot(message(2, 10), { ...message(1), read: true }))
    POST.mockResolvedValue({ data: { ok: true } })
    await phone.markNotificationRead(phone.notifications[1]!)
    expect(POST).toHaveBeenCalledWith('/api/v1/notifications/read', expect.objectContaining({
      body: { ids: [1], all: false },
    }))
    broadcast('notification.changed')
    await flushPromises()
    desktop.setActiveAnydropTopic(0)
    expect(desktop.notifications).toEqual(phone.notifications)
    expect(phone.unreadNotifications).toBe(1)
    GET.mockResolvedValue(snapshot())
    DELETE.mockResolvedValue({ data: { ok: true } })
    await desktop.clearNotifications()
    broadcast('notification.changed')
    await flushPromises()
    expect(phone.notifications).toEqual([])
    expect(desktop.unreadNotifications).toBe(0)
  })

  it('coalesces a burst during a read and reconciles on reconnect and return to tab', async () => {
    const store = connect()
    let finish!: (data: ReturnType<typeof snapshot>) => void
    GET.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    broadcast('open')
    for (let i = 0; i < 8; i++) broadcast('notification.changed')
    expect(GET).toHaveBeenCalledTimes(1)
    finish(snapshot(message(1)))
    await flushPromises()
    expect(GET).toHaveBeenCalledTimes(2)
    expect(store.notifications).toEqual([])
    GET.mockResolvedValue(snapshot(message(3)))
    broadcast('open')
    await flushPromises()
    expect(store.anydropUnread).toBe(1)
    GET.mockResolvedValue(snapshot())
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    expect(store.anydropUnread).toBe(0)
  })

  it('keeps confirmed data on failure and ignores requests and events from a signed-out session', async () => {
    const store = connect()
    GET.mockResolvedValueOnce(snapshot(message(4)))
    await store.fetchNotifications()
    POST.mockResolvedValue({ error: { status: 400 } })
    DELETE.mockRejectedValue(new Error('offline'))
    await store.markAllNotificationsRead()
    await store.clearNotifications()
    expect(toast).toHaveBeenCalledTimes(2)
    GET.mockRejectedValueOnce(new Error('offline'))
    await store.fetchNotifications()
    expect(store.unreadNotifications).toBe(1)
    GET.mockResolvedValueOnce(snapshot(message(5)))
    const old = store.fetchNotifications()
    store.disconnectSSE()
    store.connectSSE()
    streams[0]!.dispatchEvent(new Event('notification.changed'))
    await old
    expect(GET).toHaveBeenCalledTimes(3)
    expect(store.notifications).toEqual([])
  })
})
