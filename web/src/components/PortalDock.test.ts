import { enableAutoUnmount, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { PortalApp } from '@/api/client'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import AppWindowModal from './AppWindowModal.vue'
import PortalDock from './PortalDock.vue'

vi.mock('@/utils/coreApps', async (importOriginal) => {
  const original = await importOriginal<typeof import('@/utils/coreApps')>()
  return {
    ...original,
    getCoreApp(path: string | null) {
      const app = original.getCoreApp(path)
      return app && { ...app, component: { render: () => null } }
    },
  }
})

enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.stubGlobal('innerWidth', 540)
  setActivePinia(createPinia())
})
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
  document.body.replaceChildren()
})

async function setup(path = '/apps/docker', mobile = false) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [{ path: '/:pathMatch(.*)*', component: {} }],
  })
  await router.push(path)
  const portal = usePortalStore()
  portal.isMobile = mobile
  portal.apps = Array.from({ length: 10 }, (_, id) => ({
    id, title: 'App ' + id, url: '/apps/disks', is_dock: true, dock_order: id,
  } as PortalApp))
  const wrapper = mount(PortalDock, {
    attachTo: document.body,
    global: {
      plugins: [router],
      directives: { 'my-glass': {} },
      stubs: { AppIcon: true },
    },
  })
  const nav = wrapper.get('nav')
  const root = nav.element.closest('.portal-dock')!
  const visible = () => root.classList.contains('opacity-100')
  const hover = async () => {
    wrapper.get('.my-dock-reveal-bar').element.parentElement!.dispatchEvent(new MouseEvent('mouseenter'))
    await nextTick()
    root.dispatchEvent(new MouseEvent('mouseenter'))
    await nextTick()
  }
  const leave = () => root.dispatchEvent(new MouseEvent('mouseleave'))
  const more = () => wrapper.get('button[aria-haspopup="menu"]')
  const menu = () => document.querySelector('.my-popover button')
  return { portal, router, wrapper, nav, root, visible, hover, leave, more, menu }
}

async function tick(ms: number) {
  vi.advanceTimersByTime(ms)
  await nextTick()
}

describe('AppWindowModal', () => {
  it('reclaims space for a hidden Dock without resizing on hover or changing maximized windows', async () => {
    const { portal, router, hover } = await setup('/')
    mount(AppWindowModal, { global: { plugins: [router], stubs: { AppIcon: true } } })
    portal.openModalApp('/apps/docker')
    await nextTick()
    const shell = document.querySelector<HTMLElement>('.my-window-shell')!
    const normal = shell.style.minHeight
    expect(shell.parentElement!.style.paddingBottom).toBe('5.5rem')
    portal.settings.dock_auto_hide = true
    await nextTick()
    expect(shell.style.minHeight).toContain('--app-window-height')
    await hover()
    expect(shell.parentElement!.style.paddingBottom).toContain('--app-dock-inset')
    portal.modalMaximized = true
    await nextTick()
    expect(shell.style.minHeight).toBe(normal)
    expect(shell.parentElement!.style.paddingBottom).toBe('0.875rem')
    portal.modalMaximized = false
    portal.customizeMode = true
    await nextTick()
    expect(shell.style.minHeight).toBe(normal)
  })

  it('keeps terminal Escape, limits backdrop dismissal to All Apps and restores Files paths', async () => {
    const { portal, router } = await setup('/')
    mount(AppWindowModal, { global: { plugins: [router], stubs: { AppIcon: true } } })
    portal.openModalApp('/apps/terminal')
    await nextTick()
    const shell = document.querySelector('.my-window-shell')!
    expect(shell.getAttribute('aria-label')).toBe(shell.querySelector('h2')!.textContent)
    expect(shell.querySelector('header button:last-child')!.getAttribute('title')).toBe(t('window.close'))
    shell.parentElement!.click()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(portal.activeModalAppPath).toBe('/apps/terminal')
    portal.openModalApp('/apps/all')
    await nextTick()
    shell.parentElement!.click()
    expect(portal.activeModalAppPath).toBeNull()
    portal.openModalApp('/apps/files')
    portal.lastOpenedFilesDir = '/data/项目'
    await nextTick()
    shell.querySelector<HTMLButtonElement>('header button')!.click()
    await vi.waitFor(() => expect(router.currentRoute.value.query.path).toBe('/data/项目'))
    expect(router.currentRoute.value.path).toBe('/apps/files')
  })
})

describe('PortalDock auto-hide', () => {
  it('uses framework items for launches and separates editing controls from launch buttons', async () => {
    const { portal, nav } = await setup('/')
    const launch = vi.spyOn(portal, 'launchApp').mockImplementation(() => {})
    await nav.findAll('button.my-dock-item')[2]!.trigger('click')
    expect(launch.mock.calls[0]?.[0].id).toBe(0)
    portal.customizeMode = true
    await nextTick()
    const unpin = vi.spyOn(portal, 'unpinFromDock').mockImplementation(async app => app)
    const remove = nav.get('button[draggable] + button')
    await remove.trigger('click')
    expect(unpin.mock.calls[0]?.[0].id).toBe(0)
    expect(launch).toHaveBeenCalledTimes(1)
  })

  it('unpins from overflow without launching the app or leaving the menu open', async () => {
    const { portal, more, menu } = await setup('/')
    const launch = vi.spyOn(portal, 'launchApp').mockImplementation(() => {})
    const unpin = vi.spyOn(portal, 'unpinFromDock').mockImplementation(async app => app)
    portal.customizeMode = true
    await nextTick()
    await more().trigger('click')
    const remove = document.querySelector<HTMLButtonElement>('[role=menu] button[aria-label]')!
    await tick(1)
    remove.click()
    await nextTick()
    expect(launch).not.toHaveBeenCalled()
    expect(unpin).toHaveBeenCalledTimes(1)
    expect(menu()).toBeNull()
  })

  it('rolls back a failed reorder even after dragend clears transient state', async () => {
    const { portal, nav } = await setup('/')
    portal.customizeMode = true
    await nextTick()
    vi.spyOn(portal, 'reorderApps').mockRejectedValue(new Error('offline'))
    const [first, second] = nav.findAll('button[draggable]')
    await first!.trigger('dragstart')
    await second!.trigger('dragover')
    expect(portal.dockApps[0]?.id).toBe(1)
    await first!.trigger('dragend', { clientX: 0, clientY: 0 })
    await nextTick()
    expect(portal.dockApps[0]?.id).toBe(0)
  })

  it('tracks routes, maximization, restoration and user preference', async () => {
    const { portal, router, visible, hover } = await setup('/')
    expect(visible()).toBe(true)
    portal.openModalApp('/apps/docker')
    portal.modalMaximized = true
    await nextTick()
    expect(visible()).toBe(false)
    await hover()
    portal.modalMaximized = false
    await nextTick()
    expect(visible()).toBe(true)
    portal.modalMaximized = true
    await nextTick()
    expect(visible()).toBe(false)
    portal.openModalApp('/apps/disks')
    await nextTick()
    expect(portal.modalMaximized).toBe(false)
    expect(visible()).toBe(true)
    portal.closeModalApp()
    await router.push('/apps/files')
    expect(visible()).toBe(false)
    await router.push('/')
    expect(visible()).toBe(true)
    portal.settings.dock_auto_hide = true
    await nextTick()
    expect(visible()).toBe(false)
  })

  it.each(['outside', 'Escape', 'resize', 'launch'])('restarts 480ms after menu close via %s', async (how) => {
    const { hover, leave, more, menu, visible } = await setup()
    await hover()
    await more().trigger('click')
    leave()
    await tick(800)
    expect(menu()).not.toBeNull()
    expect(visible()).toBe(true)
    if (how === 'outside') document.body.dispatchEvent(new MouseEvent('mousedown', { bubbles: true }))
    if (how === 'Escape') window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    if (how === 'resize') {
      window.innerWidth = 1800
      window.dispatchEvent(new Event('resize'))
    }
    if (how === 'launch') (menu() as HTMLButtonElement).click()
    await nextTick()
    expect(menu()).toBeNull()
    await tick(479)
    expect(visible()).toBe(true)
    await tick(1)
    expect(visible()).toBe(false)
  })

  it('cancels pending hide when opening the menu and stays up while hovered', async () => {
    const { hover, leave, more, menu, visible, root } = await setup()
    await hover()
    leave()
    await tick(300)
    await more().trigger('click')
    await tick(600)
    expect(visible()).toBe(true)
    root.dispatchEvent(new MouseEvent('mouseenter'))
    await more().trigger('click')
    expect(menu()).toBeNull()
    await tick(600)
    expect(visible()).toBe(true)
    leave()
    await tick(480)
    expect(visible()).toBe(false)
  })

  it('closes only the menu on Escape and clears the popup on maximization', async () => {
    const { portal, router, more, menu, visible } = await setup('/')
    mount(AppWindowModal, {
      global: {
        plugins: [router],
        directives: { 'my-glass': {} },
        stubs: { AppIcon: true },
      },
    })
    portal.openModalApp('/apps/docker')
    await more().trigger('click')
    const item = menu() as HTMLButtonElement
    item.focus()
    item.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await nextTick()
    expect(menu()).toBeNull()
    expect(portal.activeModalAppPath).toBe('/apps/docker')
    expect(document.activeElement).toBe(more().element)
    await more().trigger('click')
    document.querySelector<HTMLButtonElement>('.my-window-shell header button:nth-of-type(2)')!.click()
    await nextTick()
    expect(portal.modalMaximized).toBe(true)
    expect(visible()).toBe(false)
    expect(menu()).toBeNull()
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(portal.activeModalAppPath).toBeNull()
    expect(portal.modalMaximized).toBe(false)
  })

  it('excludes hidden controls, supports keyboard reveal and waits for focus to leave', async () => {
    const { wrapper, root, nav, visible, leave } = await setup()
    expect(root.hasAttribute('inert')).toBe(true)
    await wrapper.get('button[aria-label]:has(.my-dock-reveal-bar)').trigger('click')
    await nextTick()
    expect(root.hasAttribute('inert')).toBe(false)
    expect(document.activeElement).toBe(nav.get('button').element)
    leave()
    await tick(800)
    expect(visible()).toBe(true)
    nav.get('button').element.blur()
    await tick(480)
    expect(root.hasAttribute('inert')).toBe(true)
  })

  it('cancels scheduled work on re-entry and unmount', async () => {
    const { hover, leave, root, wrapper, visible } = await setup()
    await hover()
    leave()
    await tick(479)
    root.dispatchEvent(new MouseEvent('mouseenter'))
    await tick(600)
    expect(visible()).toBe(true)
    const baseline = vi.getTimerCount()
    leave()
    expect(vi.getTimerCount()).toBe(baseline + 1)
    wrapper.unmount()
    expect(vi.getTimerCount()).toBe(baseline)
  })

  it('keeps the Dock visible during drag, then hides after drag end outside', async () => {
    const { portal, nav, hover, leave, visible } = await setup()
    await hover()
    portal.customizeMode = true
    await nextTick()
    const item = nav.get('button[draggable="true"]')
    await item.trigger('dragstart')
    leave()
    portal.customizeMode = false
    await tick(800)
    expect(visible()).toBe(true)
    await item.trigger('dragend', { clientX: 0, clientY: 0 })
    await tick(479)
    expect(visible()).toBe(true)
    await tick(1)
    expect(visible()).toBe(false)
  })

  it('cancels a desktop timer when switching to touch on a fullscreen route', async () => {
    const { portal, hover, leave, wrapper, visible } = await setup()
    portal.settings.dock_auto_hide = true
    await nextTick()
    await hover()
    leave()
    await tick(300)
    portal.isMobile = true
    await nextTick()
    expect(visible()).toBe(false)
    await wrapper.get('button.fixed').trigger('click')
    await tick(800)
    expect(visible()).toBe(true)
  })

  it('returns keyboard focus to the mobile trigger on Escape', async () => {
    const { wrapper, nav, visible } = await setup('/', true)
    await wrapper.get('.mobile-dock-trigger').trigger('click')
    await nextTick()
    expect(visible()).toBe(true)
    await nav.get('button').trigger('keydown', { key: 'Escape' })
    await nextTick()
    expect(visible()).toBe(false)
    expect(document.activeElement).toBe(wrapper.get('.mobile-dock-trigger').element)
  })

  it('keeps touch expansion until backdrop click or navigation, even after menu close', async () => {
    const { wrapper, router, visible, more, menu, leave } = await setup('/', true)
    const expand = () => wrapper.get('button.fixed').trigger('click')
    await expand()
    await more().trigger('click')
    await more().trigger('click')
    leave()
    await tick(1000)
    expect(visible()).toBe(true)
    await wrapper.get('.inset-0').trigger('click')
    expect(visible()).toBe(false)
    await expand()
    await more().trigger('click')
    await router.push('/apps/files')
    await nextTick()
    expect(visible()).toBe(false)
    expect(menu()).toBeNull()
  })
})
