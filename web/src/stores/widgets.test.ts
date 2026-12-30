import { beforeEach, afterEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useSessionStore } from './session'
import { useWidgetStore } from './widgets'

const alice = { id: 4, created_at: '2026-01-01', updated_at: '2026-01-01', username: 'alice', display_name: 'Alice' }
function signIn() {
  setActivePinia(createPinia())
  const session = useSessionStore()
  session.user = alice
  return { session, widgets: useWidgetStore() }
}

beforeEach(() => localStorage.clear())
afterEach(() => {
  vi.restoreAllMocks()
  localStorage.clear()
})

it('restores each layout, raises existing widgets and leaves the other types independent', () => {
  const { widgets } = signIn()
  widgets.add('files', '/first')
  widgets.add('terminal')
  widgets.add('note', 'a'.repeat(32))
  widgets.add('approvals')
  widgets.move('files', { x: 100, y: 50 })
  widgets.fold('files')
  widgets.fold('terminal')
  widgets.toggleLayer('approvals')
  const first = widgets.get('files')
  widgets.add('files', '/next')
  expect(widgets.get('files')).toBe(first)
  expect(first).toMatchObject({ position: { x: 100, y: 50 }, target: '/next', collapsed: false, above: false })
  expect(widgets.stack).toEqual(['terminal', 'note', 'approvals', 'files'])
  widgets.setTarget('files', '/next/sub')
  const restored = signIn().widgets
  expect(restored.items).toHaveLength(4)
  expect(restored.get('files')).toMatchObject({ position: { x: 100, y: 50 }, target: '/next/sub' })
  expect(restored.get('terminal')).toMatchObject({ collapsed: true, above: false })
  expect(restored.get('approvals')).toMatchObject({ collapsed: false, above: true, position: null })
  restored.close('files')
  expect(restored.items.map(i => i.kind)).toEqual(['note', 'approvals', 'terminal'])
  expect(signIn().widgets.get('files')).toBeUndefined()
})

it('never transfers an instance or its layer between accounts, even for a reused user ID', () => {
  const { session, widgets } = signIn()
  widgets.add('files', '/personal')
  widgets.toggleLayer('files')
  const old = widgets.get('files')
  session.user = { ...alice, created_at: '2026-11-01' }
  expect(widgets.items).toEqual([])
  widgets.add('files', '/new')
  expect(widgets.get('files')?.above).toBe(false)
  session.user = null
  widgets.add('files', '/unowned')
  expect(widgets.stack).toEqual([])
  session.user = alice
  expect(widgets.get('files')).not.toBe(old)
  expect(widgets.get('files')).toMatchObject({ target: '/personal', above: true })
})

it('restores only allowlisted targets and ignores corrupt entries without losing valid widgets', () => {
  localStorage.setItem('mingyue.sticky.4.2026-01-01', '{')
  localStorage.setItem('mingyue.widgets.files.4.2026-01-01', '{"id":"/docs","position":{"x":"bad","y":10}}')
  localStorage.setItem('mingyue.widgets.terminal.4.2026-01-01', '{"id":"old-ticket"}')
  localStorage.setItem('mingyue.widgets.approvals.4.2026-01-01', '{"id":"","task":"sensitive"}')
  const { widgets } = signIn()
  expect(widgets.items.map(i => i.kind)).toEqual(['approvals', 'files'])
  expect(widgets.get('files')?.position).toBeNull()
  expect(widgets.get('approvals')).not.toHaveProperty('task')
  widgets.setTarget('files', '../bad')
  widgets.add('terminal', 'old-ticket')
  widgets.add('note', 'bad')
  expect(widgets.items).toHaveLength(2)
  expect(widgets.get('files')?.target).toBe('/docs')
})

it('supports dragging, pinning and closing when device storage is blocked', () => {
  for (const key of ['getItem', 'setItem', 'removeItem'] as const) {
    vi.spyOn(Storage.prototype, key).mockImplementation(() => { throw new Error('blocked') })
  }
  const { widgets } = signIn()
  widgets.add('terminal')
  widgets.move('terminal', { x: 5, y: 6 })
  widgets.toggleLayer('terminal')
  expect(widgets.get('terminal')).toMatchObject({ above: true, position: { x: 5, y: 6 } })
  widgets.close('terminal')
  expect(widgets.items).toEqual([])
})
