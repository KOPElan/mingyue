import { beforeEach, afterEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { useSessionStore } from './session'
import { useWidgetStore, type WidgetSize } from './widgets'

const alice = { id: 4, created_at: '2026-01-01', updated_at: '2026-01-01', username: 'alice', display_name: 'Alice' }
const size: WidgetSize = { width: 460.5, height: 270 }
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
  expect(widgets.stack).toEqual(['terminal', 'note:' + 'a'.repeat(32), 'approvals', 'files'])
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

it('saves size and anchor together, retaining the geometry across folding, reopening and reloading', () => {
  const { widgets } = signIn()
  widgets.add('terminal')
  widgets.add('files', '/first')
  const write = vi.spyOn(Storage.prototype, 'setItem')
  const position = { x: 60, y: 28 }
  widgets.resize('files', size, position)
  expect(write).toHaveBeenCalledOnce()
  expect(JSON.parse(write.mock.calls[0]![1])).toEqual({ id: '/first', position, size, collapsed: false })
  expect(widgets.get('terminal')?.size).toBeNull()
  widgets.fold('files')
  const restored = signIn().widgets
  expect(restored.get('files')).toMatchObject({ position, size, collapsed: true })
  restored.add('files', '/next')
  expect(restored.get('files')).toMatchObject({ target: '/next', position, size, collapsed: false })
  restored.resize('files', { width: 300, height: 240 })
  expect(restored.get('files')?.position).toEqual(position)
  restored.resize('files', null, { x: 0, y: 0 })
  expect(signIn().widgets.get('files')).toMatchObject({ position, size: null })
})

it('rejects invalid resize operations without applying a partial move or writing storage', () => {
  const { widgets } = signIn()
  widgets.add('terminal')
  widgets.resize('terminal', size)
  const write = vi.spyOn(Storage.prototype, 'setItem')
  for (const value of [0, -1, NaN, Infinity]) {
    widgets.resize('terminal', { ...size, width: value }, { x: 1, y: 2 })
    widgets.resize('terminal', { ...size, height: value }, { x: 1, y: 2 })
  }
  widgets.resize('terminal', { width: 200, height: 250 }, { x: Infinity, y: 0 })
  widgets.resize('files', size)
  expect(widgets.get('terminal')).toMatchObject({ size, position: null })
  expect(write).not.toHaveBeenCalled()
})

it('uses automatic size for legacy or invalid preferences and restores only known size fields', () => {
  localStorage.setItem('mingyue.sticky.4.2026-01-01', JSON.stringify({ id: 'a'.repeat(32), position: { x: 4, y: 5 } }))
  localStorage.setItem('mingyue.widgets.files.4.2026-01-01', '{"id":"/docs","size":{"width":"460","height":270}}')
  localStorage.setItem('mingyue.widgets.terminal.4.2026-01-01', '{"id":"","size":{"width":300,"height":0}}')
  localStorage.setItem('mingyue.widgets.approvals.4.2026-01-01', JSON.stringify({ id: '', size: { ...size, extra: 'ignored' } }))
  const { widgets } = signIn()
  expect(widgets.get('note')).toMatchObject({ position: { x: 4, y: 5 }, size: null })
  expect(widgets.get('files')?.size).toBeNull()
  expect(widgets.get('terminal')?.size).toBeNull()
  expect(widgets.get('approvals')?.size).toEqual(size)
})

it('never transfers an instance or its layout between accounts, even for a reused user ID', () => {
  const { session, widgets } = signIn()
  widgets.add('files', '/personal')
  widgets.toggleLayer('files')
  widgets.resize('files', size)
  const old = widgets.get('files')
  session.user = { ...alice, created_at: '2026-11-01' }
  expect(widgets.items).toEqual([])
  widgets.add('files', '/new')
  expect(widgets.get('files')).toMatchObject({ above: false, size: null })
  widgets.resize('files', { width: 200, height: 150 })
  session.user = null
  widgets.add('files', '/unowned')
  expect(widgets.stack).toEqual([])
  session.user = alice
  expect(widgets.get('files')).not.toBe(old)
  expect(widgets.get('files')).toMatchObject({ target: '/personal', above: true, size })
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

it('supports dragging, resizing, pinning and closing when device storage is blocked', () => {
  for (const key of ['getItem', 'setItem', 'removeItem'] as const) {
    vi.spyOn(Storage.prototype, key).mockImplementation(() => { throw new Error('blocked') })
  }
  const { widgets } = signIn()
  widgets.add('terminal')
  widgets.move('terminal', { x: 5, y: 6 })
  widgets.resize('terminal', size)
  widgets.toggleLayer('terminal')
  expect(widgets.get('terminal')).toMatchObject({ above: true, position: { x: 5, y: 6 }, size })
  widgets.close('terminal')
  expect(widgets.items).toEqual([])
})

it('keeps automatic card positions stable, reuses free corners, and cascades overflow', () => {
  const { widgets } = signIn()
  widgets.add('cpu_load')
  widgets.add('files')
  const first = widgets.placement('cpu_load')
  const second = widgets.placement('files')
  expect(first).not.toEqual(second)
  widgets.add('network_io')
  widgets.add('mem_storage')
  widgets.add('cpu_mini')
  expect(widgets.placement('cpu_mini').offset).toBeGreaterThan(0)
  widgets.close('cpu_load')
  widgets.raise('network_io')
  expect(widgets.placement('files')).toEqual(second)
  widgets.add('mem_chart')
  expect(widgets.placement('mem_chart')).toEqual(first)
})

it.each(['note', 'agent_task', 'anydrop', 'terminal'] as const)('isolates %s layouts by target and reuses the exact match', kind => {
  const { widgets } = signIn()
  const target = (id: string) => kind === 'terminal' ? 'term-' + id.repeat(32) : kind === 'note' ? id.repeat(32) : id
  const a = target('1'), b = target('2')
  widgets.add(kind, a)
  widgets.add(kind, b)
  const first = widgets.get(kind, a)
  const second = widgets.get(kind, b)
  expect(first).toBeDefined()
  expect(second).toBeDefined()
  expect(first).not.toBe(second)
  expect(widgets.placement(kind, a)).not.toEqual(widgets.placement(kind, b))
  widgets.toggleLayer(kind, a)
  widgets.move(kind, { x: 4, y: 10 }, a)
  widgets.resize(kind, size, undefined, b)
  widgets.fold(kind, b)
  widgets.fold(kind, a)
  widgets.add(kind, a)
  expect(widgets.items).toHaveLength(2)
  expect(widgets.get(kind)).toBe(first)
  expect(widgets.get(kind, a)).toMatchObject({ collapsed: false, above: true, size: null, position: { x: 4, y: 10 } })
  expect(widgets.get(kind, b)).toMatchObject({ collapsed: true, above: false, size, position: null })
  const restored = signIn().widgets
  expect(restored.get(kind, a)).toEqual(first)
  expect(restored.get(kind, b)).toEqual(second)
  restored.close(kind, b)
  expect(restored.get(kind, b)).toBeUndefined()
  expect(restored.get(kind, a)).toEqual(first)
  expect(signIn().widgets.items).toEqual([first])
  restored.close(kind, a)
  const reopened = signIn().widgets
  reopened.add(kind, a)
  expect(reopened.get(kind, a)?.above).toBe(kind !== 'terminal')
})

it('imports one legacy sticky without sharing its pin or trusting duplicate record ids', () => {
  const id = '1'.repeat(32)
  const key = 'mingyue.sticky.4.2026-01-01'
  localStorage.setItem(key, JSON.stringify({ id, position: { x: 1, y: 1 } }))
  localStorage.setItem(key + '.layer', 'pinned')
  localStorage.setItem('mingyue.widgets.anydrop.4.2026-01-01', JSON.stringify([
    null, { id: '42', text: 'secret' }, { id: '42' }, { id: '1e4' }, { id: '24' },
  ]))
  const { widgets } = signIn()
  expect(widgets.get('note', id)?.above).toBe(true)
  widgets.add('note', '2'.repeat(32))
  expect(widgets.get('note', '2'.repeat(32))?.above).toBe(false)
  expect(widgets.items.filter(w => w.kind === 'anydrop').map(w => w.target)).toEqual(['42', '24'])
  expect(widgets.get('anydrop', '42')).not.toHaveProperty('text')
})
