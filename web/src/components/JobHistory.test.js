import { flushPromises, mount, enableAutoUnmount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { applyLocaleToDOM, t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import JobHistory from './JobHistory.vue'

const store = {
  id: 2, kind: 'store.sync', status: 'running', total: 3, completed: 1, failed: 0,
  updated_at: '2026-12-28T12:01:29.000000000Z',
}
const cli = { ...store, id: 1, kind: 'cli.install', target: 'copilot', stage: 'verifying', total: 1 }
const snapshot = (...items) => ({ data: { items } })
let get, session, telemetry
enableAutoUnmount(afterEach)

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  applyLocaleToDOM('zh-CN')
  setActivePinia(createPinia())
  session = useSessionStore()
  session.$patch({ authenticated: true, user: { id: 42 } })
  telemetry = useTelemetryStore()
  telemetry.sseConnected = true
  get = vi.spyOn(apiClient, 'GET').mockResolvedValue(snapshot())
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

it('shows only store refreshes, updates counts and expands past results on request', async () => {
  get.mockResolvedValueOnce(snapshot(store, cli, { ...store, id: 3, status: 'interrupted' }))
  const w = mount(JobHistory, { props: { kind: 'store.sync' } })
  await flushPromises()
  expect(get).toHaveBeenCalledWith('/api/v1/jobs', expect.objectContaining({ cache: 'no-store' }))
  expect(w.text()).toContain('1/3')
  expect(w.text()).not.toContain(t('jobs.interrupted'))
  await w.get('button').trigger('click')
  expect(w.findAll('li')).toHaveLength(2)
  expect(w.text()).toContain(t('jobs.interrupted'))
  expect(w.text()).not.toContain('Copilot')
  get.mockResolvedValue(snapshot({ ...store, status: 'failed', completed: 3, failed: 1 }))
  telemetry.jobsTick++
  await flushPromises()
  expect(w.get('li').text()).toContain('3/3')
  expect(w.text().match(/3\/3/g)).toHaveLength(1)
  await w.get('button').trigger('click')
  expect(w.get('button').text()).toContain('1 个失败')
  await vi.advanceTimersByTimeAsync(30000)
  expect(get).toHaveBeenCalledTimes(2)
})

it('restores CLI stage or outcome after reopening and drops stale responses on logout', async () => {
  get.mockResolvedValueOnce(snapshot(store, cli))
  const first = mount(JobHistory, { props: { kind: 'cli.install' } })
  await flushPromises()
  expect(first.text()).toContain(t('agentSet.verifying'))
  expect(first.text()).not.toContain('1/3')
  first.unmount()
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  get.mockResolvedValueOnce(snapshot(store, { ...cli, status: 'failed', failed: 1 }))
  const w = mount(JobHistory, { props: { kind: 'cli.install' } })
  await flushPromises()
  expect(w.text()).toContain('GitHub Copilot · 版本验证 · 失败')
  let resolve
  get.mockReturnValueOnce(new Promise(r => { resolve = r }))
  telemetry.jobsTick++
  await flushPromises()
  session.authenticated = false
  await flushPromises()
  resolve(snapshot(cli))
  await flushPromises()
  expect(w.text()).toBe('')
  telemetry.jobsTick++
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(3)
})

it('coalesces events and reconciles the final snapshot even while a request is pending', async () => {
  let resolve
  get.mockReturnValueOnce(new Promise(r => { resolve = r }))
    .mockResolvedValueOnce(snapshot({ ...cli, status: 'success' }))
  const w = mount(JobHistory, { props: { kind: 'cli.install' } })
  telemetry.jobsTick++
  await flushPromises()
  telemetry.jobsTick++
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(1)
  resolve(snapshot(cli))
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(2)
  expect(w.text()).toContain(t('jobs.success'))
})

it('recovers from errors and missed events while disconnected and stops on unmount', async () => {
  telemetry.sseConnected = false
  get.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(snapshot(cli)).mockResolvedValue(snapshot())
  const w = mount(JobHistory, { props: { kind: 'cli.install' } })
  await flushPromises()
  expect(w.text()).toContain(t('jobs.unavailable'))
  await w.get('button').trigger('click')
  await flushPromises()
  expect(w.text()).toContain('GitHub Copilot')
  await vi.advanceTimersByTimeAsync(5000)
  expect(w.text()).toBe('')
  w.unmount()
  await vi.advanceTimersByTimeAsync(30000)
  expect(get).toHaveBeenCalledTimes(3)
})
