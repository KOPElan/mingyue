import { createPinia, setActivePinia } from 'pinia'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import AppWindowModal from '@/components/AppWindowModal.vue'
import { usePortalStore } from '@/stores/portal'
import { parseAppTarget, useAppNavigation, useAppRecord } from './useAppNavigation'

enableAutoUnmount(afterEach)
beforeEach(() => { setActivePinia(createPinia()) })

const note = '0123456789abcdef'.repeat(2)

it('allows registered applications and exact record links only', () => {
  expect(parseAppTarget('/workspace/storage')).toEqual({ path: '/apps/disks', query: {} })
  expect(parseAppTarget('/apps/anydrop?topic=7')).toEqual({ path: '/apps/anydrop', query: { topic: '7' } })
  expect(parseAppTarget('/apps/agents?project=24')).toEqual({ path: '/apps/agents', query: { project: '24' } })
  expect(parseAppTarget('/apps/agents?task=7')).toEqual({ path: '/apps/agents', query: { task: '7' } })
  expect(parseAppTarget('/apps/notes?note=' + note)).toEqual({ path: '/apps/notes', query: { note } })
  expect(parseAppTarget('/apps/notes?new=1')).toEqual({ path: '/apps/notes', query: { new: '1' } })
  for (const link of [
    '/apps/agents?project=7&__proto__=1', '/apps/notes?new=1 ', '/apps/notes?new=1&__proto__=x',
    '/apps/agents?project=7&task=3', '/apps/agents?project=7&project=9', '/apps/agents?project=01',
    '/apps/agents?project=0', '/apps/agents?project=-1', '/apps/agents?project=9007199254740992',
    '/apps/agents?project=1&new=1', '/apps/notes?new=true', '/apps/notes?new=0', '/apps/notes?new=01',
    '/apps/notes?new=1&new=1', '/apps/notes?note=' + note + '&new=1', '/apps/notes?note=' + note + '&note=' + note,
    '/apps/notes?note=' + note.toUpperCase(), '/apps/notes?note=' + note.slice(1), '/apps/notes?note=1',
    '/apps/notes?note=' + note + '0', '/apps/notes?note=' + 'g'.repeat(32), '/apps/notes?new=1&title=x',
    'https://example.com/apps/agents', '//example.com/apps/agents', '/\\example.com', '/apps/../apps/agents',
    '/apps/unknown', '/system/account', '/apps/agents?task=2&task=3', '/apps/agents?task=1e4',
    '/apps/agents?task=9007199254740992', '/apps/agents?task=0', '/apps/anydrop?message=2',
    '/apps/anydrop?topic=1&message=-2', '/apps/anydrop?topic=1&redirect=//example.com', '/apps/docker?task=2',
  ]) expect(parseAppTarget(link), link).toBeNull()
})

async function setup(path = '/', modal = true, app = '/apps/anydrop') {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:all(.*)*', component: {} }] })
  await router.push(path)
  const changed = vi.fn()
  const global = { plugins: [router] }
  let nav!: ReturnType<typeof useAppNavigation> & ReturnType<typeof useAppRecord>
  mount({
    setup() {
      nav = { ...useAppNavigation(), ...useAppRecord(app, changed) }
    },
    render: () => null,
  }, { global: { ...global, provide: { inAppModal: modal } } })
  const window = mount(AppWindowModal, { shallow: true, global })
  return { window, router, changed, nav, portal: usePortalStore() }
}

it.each(['fullscreen', 'resize'])('keeps the latest record when a window goes to a page via %s', async (mode) => {
  const { window, router, changed, nav, portal } = await setup()
  expect(nav.openAppTarget('/apps/anydrop?topic=1&message=9')).toBe(true)
  await flushPromises()
  expect(portal.activeModalAppPath).toBe('/apps/anydrop')
  expect(nav.readRecord()).toEqual({ topic: '1', message: '9' })
  nav.openAppTarget('/apps/anydrop?topic=2&message=10')
  await flushPromises()
  expect(changed).toHaveBeenCalledTimes(2)
  expect(nav.readRecord()).toEqual({ topic: '2', message: '10' })
  nav.syncModalRecord({ topic: '3', message: '23' })
  if (mode === 'resize') portal.isMobile = true
  else window.getComponent({ name: 'MyWindowModal' }).vm.$emit('fullscreen')
  await flushPromises()
  expect(portal.activeModalAppPath).toBeNull()
  expect(router.currentRoute.value.fullPath).toBe('/apps/anydrop?topic=3&message=23')
  portal.openModalApp('/apps/agents')
  expect(portal.modalAppQuery).toEqual({})
})

it.each(['mobile', 'fullscreen', 'page'])('uses page navigation for %s and accepts repeated requests', async (mode) => {
  const { nav, router, portal, changed } = await setup(mode === 'page' ? '/apps/notes' : '/', false)
  portal.isMobile = mode === 'mobile'
  if (mode === 'fullscreen') portal.settings.app_launch_mode = 'fullscreen'
  const link = '/apps/anydrop?topic=2&message=10'
  nav.openAppTarget(link)
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe(link)
  nav.openAppTarget(link)
  await flushPromises()
  expect(changed).toHaveBeenCalledTimes(2)
  expect(nav.openAppTarget('//example.com')).toBe(false)
  expect(router.currentRoute.value.fullPath).toBe(link)
})

it.each([
  ['/apps/agents', 'project=2', 'project=5'],
  ['/apps/notes', 'new=1', 'note=' + note],
])('uses the current %s selection on fullscreen, even after repeated requests', async (app, query, selection) => {
  const { window, router, nav, changed } = await setup('/', true, app)
  const link = app + '?' + query
  for (let i = 0; i < 2; i++) {
    expect(nav.openAppTarget(link)).toBe(true)
    await flushPromises()
    expect(nav.readRecord()).toEqual(Object.fromEntries(new URLSearchParams(query)))
  }
  expect(changed).toHaveBeenCalledTimes(2)
  nav.syncModalRecord(Object.fromEntries(new URLSearchParams(selection)))
  window.getComponent({ name: 'MyWindowModal' }).vm.$emit('fullscreen')
  await flushPromises()
  expect(router.currentRoute.value.fullPath).toBe(app + '?' + selection)
})

it.each([
  ['/apps/notes', '?new=1&note=' + note],
  ['/apps/agents', '?project=2&task=3'],
])('rejects ambiguous %s page loads before dispatch', async (app, query) => {
  const { nav } = await setup(app + query, false, app)
  expect(nav.readRecord()).toBeNull()
})
