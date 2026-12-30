import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, disposePinia, setActivePinia } from 'pinia'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { DOMWrapper, enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import PortalWidgetCard from '@/components/PortalWidgetCard.vue'
import { t } from '@/i18n'
import { usePortalStore } from '@/stores/portal'
import { useSessionStore } from '@/stores/session'
import { useTelemetryStore } from '@/stores/telemetry'
import { useWidgetStore } from '@/stores/widgets'
import { portalLayers } from '@/utils/portalLayers'
import WidgetHost from './WidgetHost.vue'

enableAutoUnmount(afterEach)
let pinia, widgets, router
beforeEach(async () => {
  localStorage.clear()
  vi.stubGlobal('ResizeObserver', class {
    observe() {}
    disconnect() {}
  })
  pinia = createPinia()
  setActivePinia(pinia)
  const session = useSessionStore()
  session.user = { id: 7, created_at: 'test' }
  session.authenticated = true
  widgets = useWidgetStore()
  router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', name: 'portal-home', component: {} },
    { path: '/apps/ops', component: {} },
  ] })
  await router.push('/')
})
afterEach(() => {
  disposePinia(pinia)
  vi.unstubAllGlobals()
  localStorage.clear()
})

async function renderHost() {
  const host = mount(WidgetHost, { global: { plugins: [pinia, router] } })
  await vi.dynamicImportSettled()
  await flushPromises()
  return host
}

it('embeds the registered CPU card and opens Operations as a window or a full page', async () => {
  const portal = usePortalStore()
  portal.isMobile = false
  useTelemetryStore().snapshot = { cpu_percent: 37.4, cpu_cores: 6 }
  widgets.add('cpu_load')
  const host = await renderHost()
  expect(host.getComponent(PortalWidgetCard).props()).toMatchObject({ type: 'cpu_load', embedded: true })
  const card = new DOMWrapper(document.querySelector('#desktop-widgets [data-widget="cpu_load"]'))
  const title = t('widget.cpu_load.title')
  expect(card.get('h2').text()).toBe(title)
  expect(card.get('.widget-content').text()).toContain('37.4')
  const open = () => card.get(`button[aria-label="${t('widget.open', { name: title })}"]`).trigger('click')
  await open()
  expect(portal.activeModalAppPath).toBe('/apps/ops')
  expect(router.currentRoute.value.path).toBe('/')
  portal.closeModalApp()
  portal.isMobile = true
  await open()
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/apps/ops')
})

it('moves the same live DOM between layers when pinning and unpinning', async () => {
  widgets.add('cpu_load')
  await renderHost()
  const card = new DOMWrapper(document.querySelector('#desktop-widgets [data-widget="cpu_load"]'))
  const progress = card.get('[role="progressbar"]').element
  await card.get(`button[aria-label="${t('widget.pin')}"]`).trigger('click')
  expect(document.querySelector('#pinned-widgets [data-widget="cpu_load"]')).toBe(card.element)
  useTelemetryStore().snapshot = { cpu_percent: 62.5 }
  await nextTick()
  expect(card.get('.widget-content').text()).toContain('62.5')
  expect(card.get('[role="progressbar"]').element).toBe(progress)
  await card.get(`button[aria-label="${t('widget.unpin')}"]`).trigger('click')
  expect(document.querySelector('#desktop-widgets [role="progressbar"]')).toBe(progress)
})

it('keeps each topic mounted across a sibling close and a change of layer', async () => {
  for (const id of ['41', '42']) {
    widgets.add('anydrop', id)
    widgets.fold('anydrop', id)
  }
  await renderHost()
  const cards = () => document.querySelectorAll('#desktop-widgets [data-widget="anydrop"]')
  const [first, second] = [...cards()].map(el => new DOMWrapper(el))
  expect(second.attributes('aria-label')).toContain('#42')
  await first.get(`button[aria-label="${t('widget.close')}"]`).trigger('click')
  expect(widgets.get('anydrop', '41')).toBeUndefined()
  expect(cards()[0]).toBe(second.element)
  await second.get(`button[aria-label="${t('widget.pin')}"]`).trigger('click')
  expect(widgets.get('anydrop', '42')?.above).toBe(true)
  expect(document.querySelector('#pinned-widgets [data-widget="anydrop"]')).toBe(second.element)
})

it('keeps large stacks within their own layer below the Dock even when brought forward', async () => {
  const kinds = [
    'cpu_load', 'mem_storage', 'network_io', 'cpu_chart', 'mem_chart', 'net_chart',
    'cpu_mini', 'mem_mini', 'disk_mini', 'net_mini', 'uptime_mini', 'load_mini',
  ]
  kinds.forEach((kind, i) => {
    widgets.add(kind)
    if (i % 2) widgets.toggleLayer(kind)
  })
  await renderHost()
  const desktop = document.querySelector('#desktop-widgets')
  const pinned = document.querySelector('#pinned-widgets')
  expect(desktop.querySelectorAll('[data-widget]')).toHaveLength(6)
  expect(pinned.querySelectorAll('[data-widget]')).toHaveLength(6)
  for (const [layer, kind] of [[desktop, 'cpu_load'], [pinned, 'mem_storage']]) {
    const frame = layer.querySelector(`[data-widget="${kind}"]`).parentElement
    await new DOMWrapper(frame.querySelector('aside')).trigger('pointerdown')
    expect(Number(frame.style.zIndex)).toBe(kinds.length)
    expect(Number(desktop.style.zIndex)).toBe(portalLayers.widget)
    expect(Number(pinned.style.zIndex)).toBe(portalLayers.pinnedWidget)
  }
  expect(portalLayers.widget).toBeLessThan(portalLayers.app)
  expect(portalLayers.pinnedWidget).toBeGreaterThan(portalLayers.app)
  expect(portalLayers.pinnedWidget).toBeLessThan(40) // PortalDock uses z-40.
})
