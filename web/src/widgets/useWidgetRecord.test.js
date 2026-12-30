import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { reactive } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetRecord } from './useWidgetRecord'

enableAutoUnmount(afterEach)
let session, widget, telemetry, router
beforeEach(async () => {
  setActivePinia(createPinia())
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  session = useSessionStore()
  session.user = { id: 7, created_at: 'now' }
  session.authenticated = true
  telemetry = useTelemetryStore()
  telemetry.sseConnected = true
  widget = reactive({ kind: 'anydrop', target: '1', above: false, collapsed: false })
  router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/')
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.useRealTimers()
})

function setup(load) {
  const reset = vi.fn()
  const w = mount({
    setup: () => useWidgetRecord({
      widget: () => widget, load, reset, tick: () => telemetry.anydropTick, invalidate: () => telemetry.featuresTick,
    }),
    template: '<div/>',
  }, { global: { plugins: [router] } })
  return { w, state: w.vm, reset }
}

it('cancels previous requests and clears content when the target, access or account changes', async () => {
  let release
  const load = vi.fn(async id => id).mockImplementationOnce(() => new Promise(resolve => { release = resolve }))
  const { state, reset } = setup(load)
  widget.target = '2'
  expect(load.mock.calls[0][1].aborted).toBe(true)
  await flushPromises()
  expect(state.data).toBe(2)
  release(1)
  await flushPromises()
  expect(state.data).toBe(2)
  load.mockRejectedValueOnce(new Error())
  telemetry.featuresTick++
  expect(state.data).toBeUndefined()
  await flushPromises()
  expect(state.failed).toBe(true)
  await state.refresh()
  expect(state.data).toBe(2)
  session.user = { id: 8, created_at: 'now' }
  expect(state.data).toBeUndefined()
  expect(state.active).toBe(false)
  expect(reset).toHaveBeenCalled()
  await state.refresh()
  expect(load).toHaveBeenCalledTimes(4)
})

it('deduplicates SSE bursts and suspends hidden and folded widgets until visible again', async () => {
  const load = vi.fn(async id => id)
  const { state, w } = setup(load)
  await flushPromises()
  telemetry.anydropTick++
  await vi.advanceTimersByTimeAsync(10)
  telemetry.anydropTick++
  await vi.advanceTimersByTimeAsync(200)
  expect(load).toHaveBeenCalledTimes(2)
  widget.collapsed = true
  telemetry.sseConnected = false
  telemetry.anydropTick++
  await vi.advanceTimersByTimeAsync(35000)
  expect(load).toHaveBeenCalledTimes(2)
  widget.collapsed = false
  await flushPromises()
  await vi.advanceTimersByTimeAsync(30000)
  expect(load).toHaveBeenCalledTimes(4)
  await router.push('/apps/files')
  expect(state.active).toBe(false)
  widget.above = true
  expect(state.active).toBe(true)
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(true)
  document.dispatchEvent(new Event('visibilitychange'))
  expect(load.mock.calls.at(-1)[1].aborted).toBe(true)
  expect(state.active).toBe(false)
  w.unmount()
  await vi.advanceTimersByTimeAsync(30000)
  expect(load).toHaveBeenCalledTimes(5)
})
