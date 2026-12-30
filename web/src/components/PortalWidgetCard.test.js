import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, disposePinia, setActivePinia } from 'pinia'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { usePortalStore } from '@/stores/portal'
import { widgetCatalog } from '@/widgets/portalCards'
import PortalWidgetCard from './PortalWidgetCard.vue'

enableAutoUnmount(afterEach)
let pinia, session, get, hidden
beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'] })
  hidden = false
  vi.spyOn(document, 'hidden', 'get').mockImplementation(() => hidden)
  pinia = createPinia()
  setActivePinia(pinia)
  session = useSessionStore()
  session.user = { id: 7 }
  session.authenticated = true
  get = vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: {} })
})
afterEach(() => {
  disposePinia(pinia)
  vi.restoreAllMocks()
  vi.useRealTimers()
})

async function expectPollingTimers(count) {
  // Let Vue's initial animation frame and JSDOM's zero-delay work finish first.
  await vi.advanceTimersByTimeAsync(50)
  expect(vi.getTimerCount()).toBe(count)
}

const card = (type, embedded = false) => shallowMount(PortalWidgetCard, { props: { type, embedded } })
const visibility = value => {
  hidden = value
  document.dispatchEvent(new Event('visibilitychange'))
}

it.each([
  ['docker_mini', '/api/v1/docker/summary', 30_000],
  ['agents_mini', '/api/v1/agents/summary', 30_000],
  ['services_mini', '/api/v1/ops/services', 30_000],
  ['top_procs', '/api/v1/ops/processes', 10_000],
])('shares one %s timer across the desktop, picker and widget, stopping with the last consumer', async (type, url, ms) => {
  const desktop = card(type)
  const picker = card(type)
  const floating = card(type, true)
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(1)
  expect(get.mock.calls[0][0]).toBe(url)
  await expectPollingTimers(1)
  desktop.unmount()
  picker.unmount()
  await vi.advanceTimersByTimeAsync(ms)
  expect(get).toHaveBeenCalledTimes(2)
  floating.unmount()
  await expectPollingTimers(0)
  visibility(true)
  visibility(false)
  await vi.advanceTimersByTimeAsync(ms)
  expect(get).toHaveBeenCalledTimes(2)
})

it('shares weather across layouts and one-off loads, schedules after completion and changes type in place', async () => {
  const portal = usePortalStore()
  portal.settings.weather_city = 'Osaka'
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  const first = card('weather_mini', true)
  const second = card('weather_card')
  const forced = portal.fetchWeather(true)
  await vi.advanceTimersByTimeAsync(30 * 60_000)
  expect(get).toHaveBeenCalledTimes(1)
  expect(get.mock.calls[0][0]).toBe('/api/v1/weather/current')
  second.unmount()
  await first.setProps({ type: 'weather_card' })
  expect(get.mock.calls[0][1].signal.aborted).toBe(false)
  finish({ data: { available: true, city: 'Osaka', temp_c: 21 } })
  await forced
  expect(first.text()).toContain('Osaka')
  expect(first.text()).toContain('21°C')
  await expectPollingTimers(1)
  await vi.advanceTimersByTimeAsync(15 * 60_000)
  expect(get).toHaveBeenCalledTimes(2)
  await first.setProps({ type: 'cpu_mini' })
  await expectPollingTimers(0)
  await first.setProps({ type: 'docker_mini' })
  expect(get.mock.calls.at(-1)[0]).toBe('/api/v1/docker/summary')
})

it('ignores an obsolete city, clears removed settings and resumes when configured', async () => {
  const portal = usePortalStore()
  card('weather_card')
  expect(get).not.toHaveBeenCalled()
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ data: { available: true, city: 'Paris' } })
  portal.settings.weather_city = 'Osaka'
  portal.settings.weather_city = 'Paris'
  expect(get.mock.calls[0][1].signal.aborted).toBe(true)
  finish({ data: { available: true, city: 'Osaka' } })
  await flushPromises()
  expect(portal.weather.city).toBe('Paris')
  portal.settings.weather_city = ''
  expect(portal.weather).toBeNull()
  await expectPollingTimers(0)
})

it('pauses while hidden, resumes once, and preserves the forced Agent Hub refresh', async () => {
  visibility(true)
  card('agents_mini')
  card('agents_mini', true)
  expect(get).not.toHaveBeenCalled()
  visibility(false)
  await flushPromises()
  const telemetry = useTelemetryStore()
  await telemetry.fetchAgentsSummary()
  expect(get).toHaveBeenCalledTimes(1)
  await telemetry.fetchAgentsSummary(true)
  expect(get).toHaveBeenCalledTimes(2)
  visibility(true)
  await expectPollingTimers(0)
  await vi.advanceTimersByTimeAsync(90_000)
  visibility(false)
  await flushPromises()
  expect(get).toHaveBeenCalledTimes(3)
  await expectPollingTimers(1)
})

it('discards pending responses on logout or unmount without leaking processes to the next account', async () => {
  let finish
  const processes = name => ({ data: { processes: [{ pid: 1, name, cpu_percent: 1, mem_percent: 2 }] } })
  get.mockResolvedValueOnce(processes('first'))
    .mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce(processes('second'))
  const w = card('top_procs')
  await flushPromises()
  expect(w.text()).toContain('first')
  await vi.advanceTimersByTimeAsync(10_000)
  session.authenticated = false
  expect(get.mock.calls[1][1].signal.aborted).toBe(true)
  expect(useTelemetryStore().topProcesses.items).toEqual([])
  session.user = { id: 8 }
  session.authenticated = true
  finish(processes('late'))
  await flushPromises()
  expect(w.text()).toContain('second')
  expect(w.text()).not.toContain('late')
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
  await vi.advanceTimersByTimeAsync(10_000)
  w.unmount()
  expect(get.mock.calls.at(-1)[1].signal.aborted).toBe(true)
  finish(processes('late'))
  await flushPromises()
  await expectPollingTimers(0)
  expect(useTelemetryStore().topProcesses.items[0].name).toBe('second')
})

it('retains chart values without repeating headers or creating a metrics timer', async () => {
  useTelemetryStore().snapshot = { cpu_percent: 28.7, mem_percent: 61 }
  const w = card('cpu_chart')
  expect(w.text()).toContain(t('widget.cpu_chart.title'))
  expect(w.find('.h-full').exists()).toBe(true)
  await w.setProps({ embedded: true })
  expect(w.text()).not.toContain(t('widget.cpu_chart.title'))
  expect(w.text()).toContain('28.7%')
  expect(w.find('.h-full').exists()).toBe(false)
  expect(w.getComponent({ name: 'SparklineChart' }).props('height')).toBe(52)
  await w.setProps({ type: 'mem_mini' })
  expect(w.text()).toContain('61%')
  expect(w.find('.widget-title').exists()).toBe(false)
  await w.setProps({ type: 'network_io' })
  expect(w.text()).toContain(t('home.rxSpeed'))
  expect(w.find('.absolute').exists()).toBe(false)
  expect(get).not.toHaveBeenCalled()
  await expectPollingTimers(0)
})

it('clears SSE card data on account changes and rejects late initial snapshots', async () => {
  const telemetry = useTelemetryStore()
  telemetry.snapshot = { cpu_percent: 99 }
  telemetry.history = [{ cpu_percent: 88 }]
  let finish
  get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    .mockResolvedValueOnce({ data: { points: [{ cpu_percent: 70 }] } })
  const overview = telemetry.fetchInitialOverview()
  session.user = { id: 8 }
  expect(telemetry.snapshot).toBeNull()
  expect(telemetry.history).toEqual([])
  finish({ data: { cpu_percent: 55 } })
  await overview
  expect(telemetry.snapshot).toBeNull()
  expect(telemetry.history).toEqual([])
})

it('keeps the last good value on transient errors and retries on the next poll', async () => {
  get.mockResolvedValueOnce({ data: { containers: [{ state: 'running' }] } })
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce({ data: { containers: [] } })
  card('docker_mini')
  const telemetry = useTelemetryStore()
  await flushPromises()
  expect(telemetry.dockerCounts.runningCount).toBe(1)
  await vi.advanceTimersByTimeAsync(30_000)
  expect(telemetry.dockerCounts.runningCount).toBe(1)
  await vi.advanceTimersByTimeAsync(30_000)
  expect(telemetry.dockerCounts.runningCount).toBe(0)
})

it('renders every embedded catalog entry without duplicate headings or overflowing decorations', async () => {
  const w = card(widgetCatalog[0].type, true)
  for (const { type } of widgetCatalog) {
    await w.setProps({ type })
    expect(w.text(), type).not.toBe('')
    expect(w.find('.widget-title, .my-xs, .absolute, .h-full').exists(), type).toBe(false)
  }
})
