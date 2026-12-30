import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { defineComponent, h, nextTick, onUnmounted } from 'vue'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { t } from '@/i18n'
import { useSessionStore } from '@/stores/session'
import { usePortalStore } from '@/stores/portal'
import { useWidgetStore } from '@/stores/widgets'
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
    props: { widget: widgets.get('terminal'), title: 'Demo', ...extra },
    global: { plugins: [router] }, slots,
  })
  const card = wrapper.get('aside[data-widget=terminal]')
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
  expect(frame.dataset.layer).toBe('desktop')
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
  expect(frame.dataset.layer).toBe('pinned')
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

it('leaves the mobile search and customization controls above a new floating window', async () => {
  const { card, resize } = render()
  resize(374, 724)
  await nextTick()
  expect(card.element.style.top).toBe('100px')
  portal.customizeMode = true
  await nextTick()
  expect(card.element.style.top).toBe('240px')
  expect(widgets.get('terminal').position).toBeNull()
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
  expect(card.element.style.top).toBe('548px')
})

function grip(card) {
  const handle = card.get('[aria-label="' + t('widget.resize') + '"]')
  handle.element.setPointerCapture = vi.fn()
  return handle
}

it('resizes from the bottom right without shifting the initial anchor or persisting intermediate frames', async () => {
  const { card, click } = render()
  await nextTick()
  const handle = grip(card)
  const down = { button: 0, isPrimary: true, pointerId: 5, clientX: 305, clientY: 684, pointerType: 'touch' }
  await handle.trigger('pointerdown', down)
  expect(handle.element.setPointerCapture).toHaveBeenCalledWith(5)
  await handle.trigger('pointermove', { ...down, clientX: 470, clientY: 700 })
  expect(card.element.style.width).toBe('465px')
  expect(card.element.style.height).toBe('176px')
  expect(card.element.style.left).toBe('12px')
  expect(card.element.style.top).toBe('524px')
  const item = widgets.get('terminal')
  expect(item.size).toBeNull()
  await handle.trigger('pointerup', down)
  expect(item).toMatchObject({ size: { width: 465, height: 176 }, position: { x: 12, y: 524 } })
  await click('widget.fold')
  expect(card.find('.resize-handle').exists()).toBe(false)
  expect(card.element.style.width).toBe('')
  await click('widget.expand')
  expect(card.element.style.width).toBe('465px')
  await grip(card).trigger('dblclick')
  expect(card.element.style.width).toBe('')
  expect(item.size).toBeNull()
  expect(item.position).toEqual({ x: 12, y: 524 })
})

it('constrains resizing to the available space and restores preferences after viewport changes', async () => {
  const { card, resize } = render()
  const handle = grip(card)
  widgets.move('terminal', { x: 100, y: 70 })
  const down = { button: 0, isPrimary: true, pointerId: 1, clientX: 400, clientY: 240 }
  await handle.trigger('pointerdown', down)
  await handle.trigger('pointermove', { ...down, clientX: 1500, clientY: 830 })
  await handle.trigger('pointerup', down)
  const item = widgets.get('terminal')
  expect(item.size).toEqual({ width: 800, height: 630 })
  resize(252, 152)
  await nextTick()
  expect(card.element.style.width).toBe('252px')
  expect(card.element.style.height).toBe('152px')
  expect(card.element.style.top).toBe('0px')
  expect(card.element.style.left).toBe('0px')
  resize(900, 700)
  await nextTick()
  expect(card.element.style.width).toBe('800px')
  expect(card.element.style.height).toBe('630px')
  expect(card.element.style.top).toBe('70px')
  expect(card.element.style.left).toBe('100px')
  await handle.trigger('pointerdown', down)
  await handle.trigger('pointermove', { ...down, clientX: -900, clientY: -800 })
  expect(card.element.style.width).toBe('280px')
  expect(card.element.style.height).toBe('176px')
  await handle.trigger('pointercancel', down)
  expect(card.element.style.width).toBe('800px')
  expect(item.size).toEqual({ width: 800, height: 630 })
})

it('supports keyboard resizing, ignores unrelated pointers, and restores automatic size with Enter', async () => {
  const { card } = render()
  const item = widgets.get('terminal')
  widgets.move('terminal', { x: 200, y: 80 })
  const handle = grip(card)
  await handle.trigger('keydown', { key: 'ArrowRight', shiftKey: true })
  await handle.trigger('keydown', { key: 'ArrowDown' })
  expect(item.size).toEqual({ width: 332, height: 184 })
  await handle.trigger('pointerdown', { button: 0, isPrimary: true, pointerId: 8, clientX: 0, clientY: 0 })
  await handle.trigger('pointermove', { pointerId: 7, clientX: 88, clientY: 44 })
  await handle.trigger('pointerup', { pointerId: 8 })
  expect(item.size).toEqual({ width: 332, height: 184 })
  await handle.trigger('keydown', { key: 'Enter' })
  expect(item.size).toBeNull()
  expect(item.position).toEqual({ x: 200, y: 80 })
})
