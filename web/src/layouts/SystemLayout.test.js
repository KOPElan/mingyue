import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { t } from '@/i18n'
import SystemLayout from './SystemLayout.vue'

enableAutoUnmount(afterEach)
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

async function render(path = '/system/features', narrow = true) {
  const media = Object.assign(new EventTarget(), { matches: narrow })
  vi.stubGlobal('matchMedia', () => media)
  vi.spyOn(apiClient, 'GET').mockResolvedValue({ data: { current_version: 'v3' } })
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: { render: () => null } }],
  })
  await router.push(path)
  const wrapper = mount(SystemLayout, {
    attachTo: document.body,
    global: { plugins: [createPinia(), router] },
  })
  await flushPromises()
  const trigger = () => wrapper.get('.system-toolbar [aria-haspopup="dialog"]')
  const sidebar = () => document.querySelector('.my-drawer')
  const open = async () => {
    trigger().element.focus()
    await trigger().trigger('click')
    await flushPromises()
  }
  const resize = async matches => {
    media.matches = matches
    media.dispatchEvent(Object.assign(new Event('change'), { matches }))
    await flushPromises()
  }
  return { wrapper, router, open, sidebar, trigger, resize }
}

it('groups the portal back link before the drawer trigger on narrow screens', async () => {
  const { wrapper, router, trigger } = await render()
  const group = wrapper.get('.system-toolbar.my-capsule-glass')
  expect(group.classes()).not.toContain('my-panel')
  const back = group.get('a')
  expect(back.attributes('aria-label')).toBe(t('layout.backHome'))
  expect(group.findAll('a, button').map(w => w.element)).toEqual([back.element, trigger().element])
  await back.trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/')
})

it('exposes all eight sections in the drawer and closes after choosing the last one', async () => {
  const { wrapper, router, open, sidebar, trigger } = await render()
  expect(trigger().text()).toBe(t('layout.navFeatures'))
  expect(sidebar()).toBeNull()
  await open()
  expect(sidebar().getAttribute('role')).toBe('dialog')
  expect(wrapper.get('main').attributes('inert')).toBeDefined()
  expect(sidebar().contains(document.activeElement)).toBe(true)
  const items = sidebar().querySelectorAll('.my-nav-item')
  expect(items).toHaveLength(8)
  items[7].click()
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/system/maintenance')
  expect(trigger().text()).toBe(t('layout.navMaintenance'))
  expect(trigger().attributes('aria-expanded')).toBe('false')
  expect(sidebar()).toBeNull()
  expect(wrapper.get('main').attributes('inert')).toBeUndefined()
  expect(document.activeElement).toBe(trigger().element)
})

it.each(['Escape', 'backdrop', 'close', 'current'])('restores focus after dismissal via %s', async method => {
  const { open, sidebar, trigger } = await render()
  await open()
  if (method === 'Escape') document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: method, bubbles: true }))
  if (method === 'backdrop') document.querySelector('.my-drawer-layer').click()
  if (method === 'close') sidebar().querySelector('button').click()
  if (method === 'current') sidebar().querySelector('[aria-current=page]').click()
  await flushPromises()
  expect(trigger().attributes('aria-expanded')).toBe('false')
  expect(document.activeElement).toBe(trigger().element)
})

it('keeps nested routes highlighted and resets an open drawer across desktop and history changes', async () => {
  const { wrapper, open, sidebar, resize, router, trigger } = await render('/system/store/demo', false)
  expect(wrapper.get('aside [aria-current=page]').text()).toBe(t('layout.navStore'))
  expect(wrapper.find('[aria-haspopup=dialog]').exists()).toBe(false)
  await resize(true)
  await open()
  await resize(false)
  expect(wrapper.find('aside #system-navigation').exists()).toBe(true)
  expect(document.querySelector('.my-drawer-layer')).toBeNull()
  expect(document.querySelectorAll('#system-navigation')).toHaveLength(1)
  await resize(true)
  expect(trigger().attributes('aria-expanded')).toBe('false')
  await open()
  await router.push('/system/account')
  await flushPromises()
  expect(sidebar()).toBeNull()
  expect(trigger().text()).toBe(t('layout.navAccount'))
})
