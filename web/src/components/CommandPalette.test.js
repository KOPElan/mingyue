import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { applyLocaleToDOM, t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useAgentTask } from '@/stores/agentTask'
import CommandPalette from './CommandPalette.vue'

enableAutoUnmount(afterEach)
let portal, router, post, wrapper
const note = { kind: 'note', id: 'a'.repeat(32), title: 'A note', snippet: 'moonbean notes', archived: true }
const project = { kind: 'agent_project', id: '17', title: 'MoonBean', snippet: 'Product' }
const task = { kind: 'agent_task', id: '41', title: 'Publish docs', snippet: 'MoonBean SDK', project: 'MoonBean' }
const data = (...items) => ({ data: { items, agents_enabled: true } })
const input = () => document.querySelector('input[role=combobox]')
const options = () => [...document.querySelectorAll('[role=option]')]
const find = text => options().find(el => el.textContent.includes(text))
const text = () => options().map(el => el.textContent).join(' ')
const settle = async () => { await vi.advanceTimersByTimeAsync(200); await flushPromises() }
async function key(key, extra = {}) {
  const target = input() ?? window
  target.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true, ...extra }))
  await flushPromises()
}
async function search(q) {
  input().value = q
  input().dispatchEvent(new Event('input', { bubbles: true }))
  await flushPromises()
}

beforeEach(async () => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
  setActivePinia(createPinia())
  applyLocaleToDOM('zh-CN')
  useSessionStore().$patch({ authenticated: true, user: { id: 17 } })
  router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push('/')
  portal = usePortalStore()
  portal.apps = [{ id: 1, title: '备忘录', url: '/apps/notes', category: 'Core', subtitle: '' }]
  post = vi.spyOn(apiClient, 'POST').mockResolvedValue(data())
  wrapper = mount(CommandPalette, { attachTo: document.body, global: { plugins: [router] } })
  await key('k', { ctrlKey: true })
})
afterEach(() => { vi.restoreAllMocks(); vi.useRealTimers() })

it('retains keyboard focus, all settings and quick actions while idle, including in other locales', async () => {
  expect(document.activeElement).toBe(input())
  expect(options().slice(0, 4).map(el => el.textContent)).toEqual([
    t('notes.new'), t('palette.newTask'), t('palette.openTerminal'), t('palette.openFiles'),
  ])
  expect(document.querySelector('[role=group][aria-label="系统设置"]').querySelectorAll('[role=option]')).toHaveLength(8)
  await key('ArrowUp')
  expect(document.getElementById(input().getAttribute('aria-activedescendant')).textContent).toContain(t('layout.navMaintenance'))
  await key('Enter')
  expect(router.currentRoute.value.path).toBe('/system/maintenance')
  await key('K', { metaKey: true })
  applyLocaleToDOM('en-US')
  await search('open terminal')
  expect(options()).toHaveLength(1)
  await key('Enter')
  expect(portal.activeModalAppPath).toBe('/apps/terminal')
  await key('k', { ctrlKey: true })
  await key('Escape')
  expect(portal.paletteOpen).toBe(false)
  expect(portal.activeModalAppPath).toBe('/apps/terminal')
  expect(post).not.toHaveBeenCalled()
})

it('opens an empty note or Agent delegation form only after selection and does not submit', async () => {
  await key('Enter', { isComposing: true })
  expect(portal.activeModalAppPath).toBeNull()
  await key('Enter')
  expect(portal.modalAppRequest).toEqual({ new: '1' })
  await key('k', { metaKey: true })
  await key('ArrowDown')
  await key('Enter')
  expect(useAgentTask().prefill).toEqual({ title: '', content: '', source: undefined })
  expect(post).not.toHaveBeenCalled()
})

it('keeps app launches local, shows slow-record status and offers retry without retyping', async () => {
  post.mockRejectedValueOnce(new Error('offline'))
  await search('终端')
  expect(find('打开终端')).toBeDefined()
  expect(document.body.textContent).toContain(t('palette.loading'))
  await settle()
  expect(document.body.textContent).toContain(t('palette.failed'))
  document.querySelector('[role=status] button').click()
  await settle()
  expect(post).toHaveBeenCalledTimes(2)
  expect(document.body.textContent).not.toContain(t('palette.failed'))
  expect(input().value).toBe('终端')
  expect(document.activeElement).toBe(input())
})

it.each([[note, 'note', '/apps/notes'], [project, 'project', '/apps/agents'], [task, 'task', '/apps/agents']])(
  'opens only a known target from its result group (%s)', async (item, param, path) => {
    post.mockResolvedValue(data(note, project, task, { ...task, id: '5&project=9' }, { ...project, kind: 'untrusted' }))
    await search('  moonbean  ')
    await settle()
    expect(post).toHaveBeenCalledWith('/api/v1/search', expect.objectContaining({ body: { query: 'moonbean' }, cache: 'no-store' }))
    expect(options()).toHaveLength(3)
    expect(document.querySelectorAll('[role=group]')).toHaveLength(3)
    expect(find(note.title).textContent).toContain(t('notes.archived'))
    expect(find(task.title).textContent).toContain('MoonBean SDK')
    find(item.title).click()
    await flushPromises()
    expect(portal.activeModalAppPath).toBe(path)
    expect(portal.modalAppRequest).toEqual({ [param]: item.id })
    expect(portal.paletteOpen).toBe(false)
  },
)

it('debounces, aborts and discards late responses even when a provider ignores cancellation', async () => {
  let resolve
  post.mockReturnValueOnce(new Promise(r => { resolve = r })).mockResolvedValueOnce(data(task))
  await search('moon')
  await search('moonbean')
  await settle()
  expect(post).toHaveBeenCalledTimes(1)
  await search('docs')
  expect(post.mock.calls[0][1].signal.aborted).toBe(true)
  await settle()
  resolve(data(note))
  await flushPromises()
  expect(text()).toContain(task.title)
  expect(text()).not.toContain(note.title)
  useTelemetryStore().featuresTick++
  await flushPromises()
  expect(text()).not.toContain(task.title)
  post.mockResolvedValueOnce({ data: { items: [task], agents_enabled: false } })
  await settle()
  expect(text()).not.toContain(task.title)
  await search('x'.repeat(65))
  expect(document.body.textContent).toContain(t('palette.tooLong'))
  await settle()
  expect(post).toHaveBeenCalledTimes(3)
})

it('clears the query and private results on close, unmount and account switch', async () => {
  post.mockResolvedValue(data(note))
  await search('moonbean')
  await settle()
  expect(text()).toContain(note.title)
  await key('k', { metaKey: true })
  expect(input()).toBeNull()
  await key('k', { metaKey: true })
  expect(input().value).toBe('')
  expect(text()).not.toContain(note.title)
  await search('private')
  useSessionStore().user = { id: 51 }
  await settle()
  expect(post).toHaveBeenCalledTimes(1)
  expect(portal.paletteOpen).toBe(false)
  wrapper.unmount()
  await key('k', { ctrlKey: true })
  expect(portal.paletteOpen).toBe(false)
})

it('renders matching snippets as plain text, never HTML or regular expressions', async () => {
  post.mockResolvedValue(data({ ...note, snippet: '<img src="private"> [Moon] *' }))
  await search('[moon]')
  await settle()
  expect(find(note.title).querySelector('img')).toBeNull()
  expect(find(note.title).querySelector('mark').textContent).toBe('[Moon]')
})

it('opens the exact application match instead of starting a blank note', async () => {
  await search(t('app.notes.title'))
  expect(options()[0].textContent).toContain(t('app.notes.title'))
  await key('Enter')
  expect(portal.activeModalAppPath).toBe('/apps/notes')
  expect(portal.modalAppRequest).toEqual({})
})
