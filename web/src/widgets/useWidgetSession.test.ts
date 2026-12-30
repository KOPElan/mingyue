import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, disposePinia, setActivePinia } from 'pinia'
import { effectScope } from 'vue'
import { useSessionStore } from '@/stores/session'
import { useWidgetStore } from '@/stores/widgets'
import { useWidgetSession } from './useWidgetSession'

beforeEach(() => {
  localStorage.clear()
  const pinia = createPinia()
  setActivePinia(pinia)
  const session = useSessionStore()
  session.authenticated = true
  session.user = { id: 4, created_at: '2026-01-01', updated_at: '2026-01-01', username: 'alice', display_name: 'Alice' }
  return () => disposePinia(pinia)
})
afterEach(() => localStorage.clear())

it('transfers the original resource exactly once and distinguishes a restored layout from an absent window', () => {
  const hooks = { onDetach: vi.fn(), onRestore: vi.fn(), onClose: vi.fn() }
  const scope = effectScope()
  const owner = scope.run(() => useWidgetSession('terminal', hooks))!
  const resource = { id: 5 }
  expect(owner.restore()).toBeUndefined()
  expect(owner.detach(resource)).toBe(true)
  expect(owner.detach({ id: 6 })).toBe(false)
  expect(hooks.onDetach).toHaveBeenCalledExactlyOnceWith(resource)
  expect(owner.restore()).toBe(resource)
  expect(hooks.onRestore).toHaveBeenCalledExactlyOnceWith(resource)
  useWidgetStore().add('terminal')
  expect(owner.restore()).toBeNull()
  expect(hooks.onRestore).toHaveBeenCalledOnce()
  scope.stop()
  expect(hooks.onClose).not.toHaveBeenCalled()
})

it('releases owned resources on close, sign-out or scope disposal, without double disposal', () => {
  const onClose = vi.fn()
  const scope = effectScope()
  const owner = scope.run(() => useWidgetSession('terminal', { onClose }))!
  owner.detach({ id: 1 })
  useWidgetStore().close('terminal')
  expect(onClose).toHaveBeenCalledTimes(1)
  owner.detach({ id: 2 })
  useSessionStore().authenticated = false
  expect(onClose).toHaveBeenCalledTimes(2)
  expect(owner.detach({ id: 3 })).toBe(false)
  useSessionStore().authenticated = true
  owner.detach({ id: 4 })
  scope.stop()
  expect(onClose.mock.calls.map(([value]) => value.id)).toEqual([1, 2, 4])
})

it('keeps ownership and queued returns separate by target, including the legacy empty target', () => {
  const onClose = vi.fn()
  const scope = effectScope()
  const owner = scope.run(() => useWidgetSession('terminal', { onClose }))!
  const first = 'term-' + '1'.repeat(32)
  const second = 'term-' + '2'.repeat(32)
  const a = { id: 1 }, b = { id: 2 }
  const widgets = useWidgetStore()
  widgets.add('terminal', '')
  expect(owner.detach(a, first)).toBe(true)
  expect(owner.detach(b, second)).toBe(true)
  expect(owner.detach({ id: 3 }, first)).toBe(false)
  expect(owner.requestReturn('missing')).toBe(false)
  for (const target of ['', first, first, second]) expect(owner.requestReturn(target)).toBe(true)
  expect(owner.returns.value).toEqual(['', first, second])
  widgets.close('terminal', second)
  expect(onClose).toHaveBeenCalledExactlyOnceWith(b)
  expect(owner.returns.value).toEqual(['', first])
  expect(owner.restore('')).toBeNull()
  expect(owner.restore(first)).toBe(a)
  expect(owner.returns.value).toEqual([])
  scope.stop()
  expect(onClose).toHaveBeenCalledTimes(1)
})
