import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { defineComponent, h, nextTick, onUnmounted } from 'vue'
import { enableAutoUnmount, mount, DOMWrapper } from '@vue/test-utils'
import { Terminal } from 'lucide-vue-next'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { usePortalStore } from '@/stores/portal'
import { useWidgetStore } from '@/stores/widgets'
import { portalLayers } from '@/utils/portalLayers'
import WidgetFrame from './WidgetFrame.vue'

enableAutoUnmount(afterEach)
let router, widgets, portal, measure
beforeEach(async () => {
  localStorage.clear()
  setActivePinia(createPinia())
  useSessionStore().user = { id: 1, created_at: 'test' }
  portal = usePortalStore()
  widgets = useWidgetStore()
  router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/', name: 'portal-home', component: {} },
    { path: '/apps/files', component: {} },
  ] })
  await router.push('/')
  vi.stubGlobal('ResizeObserver', class {
    constructor(cb) { measure = cb }
    observe() {}
    disconnect() {}
  })
})
afterEach(() => {
  vi.unstubAllGlobals()
  localStorage.clear()
})

function render(extra = {}, slots = {}) {
  widgets.add('terminal')
  const wrapper = mount(WidgetFrame, {
    props: { widget: widgets.get('terminal'), title: 'Demo', icon: Terminal, ...extra },
    global: { plugins: [router] }, slots,
  })
  const card = new DOMWrapper(document.querySelector('aside[data-widget=terminal]'))
  const frame = card.element.parentElement
  const resize = (width, height) => {
    Object.defineProperty(frame, 'clientWidth', { value: width, configurable: true })
    Object.defineProperty(frame, 'clientHeight', { value: height, configurable: true })
    Object.defineProperty(card.element, 'offsetWidth', { value: 300, configurable: true })
    Object.defineProperty(card.element, 'offsetHeight', { value: 170, configurable: true })
    measure()
  }
  resize(900, 700)
  const click = key => card.get('button[aria-label="' + t(key) + '"]').trigger('click')
  return { wrapper, card, frame, click, resize }
}

it('keeps the live content on fold and route switches, and respects window, dock and focus layers', async () => {
  const destroyed = vi.fn()
  const live = defineComponent({ setup() { onUnmounted(destroyed); return () => h('input') } })
  const { card, frame, click, wrapper } = render({}, { default: live })
  const original = card.get('input').element
  widgets.add('approvals')
  await nextTick()
  expect(+frame.style.zIndex).toBeLessThan(portalLayers.app)
  await card.trigger('pointerdown')
  expect(widgets.stack.at(-1)).toBe('terminal')
  portal.activeModalAppPath = '/apps/files'
  await nextTick()
  expect(frame.hasAttribute('inert')).toBe(true)
  await router.push('/apps/files')
  expect(frame.style.display).toBe('none')
  await router.push('/')
  portal.activeModalAppPath = ''
  await click('widget.pin')
  expect(frame.hasAttribute('inert')).toBe(false)
  expect(+frame.style.zIndex).toBeGreaterThan(portalLayers.app)
  expect(+frame.style.zIndex).toBeLessThan(40)
  await router.push('/apps/files')
  expect(frame.style.display).not.toBe('none')
  await click('widget.fold')
  expect(card.get('input').isVisible()).toBe(false)
  await click('widget.expand')
  expect(card.get('input').element).toBe(original)
  expect(destroyed).not.toHaveBeenCalled()
  wrapper.unmount()
  expect(destroyed).toHaveBeenCalledOnce()
})

it('clamps keyboard and pointer moves, preserving the saved position when the screen shrinks', async () => {
  const { card, resize } = render()
  widgets.move('terminal', { x: 300, y: 100 })
  await nextTick()
  const handle = card.get('[role=group]')
  await handle.trigger('keydown', { key: 'ArrowDown', shiftKey: true })
  expect(widgets.get('terminal').position).toEqual({ x: 300, y: 132 })
  handle.element.setPointerCapture = vi.fn()
  const pointer = { button: 0, isPrimary: true, pointerId: 2, clientX: 320, clientY: 140 }
  await handle.trigger('pointerdown', pointer)
  await handle.trigger('pointermove', { ...pointer, clientX: 950, clientY: 0 })
  await handle.trigger('pointerup', pointer)
  expect(widgets.get('terminal').position).toEqual({ x: 600, y: 0 })
  resize(325, 430)
  await nextTick()
  expect(card.element.style.left).toBe('25px')
  resize(900, 700)
  await nextTick()
  expect(card.element.style.left).toBe('600px')
})

it('lets a live session handle a close request before removing the widget', async () => {
  const onDismiss = vi.fn()
  const { click } = render({ onDismiss })
  await click('widget.close')
  expect(onDismiss).toHaveBeenCalledOnce()
  expect(widgets.get('terminal')).toBeTruthy()
})

it('staggered phone headers stay in place when a widget comes to the front', async () => {
  widgets.add('approvals')
  widgets.add('files')
  widgets.add('note', 'a'.repeat(32))
  const { card, resize } = render()
  resize(374, 724)
  await nextTick()
  expect(card.element.style.top).toBe('256px')
  widgets.raise('files')
  await nextTick()
  expect(card.element.style.top).toBe('256px')
  expect(widgets.get('terminal').position).toBeNull()
  resize(1200, 724)
  await nextTick()
  expect(card.element.style.top).toBe('468px')
})
